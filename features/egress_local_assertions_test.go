package features

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// egressTree is doctorTree with each regular file's bytes replaced by their
// digest, for scenarios whose checkout holds a copy of the built executable.
func egressTree(root string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data := ""
		if info.Mode().IsRegular() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(content)
			data = hex.EncodeToString(sum[:])
		} else if info.Mode()&os.ModeSymlink != 0 {
			if data, err = os.Readlink(path); err != nil {
				return err
			}
		}
		owner := "unavailable"
		if stat := reflect.Indirect(reflect.ValueOf(info.Sys())); stat.IsValid() && stat.Kind() == reflect.Struct {
			if uid := stat.FieldByName("Uid"); uid.IsValid() {
				owner = fmt.Sprint(uid.Interface())
			}
		}
		files[path] = fmt.Sprintf("%v:%s:%s", info.Mode(), owner, data)
		return nil
	})
	return files, err
}

func egressProblems(stdout string) ([]map[string]any, bool) {
	var object map[string]any
	if !strings.HasPrefix(strings.TrimSpace(stdout), "{") || json.Unmarshal([]byte(stdout), &object) != nil {
		return nil, false
	}
	var problems []map[string]any
	for _, raw := range anyList(object["problems"]) {
		if p, ok := raw.(map[string]any); ok {
			problems = append(problems, p)
		}
	}
	return problems, true
}

// egressProblem requires the typed prerequisite in whatever form the command
// reports problems: a schema-1 JSON problem with its flat subject, or a line on
// stderr. Plain doctor prints a problem's message and fix without its rule, so
// there the subject and the exit carry the assertion.
func egressProblem(r egressResult, rule string, exit int, key, subject string) error {
	if r.result.exit != exit {
		return fmt.Errorf("exit %d, want %d for %s", r.result.exit, exit, rule)
	}
	if strings.Contains(r.result.stdout+r.result.stderr, "y/N") {
		return fmt.Errorf("a prerequisite refusal prompted for consent")
	}
	if problems, ok := egressProblems(r.result.stdout); ok {
		for _, p := range problems {
			if p["rule"] != rule {
				continue
			}
			message, _ := p["message"].(string)
			fix, _ := p["fix"].(string)
			if p["exit"] != float64(exit) || strings.TrimSpace(message) == "" || strings.TrimSpace(fix) == "" {
				return fmt.Errorf("incomplete problem %v", p)
			}
			if key != "" && p[key] != subject {
				return fmt.Errorf("problem %s is %v, want %q", key, p[key], subject)
			}
			return nil
		}
		return fmt.Errorf("no JSON problem with rule %s", rule)
	}
	if subject != "" && !strings.Contains(r.result.stderr, subject) {
		return fmt.Errorf("plain refusal does not name its subject %q", subject)
	}
	// Plain doctor ends with its hint for scripts; every other plain refusal
	// starts its line with the rule.
	if !strings.Contains(r.result.stderr, "for scripts, use --json") && !strings.Contains(r.result.stderr, "itos-container: "+rule+" ") {
		return fmt.Errorf("plain refusal does not name %s", rule)
	}
	if !strings.Contains(r.result.stderr, "itos-container: ") {
		return fmt.Errorf("no plain diagnostic")
	}
	return nil
}

// egressFixes are the fix texts the invocation reported for rule, or every
// plain line's text after its last "; " where the output is not JSON.
func egressFixes(r egressResult, rule string) []string {
	var fixes []string
	if problems, ok := egressProblems(r.result.stdout); ok {
		for _, p := range problems {
			if fix, _ := p["fix"].(string); rule == "" || p["rule"] == rule {
				fixes = append(fixes, fix)
			}
		}
		return fixes
	}
	for _, line := range strings.Split(r.result.stderr, "\n") {
		if at := strings.LastIndex(line, "; "); at >= 0 && strings.HasPrefix(line, "itos-container: ") {
			fixes = append(fixes, line[at+2:])
		}
	}
	return fixes
}

func egressExactFix(r egressResult, want string) error {
	for _, fix := range egressFixes(r, "") {
		if fix == want {
			return nil
		}
	}
	return fmt.Errorf("no fix is exactly %q", want)
}

func egressGuidance(r egressResult, rule string, words ...string) error {
	for _, fix := range egressFixes(r, rule) {
		missing := ""
		for _, word := range words {
			if !strings.Contains(strings.ToLower(fix), strings.ToLower(word)) {
				missing = word
				break
			}
		}
		if missing == "" {
			return nil
		}
	}
	return fmt.Errorf("no fix for %s names %v", rule, words)
}

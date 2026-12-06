package features

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// T-117: a feature file whose @engine scenarios are all @wip needs no shard until one is
// live, and a red dispatch naming a scenario of a file no shard names fails. Nothing here
// runs an engine; fixtures are read as data.

const (
	exemptFeature = `Feature: exempt
  @engine @wip @ID-EXEMPT-01
  Scenario: own tag
    Then record "own"

  Scenario Outline: examples tag
    Then record "<row>"

    @engine
    @wip
    Examples:
      | row |
      | a   |

  Rule: wip rule
    @engine
    Scenario: inherited from the rule
      Then record "rule"

  @ID-EXEMPT-04
  Scenario: no engine
    Then record "plain"
`
	exemptRuleTag = "  Rule: wip rule"
)

func exemptFixture(live bool) string {
	text := strings.Replace(exemptFeature, exemptRuleTag, "  @wip\n"+exemptRuleTag, 1)
	if live {
		text = strings.Replace(text, "@engine @wip @ID-EXEMPT-01", "@engine @ID-EXEMPT-01", 1)
	}
	return text
}

// inventoryWith is the real inventory plus the engine feature files of one fixture file.
func inventoryWith(t *testing.T, name, text string) engineInventory {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	fixture, err := engineFeatureFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	real, err := realEngineFeatures()
	if err != nil {
		t.Fatal(err)
	}
	merged := maps.Clone(real)
	maps.Copy(merged, fixture)
	return merged
}

func editShardEntries(t *testing.T, data []byte, change func(*shardEntry)) []byte {
	t.Helper()
	var workflow engineWorkflow
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	job := workflow.Jobs[shardJobID]
	for i := range job.Strategy.Matrix.Include {
		change(&job.Strategy.Matrix.Include[i])
	}
	workflow.Jobs[shardJobID] = job
	out, err := yaml.Marshal(workflow)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func nameInShard(t *testing.T, data []byte, shard, name string) []byte {
	return editShardEntries(t, data, func(entry *shardEntry) {
		if entry.Shard == shard {
			entry.Features += " " + name
		}
	})
}

func placedIn(t *testing.T, data []byte) func(string) bool {
	t.Helper()
	var workflow engineWorkflow
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	placed := map[string]bool{}
	for _, entry := range workflow.Jobs[shardJobID].Strategy.Matrix.Include {
		for _, name := range strings.Fields(entry.Features) {
			placed[name] = true
		}
	}
	return func(name string) bool { return placed[name] }
}

func TestEngineShardWipExemption(t *testing.T) {
	const name = "wip-exempt.feature"
	exempt, live := inventoryWith(t, name, exemptFixture(false)), inventoryWith(t, name, exemptFixture(true))
	if exempt[name] || !live[name] {
		t.Errorf("the fixture is read as live=%t, and with @wip removed as live=%t", exempt[name], live[name])
	}
	baseline := shardBaselineFor(t, exempt)
	t.Run("all @wip: no shard needed", func(t *testing.T) {
		if issues := engineShardIssues(baseline, exempt); len(issues) != 0 {
			t.Errorf("an all-@wip engine file needs no shard: %v", issues)
		}
		if missing := unshardedEngineFiles(exempt, placedIn(t, baseline)); slices.Contains(missing, name) {
			t.Errorf("the partition rule names the exempt file: %v", missing)
		}
	})
	t.Run("one @engine scenario live: a shard is required", func(t *testing.T) {
		issues := strings.Join(engineShardIssues(baseline, live), "; ")
		if !strings.Contains(issues, "feature in no shard: "+name) {
			t.Errorf("a live engine file in no shard was accepted: %s", issues)
		}
		if missing := unshardedEngineFiles(live, placedIn(t, baseline)); !slices.Contains(missing, name) {
			t.Errorf("the partition rule does not name the live file: %v", missing)
		}
	})
	t.Run("an exempt file may be named in a shard", func(t *testing.T) {
		issues := strings.Join(engineShardIssues(nameInShard(t, baseline, "other", name), exempt), "; ")
		for _, refused := range []string{"unknown engine feature", "feature in no shard"} {
			if strings.Contains(issues, refused) {
				t.Errorf("a shard naming an exempt file reports %q: %s", refused, issues)
			}
		}
		if !strings.Contains(issues, "shard other files") {
			t.Errorf("the other shard's pinned set must still hold: %s", issues)
		}
	})
	t.Run("a file in no engine shard is unknown", func(t *testing.T) {
		issues := strings.Join(engineShardIssues(nameInShard(t, baseline, "other", "absent.feature"), exempt), "; ")
		if !strings.Contains(issues, "unknown engine feature") {
			t.Errorf("an unknown file was accepted: %s", issues)
		}
	})
	t.Run("egress_lifecycle.feature", func(t *testing.T) {
		const lifecycle = "egress_lifecycle.feature"
		exempt, live := inventoryWith(t, lifecycle, exemptFixture(false)), inventoryWith(t, lifecycle, exemptFixture(true))
		baseline := shardBaselineFor(t, exempt)
		if issues := engineShardIssues(baseline, exempt); len(issues) != 0 {
			t.Errorf("exempt and in no shard: %v", issues)
		}
		if issues := engineShardIssues(nameInShard(t, baseline, "egress", lifecycle), exempt); len(issues) != 0 {
			t.Errorf("exempt and named in egress: %v", issues)
		}
		issues := strings.Join(engineShardIssues(baseline, live), "; ")
		for _, want := range []string{"feature in no shard: " + lifecycle, "shard egress files"} {
			if !strings.Contains(issues, want) {
				t.Errorf("live and not in egress: want %q in %s", want, issues)
			}
		}
		if issues := engineShardIssues(nameInShard(t, baseline, "egress", lifecycle), live); len(issues) != 0 {
			t.Errorf("live and named in egress: %v", issues)
		}
		if got := egressShardFiles(live, nil); !slices.Contains(got, lifecycle) {
			t.Errorf("the pinned egress set lacks the live file: %v", got)
		}
		if got := egressShardFiles(exempt, nil); slices.Contains(got, lifecycle) {
			t.Errorf("the pinned egress set requires the exempt file: %v", got)
		}
		if got := egressShardFiles(exempt, []string{lifecycle}); !slices.Contains(got, lifecycle) {
			t.Errorf("the pinned egress set refuses the exempt file where egress names it: %v", got)
		}
	})
}

const (
	redUnshardedEngine = `@engine
Feature: unsharded
  @wip @ID-REDUN-10
  Scenario: unsharded future
    Then record "unsharded"
`
	redUnshardedPlain = `Feature: plain
  @ID-REDUN-20
  Scenario: plain
    Then record "plain"
`
)

func TestEngineShardRedUnsharded(t *testing.T) {
	shards := []string{"offline", "lifecycle", "other", "egress"}
	files := map[string]string{"unsharded.feature": redUnshardedEngine, "plain.feature": redUnshardedPlain}
	var partition []shardEntry
	ids := map[string]string{}
	for i, shard := range shards {
		file, id := "sharded-"+shard+".feature", "@ID-REDUN-0"+string(rune('1'+i))
		files[file] = "@engine\nFeature: sharded " + shard + "\n  " + id + "\n  Scenario: sharded\n    Then record \"" + shard + "\"\n"
		partition = append(partition, shardEntry{Shard: shard, Features: file})
		ids[shard] = id
	}
	dir := writeShardFixture(t, files)
	run := func(entry shardEntry, partition []shardEntry, red string) (scenarioSelection, error) {
		env := shardEnvironment(map[string]string{shardFeaturesVariable: entry.Features, "GITHUB_EVENT_NAME": "workflow_dispatch", redVariable: red})
		env.partition = partition
		return selectScenarios("", dir, env)
	}
	refused := func(t *testing.T, partition []shardEntry, red string) {
		t.Helper()
		for _, entry := range partition {
			selection, err := run(entry, partition, red)
			if err == nil {
				t.Errorf("shard %s accepted %s: count %d skip %q", entry.Shard, red, selection.count, selection.skip)
				continue
			}
			for _, want := range []string{"@ID-REDUN-10", "unsharded.feature", "no engine shard"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("shard %s: the error does not name %q: %v", entry.Shard, want, err)
				}
			}
			if selection.count != 0 || len(selection.ids) != 0 {
				t.Errorf("shard %s: a refused selection still selected rows: %+v", entry.Shard, selection)
			}
		}
	}
	t.Run("a red ID in a file no shard names fails every shard", func(t *testing.T) {
		refused(t, partition, "@ID-REDUN-10")
	})
	t.Run("the same ID with its file in one shard", func(t *testing.T) {
		placed := slices.Clone(partition)
		placed[3].Features += " unsharded.feature"
		for _, entry := range placed {
			selection, err := run(entry, placed, "@ID-REDUN-10")
			if err != nil {
				t.Errorf("shard %s: %v", entry.Shard, err)
			} else if entry.Shard == "egress" {
				if selection.count != 1 || selection.skip != "" || !slices.Equal(selection.ids, []string{"@ID-REDUN-10"}) {
					t.Errorf("egress selects %d row(s) %v (skip %q)", selection.count, selection.ids, selection.skip)
				}
			} else if selection.count != 0 || !strings.Contains(selection.skip, "other engine shard") || !strings.Contains(selection.skip, "@ID-REDUN-10") {
				t.Errorf("shard %s must leave the row to egress: count %d skip %q", entry.Shard, selection.count, selection.skip)
			}
		}
	})
	t.Run("a mixed red list fails the same way", func(t *testing.T) {
		refused(t, partition, "@ID-REDUN-10 "+ids["offline"])
	})
	t.Run("a scenario without @engine is left to its tier", func(t *testing.T) {
		for _, entry := range partition {
			selection, err := run(entry, partition, "@ID-REDUN-20")
			if err != nil || selection.count != 0 || selection.skip == "" {
				t.Errorf("shard %s: count %d skip %q: %v", entry.Shard, selection.count, selection.skip, err)
			}
		}
	})
	t.Run("a sharded ID of another shard still skips", func(t *testing.T) {
		selection, err := run(partition[0], partition, ids["lifecycle"])
		if err != nil || selection.count != 0 || !strings.Contains(selection.skip, "other engine shard") {
			t.Errorf("count %d skip %q: %v", selection.count, selection.skip, err)
		}
	})
	t.Run("the entry point supplies ci.yml's partition", func(t *testing.T) {
		_, workflow := readShardWorkflow(t)
		want := workflow.Jobs[shardJobID].Strategy.Matrix.Include
		env := shardEnvironment(map[string]string{shardFeaturesVariable: "offline.feature", "GITHUB_EVENT_NAME": "workflow_dispatch", redVariable: "@ID-HOME-13"})
		got, err := shardPartitionFor(env, "../.github/workflows/ci.yml")
		if err != nil {
			t.Fatal(err)
		}
		if len(want) == 0 || !slices.Equal(got, want) {
			t.Errorf("the partition is %v; ci.yml's engine-shard matrix is %v", got, want)
		}
		for name, extra := range map[string]map[string]string{
			"no red dispatch": {shardFeaturesVariable: "offline.feature"},
			"no shard":        {"GITHUB_EVENT_NAME": "workflow_dispatch", redVariable: "@ID-HOME-13"},
		} {
			if got, err := shardPartitionFor(shardEnvironment(extra), "../.github/workflows/ci.yml"); err != nil || got != nil {
				t.Errorf("%s needs no partition: %v, %v", name, got, err)
			}
		}
		if _, err := shardPartitionFor(env, filepath.Join(t.TempDir(), "missing.yml")); err == nil {
			t.Error("an unreadable workflow was accepted")
		}
	})
}

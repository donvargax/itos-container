package features

import (
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

// slice106Head is one request head the raw probe sends the open proxy and the status it must get back.
type slice106Head struct{ name, line, answer string }

// slice106HeadSteps are the steps of the open proxy's judgment of a head, read through the real
// proxy: every row is one connection to it in one run.
func (w *world) slice106HeadSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the product runs the open egress probe through the devcontainer CLI with these request heads:$`, func(table *godog.Table) error {
		r := w.slice106Real()
		var args []string
		for _, row := range table.Rows[1:] {
			if len(row.Cells) != 3 {
				return fmt.Errorf("a head row has %d cells, want name, request line and answer", len(row.Cells))
			}
			line := strings.ReplaceAll(row.Cells[1].Value, "{server}", r.gateway)
			r.heads = append(r.heads, slice106Head{row.Cells[0].Value, line, row.Cells[2].Value})
			args = append(args, "'"+row.Cells[0].Value+"|"+line+"'")
		}
		return w.slice106Probe("while [ ! -e go ]; do sleep 0.1; done\n./slice-106-probe raw " + strings.Join(args, " "))
	})
	sc.Step(`^the proxy answers each head as its row says and the server saw no connection$`, func() error {
		r := w.slice106Real()
		lines := slice98Lines(w.stdout)
		for _, h := range r.heads {
			if want := "raw:" + h.name + ":" + h.answer; !lines[want] {
				return fmt.Errorf("the probe's report lacks the line %q for the head %q\n%s", want, h.line, w.report())
			}
		}
		logs, err := w.slice106LogsRead()
		if err != nil {
			return fmt.Errorf("the server's log could not be read, so no connection is proved: %w", err)
		}
		seen := slice98Lines(logs)
		if !seen["ready"] {
			return fmt.Errorf("the server's log lacks its ready line, so no connection is proved\n%s", logs)
		}
		if seen["conn:443"] {
			return fmt.Errorf("the server saw a connection on port 443\n%s", logs)
		}
		return nil
	})
}

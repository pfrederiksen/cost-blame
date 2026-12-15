package output

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/pfrederiksen/cost-blame/internal/cost"
	"github.com/pfrederiksen/cost-blame/internal/inventory"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old
	b, _ := io.ReadAll(r)
	return string(b)
}

func TestPrintDeltasTableLayout(t *testing.T) {
	deltas := []cost.Delta{
		{Key: "Amazon EC2", CurrentCost: 120.5, PriorCost: 100, AbsoluteDelta: 20.5, PercentChange: 20.5},
		{Key: "Amazon S3", CurrentCost: 5, PriorCost: 0, AbsoluteDelta: 5, PercentChange: 10000, IsNewSpender: true},
	}
	got := captureStdout(t, func() { _ = printDeltasTable(deltas, false) })
	want := strings.Join([]string{
		"+------------+---------+---------+--------+----------+------+",
		"|    KEY     | CURRENT |  PRIOR  | DELTA  | CHANGE % | NEW? |",
		"+------------+---------+---------+--------+----------+------+",
		"| Amazon EC2 | $120.50 | $100.00 | $20.50 |    20.5% |      |",
		"| Amazon S3  |   $5.00 |   $0.00 |  $5.00 |      NEW |  ✓   |",
		"+------------+---------+---------+--------+----------+------+",
		"",
	}, "\n")
	if got != want {
		t.Errorf("delta table mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestPrintResourcesTableLayout(t *testing.T) {
	resources := []inventory.Resource{
		{ID: "i-example", Type: "instance", Tags: map[string]string{"Name": "web"}},
		{ID: "vol-example", Type: "volume"},
	}
	got := captureStdout(t, func() { _ = printResourcesTable(resources) })
	want := strings.Join([]string{
		"+-------------+----------+----------+",
		"|     ID      |   TYPE   |   TAGS   |",
		"+-------------+----------+----------+",
		"| i-example   | instance | Name=web |",
		"| vol-example | volume   | -        |",
		"+-------------+----------+----------+",
		"",
	}, "\n")
	if got != want {
		t.Errorf("resource table mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

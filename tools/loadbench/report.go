package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

func readLines[T any](path string) ([]T, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil //nolint:nilerr // a run that has no results yet has no file
	}
	defer file.Close()
	var out []T
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		var v T
		if err := json.Unmarshal(scanner.Bytes(), &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, scanner.Err()
}

// writeReport writes report.md in the directory: for each number of processors and each scenario,
// the old and the new version side by side, with the change.
func writeReport(out string) error {
	results, err := readLines[result](filepath.Join(out, "results.jsonl"))
	if err != nil {
		return err
	}
	clients, err := readLines[clientResult](filepath.Join(out, "clients.jsonl"))
	if err != nil {
		return err
	}
	var b strings.Builder
	cores := map[int]bool{}
	for _, r := range results {
		cores[r.Cores] = true
	}
	order := make([]int, 0, len(cores))
	for c := range cores {
		order = append(order, c)
	}
	sort.Ints(order)
	for _, c := range order {
		fmt.Fprintf(&b, "## Server on %d processor%s\n\n", c, plural(c))
		for _, s := range scenarios {
			old, current := find(results, "old", s.name, c), find(results, "new", s.name, c)
			if old == nil && current == nil {
				continue
			}
			fmt.Fprintf(&b, "### %s (%d players, %d runs of the old and %d of the new)\n\n"+
				"| Measure | Old | New | New / old |\n|---|---|---|---|\n",
				s.name, s.players, runsOf(old), runsOf(current))
			for _, row := range serverMeasures {
				get := func(r *result) float64 { return row.value(r) }
				fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", row.name, cell(old, get, row.unit),
					cell(current, get, row.unit), ratio(old, current, get))
			}
			b.WriteString("\n")
		}
	}
	if len(clients) > 0 {
		b.WriteString("## The client\n\n| Measure | Old | New | New / old |\n|---|---|---|---|\n")
		var old, current *clientResult
		for i := range clients {
			switch clients[i].Version {
			case "old":
				old = &clients[i]
			case "new":
				current = &clients[i]
			}
		}
		for _, row := range clientMeasures {
			text := func(r *clientResult) string {
				if r == nil {
					return "-"
				}
				return fmt.Sprintf("%.2f%s", row.value(r), row.unit)
			}
			rt := "-"
			if old != nil && current != nil && row.value(old) != 0 {
				rt = fmt.Sprintf("%.2f", row.value(current)/row.value(old))
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", row.name, text(old), text(current), rt)
		}
	}
	path := filepath.Join(out, "report.md")
	fmt.Println("report:", path)
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

// find is the result of a version in a scenario on a number of processors: the average of the runs
// that were made, a measure that varies from one run to the next as the time of a process does.
func find(results []result, version, scenario string, cores int) *result {
	var sum result
	count := 0
	total := reflect.ValueOf(&sum).Elem()
	for i := range results {
		r := &results[i]
		if r.Version != version || r.Scenario != scenario || r.Cores != cores {
			continue
		}
		count++
		current := reflect.ValueOf(*r)
		for f := range current.NumField() {
			switch current.Field(f).Kind() {
			case reflect.Float64:
				total.Field(f).SetFloat(total.Field(f).Float() + current.Field(f).Float())
			case reflect.Int, reflect.Int64:
				total.Field(f).SetInt(total.Field(f).Int() + current.Field(f).Int())
			default:
				total.Field(f).Set(current.Field(f))
			}
		}
	}
	if count == 0 {
		return nil
	}
	for _, field := range total.Fields() {
		switch field.Kind() {
		case reflect.Float64:
			field.SetFloat(field.Float() / float64(count))
		case reflect.Int, reflect.Int64:
			field.SetInt(field.Int() / int64(count))
		}
	}
	sum.Runs = count
	return &sum
}

func cell(r *result, get func(*result) float64, unit string) string {
	if r == nil {
		return "-"
	}
	return fmt.Sprintf("%.2f%s", get(r), unit)
}

func ratio(old, current *result, get func(*result) float64) string {
	if old == nil || current == nil || get(old) == 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f", get(current)/get(old))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func runsOf(r *result) int {
	if r == nil {
		return 0
	}
	return r.Runs
}

// measure is a row of a report: what it says, the field of the result that it reads, and its unit.
type measure struct {
	name, field, unit string
	percent           bool
}

// value is the number of the field of a result, as a number of the unit of the row.
func (measure measure) value(result any) float64 {
	field := reflect.ValueOf(result).Elem().FieldByName(measure.field)
	var n float64
	switch field.Kind() {
	case reflect.Float64:
		n = field.Float()
	default:
		n = float64(field.Int())
	}
	if measure.percent {
		return n * 100
	}
	return n
}

var serverMeasures = []measure{
	{"CPU of the server (cores)", "CPUCores", "", false},
	{"CPU of the server (share of its processors)", "CPUShare", "%", true},
	{"CPU in the busiest second (cores)", "CPUMaxSecond", "", false},
	{"Memory when it started (RSS)", "RSSIdleMB", " MB", false},
	{"Memory at the end (RSS)", "RSSEndMB", " MB", false},
	{"Memory, the most held", "RSSPeakMB", " MB", false},
	{"Threads", "Threads", "", false},
	{"Tick of the zonelayer, p50 (its own, class of a power of two)", "TickP50MS", " ms", false},
	{"Tick of the zonelayer, p80", "TickP80MS", " ms", false},
	{"Tick of the zonelayer, p90", "TickP90MS", " ms", false},
	{"Tick of the zonelayer, p95", "TickP95MS", " ms", false},
	{"Tick of the zonelayer, p99", "TickP99MS", " ms", false},
	{"Tick of the zonelayer, p99.9", "TickP999MS", " ms", false},
	{"Tick of the zonelayer, longest", "TickLongestMS", " ms", false},
	{"Time between two ticks for a player, p50", "SeenP50MS", " ms", false},
	{"Time between two ticks for a player, p80", "SeenP80MS", " ms", false},
	{"Time between two ticks for a player, p90", "SeenP90MS", " ms", false},
	{"Time between two ticks for a player, p95", "SeenP95MS", " ms", false},
	{"Time between two ticks for a player, p99", "SeenP99MS", " ms", false},
	{"Time between two ticks for a player, p99.9", "SeenP999MS", " ms", false},
	{"Time between two ticks for a player, longest", "SeenLongestMS", " ms", false},
	{"Bytes sent to all the players", "MBPerSecond", " MB/s", false},
	{"Bytes sent to a player", "KBPerPlayerSecond", " KB/s", false},
	{"Frames sent", "FramesPerSecond", "/s", false},
	{"Disk of the log and the checkpoints, at the end", "DiskMB", " MB", false},
	{"Disk written", "DiskMBPerMinute", " MB/min", false},
	{"Connections closed by the server", "Closes", "", false},
	{"Commands refused", "Refusals", "", false},
	{"Warnings and errors in the log", "Warnings", "", false},
	{"The players' own CPU (cores)", "LoadCores", "", false},
}

var clientMeasures = []measure{
	{"CPU of one client", "CPUMsPerSecondPerClient", " ms/s", false},
	{"CPU of all the clients", "CPUMsPerSecond", " ms/s", false},
	{"Heap of one client", "HeapMBPerClient", " MB", false},
	{"Heap of all the clients", "HeapMBTotal", " MB", false},
	{"Heap growth in the measure", "HeapMBGrowthInMeasure", " MB", false},
	{"Memory of the process (RSS)", "RSSMB", " MB", false},
	{"Entities in the model, on average", "EntitiesAverage", "", false},
	{"Entities in the model, the most", "EntitiesMost", "", false},
	{"Failures of the decoder", "Failures", "", false},
	{"Connections closed", "Closed", "", false},
}

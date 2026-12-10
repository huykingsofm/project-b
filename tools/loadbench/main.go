// Command loadbench measures the server under a crowd of players, for two versions of it, on 1, 2
// and 4 processors, from the processor and the memory it uses to the time of its ticks and the
// bytes it sends, and the client under the same crowd. It starts each server itself, pinned to the
// processors it is given, and the players on others, so that the two do not take time from each
// other; the players are connections that follow the protocol and walk.
//
// The old version is a commit that is taken out of git and built; the new one is the working tree.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// churnPerSecond is how many players leave, and are replaced, each second of a churn scenario.
const churnPerSecond = 10

// scenario is a crowd: how many players, how they stand and walk, and how many of them are in each
// group that shares its sight (0 or 1: none is in a group), and how many spawners of rabbits are
// placed by chance round the crowd of a hotspot (0: none; only the new version has them).
type scenario struct {
	name      string
	players   int
	behaviour behaviour
	groupSize int
	spawners  int
}

var scenarios = append([]scenario{
	{"spread-150", 150, spread, 0, 0}, {"spread-500", 500, spread, 0, 0},
	{"spread-1000", 1000, spread, 0, 0}, {"hotspot-500", 500, hotspot, 0, 0},
	{"idle-500", 500, idle, 0, 0}, {"churn-500", 500, churn, 0, 0},
	{"groups-500-5", 500, spread, 5, 0}, {"groups-500-20", 500, spread, 20, 0},
	{"groups-500-100", 500, spread, 100, 0},
}, monsterScenarios()...)

// monsterScenarios are the small crowds of a hotspot, each with no spawner (what the monsters are
// compared with) and with 10, 30 and 50 spawners of rabbits round it.
func monsterScenarios() []scenario {
	var list []scenario
	for _, players := range []int{50, 100, 150} {
		list = append(list, scenario{
			fmt.Sprintf("hotspot-%d", players), players, hotspot, 0, 0,
		})
		for _, spawners := range []int{10, 30, 50} {
			list = append(list, scenario{
				fmt.Sprintf("hotspot-%d-spawners-%d", players, spawners),
				players, hotspot, 0, spawners,
			})
		}
	}
	return list
}

// version is a server to measure, with the world file it takes and the client that goes with it.
type version struct {
	name      string
	binary    string
	world     string
	clientDir string
}

type options struct {
	repo, out, oldRef                   string
	cores, only                         []string
	warmup, measure                     time.Duration
	serverCPUs, loadCPUs                []int
	clients, clientBot                  int
	skipClient, reportOnly, skipServers bool
	oldHasSight                         bool
	// rabbitVisibility is who is told of a rabbit: `sight` or `all`
	rabbitVisibility string
}

func main() {
	o := parse()
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, "loadbench:", err)
		os.Exit(1)
	}
}

func parse() options {
	var o options
	var cores, only, serverCPUs, loadCPUs string
	flag.StringVar(&o.repo, "repo", ".", "the repository")
	flag.StringVar(&o.out, "out", ".tmp/loadbench", "where the results and the logs go")
	flag.StringVar(&o.oldRef, "old", "main", "the version of git that has no sight, to build")
	flag.StringVar(&cores, "cores", "1,2,4", "how many processors the server has, one run each")
	flag.StringVar(&only, "only", "", "the scenarios to run, by name, with commas (all by default)")
	flag.DurationVar(&o.warmup, "warmup", 25*time.Second, "how long the crowd walks before measure")
	flag.DurationVar(&o.measure, "measure", 25*time.Second, "how long the measure takes")
	flag.StringVar(&serverCPUs, "server-cpus", "0,2,4,6", "the processors of the server")
	flag.StringVar(&loadCPUs, "load-cpus", "8,9,10,11", "the processors of the players and clients")
	flag.IntVar(&o.clients, "clients", 10, "how many real clients the client run has")
	flag.IntVar(&o.clientBot, "client-crowd", 500, "how many players walk about in the client run")
	flag.BoolVar(&o.skipClient, "skip-client", false, "do not run the real clients")
	flag.BoolVar(&o.skipServers, "skip-servers", false, "run only the real clients")
	flag.BoolVar(&o.oldHasSight, "old-sight", false,
		"the old version has sight too: it gets the sight variable and the repository client")
	flag.StringVar(&o.rabbitVisibility, "rabbit-visibility", "sight",
		"who is told of a rabbit: sight (the ones that see it) or all (everyone)")
	flag.BoolVar(&o.reportOnly, "report", false, "only write the report of the results in -out")
	flag.Parse()
	o.cores = splitList(cores)
	o.only = splitList(only)
	o.serverCPUs = intList(serverCPUs)
	o.loadCPUs = intList(loadCPUs)
	return o
}

func run(o options) error {
	out, err := filepath.Abs(o.out)
	if err != nil {
		return err
	}
	o.out = out
	if err := os.MkdirAll(o.out, 0o755); err != nil {
		return err
	}
	if o.reportOnly {
		return writeReport(o.out)
	}
	// the players run on processors of their own, and so does this program
	pin := exec.Command("taskset", "-pc", cpuList(o.loadCPUs), strconv.Itoa(os.Getpid()))
	if err := pin.Run(); err != nil {
		return fmt.Errorf("taskset: %w", err)
	}
	ctx := context.Background()
	versions, err := prepareVersions(ctx, o)
	if err != nil {
		return err
	}
	if !o.skipServers {
		for _, cores := range o.cores {
			n, _ := strconv.Atoi(cores)
			for _, s := range scenarios {
				if len(o.only) > 0 && !contains(o.only, s.name) {
					continue
				}
				for _, v := range versions {
					if s.spawners > 0 && v.name == "old" {
						continue // the old version has no monsters
					}
					if err := runOne(o, v, s, n); err != nil {
						fmt.Fprintf(os.Stderr, "FAILED %s %s cores=%d: %v\n",
							v.name, s.name, n, err)
					}
				}
			}
		}
	}
	if !o.skipClient {
		for _, v := range versions {
			if err := runClients(o, v); err != nil {
				fmt.Fprintf(os.Stderr, "FAILED clients %s: %v\n", v.name, err)
			}
		}
	}
	return writeReport(o.out)
}

// prepareVersions builds the old version from git and the new one from the working tree, and writes
// the world file of each.
func prepareVersions(ctx context.Context, o options) ([]version, error) {
	repo, err := filepath.Abs(o.repo)
	if err != nil {
		return nil, err
	}
	out, err := filepath.Abs(o.out)
	if err != nil {
		return nil, err
	}
	oldDir := filepath.Join(out, "old")
	oldBinary := filepath.Join(oldDir, "game")
	if _, err := os.Stat(oldBinary); err != nil {
		fmt.Println("building the old version", o.oldRef)
		if oldBinary, err = buildAt(ctx, repo, o.oldRef, oldDir); err != nil {
			return nil, err
		}
	}
	newBinary := filepath.Join(out, "new", "game")
	fmt.Println("building the new version")
	build := exec.CommandContext(ctx, "go", "build", "-o", newBinary, "./server/cmd/game")
	build.Dir = repo
	if output, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go build: %w\n%s", err, output)
	}
	oldWorld, err := makeWorld(
		repo, filepath.Join(out, "old", "world"), o.oldHasSight, -1, o.rabbitVisibility,
	)
	if err != nil {
		return nil, err
	}
	newWorld, err := makeWorld(
		repo, filepath.Join(out, "new", "world"), true, 0, o.rabbitVisibility,
	)
	if err != nil {
		return nil, err
	}
	oldClient := filepath.Join(oldDir, "source", "client")
	if o.oldHasSight {
		oldClient = filepath.Join(repo, "client")
	}
	return []version{
		{name: "old", binary: oldBinary, world: oldWorld, clientDir: oldClient},
		{name: "new", binary: newBinary, world: newWorld, clientDir: filepath.Join(repo, "client")},
	}, nil
}

// result is what one run measured.
type result struct {
	Version, Scenario string
	Cores, Players    int
	// Runs is how many runs the numbers are the average of, in a report
	Runs int
	// the server: processors used, as a share of the cores it was given, and in cores
	CPUCores, CPUShare, CPUMaxSecond float64
	RSSIdleMB, RSSEndMB, RSSPeakMB   float64
	Threads                          int
	// what it logged of the time of its ticks, and what the players saw of the time between ticks
	TickP50MS, TickP80MS, TickP90MS, TickP95MS, TickP99MS, TickP999MS, TickLongestMS float64
	SeenP50MS, SeenP80MS, SeenP90MS, SeenP95MS, SeenP99MS, SeenP999MS, SeenLongestMS float64
	// what it sent, over all the players
	MBPerSecond, KBPerPlayerSecond, FramesPerSecond float64
	DiskMB, DiskMBPerMinute                         float64
	Closes, Refusals, Joined, Warnings              int64
	// this program, for the cores that the players take
	LoadCores float64
}

func runOne(o options, v version, s scenario, cores int) error {
	if cores > len(o.serverCPUs) {
		return fmt.Errorf("only %d processors for the server", len(o.serverCPUs))
	}
	name := fmt.Sprintf("%s-%s-c%d", v.name, s.name, cores)
	fmt.Printf("%s: start %s\n", time.Now().Format("15:04:05"), name)
	runDir := filepath.Join(o.out, "runs", name)
	world := v.world
	if s.spawners > 0 {
		var err error
		worldDir := filepath.Join(o.out, "worlds", name)
		world, err = makeWorld(o.repo, worldDir, true, s.spawners, o.rabbitVisibility)
		if err != nil {
			return err
		}
	}
	srv, err := startServer(v.binary, world, runDir, o.serverCPUs[:cores], 50*time.Millisecond)
	if err != nil {
		return err
	}
	defer srv.stop()
	idleKB, _, _ := memoryKB(srv.pid)
	c := &crowd{url: srv.url, behaviour: s.behaviour, groupSize: s.groupSize}
	defer c.stop()
	if err := c.join(s.players, 20, 1); err != nil {
		return err
	}
	if s.behaviour == churn {
		go c.churn(churnPerSecond, 20, 3)
	}
	time.Sleep(o.warmup)

	cpu0, _ := cpuSeconds(srv.pid)
	own0 := ownCPUSeconds()
	disk0 := directorySize(srv.dataDir)
	offset := srv.logSize()
	c.measuring.Store(true)
	start := time.Now()
	var maxSecond float64
	last := cpu0
	for time.Since(start) < o.measure {
		time.Sleep(time.Second)
		now, _ := cpuSeconds(srv.pid)
		maxSecond = max(maxSecond, now-last)
		last = now
	}
	elapsed := time.Since(start).Seconds()
	c.measuring.Store(false)
	cpu1, _ := cpuSeconds(srv.pid)
	own1 := ownCPUSeconds()
	rss, peak, _ := memoryKB(srv.pid)
	disk1 := directorySize(srv.dataDir)
	seen := c.intervalStats()
	ticks := srv.tickTimesSince(offset)
	r := result{
		Version: v.name, Scenario: s.name, Cores: cores, Players: s.players,
		CPUCores: (cpu1 - cpu0) / elapsed, CPUShare: (cpu1 - cpu0) / elapsed / float64(cores),
		CPUMaxSecond: maxSecond,
		RSSIdleMB:    float64(idleKB) / 1024, RSSEndMB: float64(rss) / 1024,
		RSSPeakMB: float64(peak) / 1024,
		Threads:   threadCount(srv.pid),
		TickP50MS: ms(ticks.P50), TickP80MS: ms(ticks.P80), TickP90MS: ms(ticks.P90),
		TickP95MS: ms(ticks.P95), TickP99MS: ms(ticks.P99), TickP999MS: ms(ticks.P999),
		TickLongestMS: ms(ticks.Longest),
		SeenP50MS:     ms(seen.P50), SeenP80MS: ms(seen.P80), SeenP90MS: ms(seen.P90),
		SeenP95MS: ms(seen.P95), SeenP99MS: ms(seen.P99), SeenP999MS: ms(seen.P999),
		SeenLongestMS:     ms(seen.Longest),
		MBPerSecond:       float64(c.bytes.Load()) / elapsed / (1 << 20),
		KBPerPlayerSecond: float64(c.bytes.Load()) / elapsed / 1024 / float64(s.players),
		FramesPerSecond:   float64(c.frames.Load()) / elapsed,
		DiskMB:            float64(disk1) / (1 << 20),
		DiskMBPerMinute:   float64(disk1-disk0) / (1 << 20) / elapsed * 60,
		Closes:            c.closes.Load(), Refusals: c.refusals.Load(), Joined: c.joined.Load(),
		Warnings:  countWarnings(srv.logPath, offset),
		LoadCores: (own1 - own0) / elapsed,
	}
	return appendResult(o.out, r)
}

func ms(duration time.Duration) float64 { return float64(duration.Microseconds()) / 1000 }

func countWarnings(path string, offset int64) int64 {
	data, err := os.ReadFile(path)
	if err != nil || int64(len(data)) < offset {
		return 0
	}
	var n int64
	for line := range strings.SplitSeq(string(data[offset:]), "\n") {
		if strings.Contains(line, "level=warn") || strings.Contains(line, "level=error") {
			n++
		}
	}
	return n
}

func appendResult(out string, r result) error {
	file, err := appendFile(filepath.Join(out, "results.jsonl"))
	if err != nil {
		return err
	}
	defer file.Close()
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(file, "%s\n", line)
	return err
}

func splitList(text string) []string {
	var out []string
	for part := range strings.SplitSeq(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func intList(text string) []int {
	var out []int
	for _, part := range splitList(text) {
		n, err := strconv.Atoi(part)
		if err == nil {
			out = append(out, n)
		}
	}
	return out
}

func contains(list []string, item string) bool {
	return slices.Contains(list, item)
}

// appendFile opens a file to add lines to it.
func appendFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
}

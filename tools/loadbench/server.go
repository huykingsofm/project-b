package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// runningServer is a server that the benchmark started, kept to the processors that it was given.
type runningServer struct {
	cmd     *exec.Cmd
	pid     int
	url     string
	dataDir string
	logPath string
	done    chan struct{}
}

var listening = regexp.MustCompile(`listening (\S+)`)

// startServer starts the program of a version on a world, on the processors that are given and
// with as many threads for Go, and waits until it listens. Its output goes to a file.
func startServer(
	binary, world, runDir string, cpus []int, tick time.Duration,
) (*runningServer, error) {
	s := &runningServer{
		dataDir: filepath.Join(runDir, "data"), logPath: filepath.Join(runDir, "server.log"),
		done: make(chan struct{}),
	}
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return nil, err
	}
	logFile, err := os.Create(s.logPath)
	if err != nil {
		return nil, err
	}
	args := []string{
		"-c", cpuList(cpus), binary, "-dir", s.dataDir, "-world", world, "-addr", "127.0.0.1:0",
		"-tick", tick.String(),
	}
	s.cmd = exec.Command("taskset", args...)
	s.cmd.Env = append(os.Environ(), "GOMAXPROCS="+strconv.Itoa(len(cpus)))
	stdout, err := s.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	s.cmd.Stderr = logFile
	if err := s.cmd.Start(); err != nil {
		return nil, err
	}
	s.pid = s.cmd.Process.Pid
	found := make(chan string, 1)
	go func() {
		defer logFile.Close()
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Fprintln(logFile, line)
			if m := listening.FindStringSubmatch(line); m != nil {
				select {
				case found <- m[1]:
				default:
				}
			}
		}
	}()
	go func() {
		_ = s.cmd.Wait()
		close(s.done)
	}()
	select {
	case address := <-found:
		s.url = "ws://" + address + "/ws"
		return s, nil
	case <-s.done:
		return nil, fmt.Errorf("the server ended before it listened: see %s", s.logPath)
	case <-time.After(60 * time.Second):
		s.stop()
		return nil, fmt.Errorf("the server did not listen in a minute: see %s", s.logPath)
	}
}

// stop ends the server and waits for it.
func (s *runningServer) stop() {
	_ = s.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-s.done:
	case <-time.After(20 * time.Second):
		_ = s.cmd.Process.Kill()
		<-s.done
	}
}

// tickSummary is what the server logged of the time of the ticks of its zonelayer, over the lines
// that came after a point of its log.
type tickSummary struct {
	Lines   int
	P50     time.Duration
	P99     time.Duration
	Longest time.Duration
}

var (
	tickLine   = regexp.MustCompile(`the time of the ticks of an engine`)
	engineAt   = regexp.MustCompile(`engine=(\d+)`)
	durationOf = map[string]*regexp.Regexp{
		"p50":     regexp.MustCompile(`p50=(\S+)`),
		"p99":     regexp.MustCompile(`p99=(\S+)`),
		"longest": regexp.MustCompile(`longest=(\S+)`),
	}
)

// zoneLayerType is the type of the engine of a zonelayer, in the top 8 bits of its ID.
const zoneLayerType = 3

// tickTimesSince reads the summaries that the zonelayer logged after the offset: the median of the
// p50, the largest p99 and the longest tick.
func (s *runningServer) tickTimesSince(offset int64) tickSummary {
	data, err := os.ReadFile(s.logPath)
	if err != nil || int64(len(data)) < offset {
		return tickSummary{}
	}
	var out tickSummary
	var p50s []time.Duration
	for line := range strings.SplitSeq(string(data[offset:]), "\n") {
		if !tickLine.MatchString(line) {
			continue
		}
		m := engineAt.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id, _ := strconv.ParseUint(m[1], 10, 64)
		if id>>56 != zoneLayerType {
			continue
		}
		get := func(name string) time.Duration {
			found := durationOf[name].FindStringSubmatch(line)
			if found == nil {
				return 0
			}
			d, _ := time.ParseDuration(strings.Trim(found[1], `"`))
			return d
		}
		out.Lines++
		p50s = append(p50s, get("p50"))
		out.P99 = max(out.P99, get("p99"))
		out.Longest = max(out.Longest, get("longest"))
	}
	if len(p50s) > 0 {
		out.P50 = medianOf(p50s)
	}
	return out
}

// logSize is how long the log of the server is now.
func (s *runningServer) logSize() int64 {
	info, err := os.Stat(s.logPath)
	if err != nil {
		return 0
	}
	return info.Size()
}

// buildAt builds the server of a version of the repository, in a directory, with `go build`: a
// version of git is taken out into the directory first.
func buildAt(ctx context.Context, repo, ref, dir string) (string, error) {
	source := filepath.Join(dir, "source")
	if err := os.MkdirAll(source, 0o755); err != nil {
		return "", err
	}
	archive := exec.CommandContext(ctx, "git", "-C", repo, "archive", ref)
	untar := exec.CommandContext(ctx, "tar", "-x", "-C", source)
	pipe, err := archive.StdoutPipe()
	if err != nil {
		return "", err
	}
	untar.Stdin = pipe
	if err := untar.Start(); err != nil {
		return "", err
	}
	if err := archive.Run(); err != nil {
		return "", fmt.Errorf("git archive %s: %w", ref, err)
	}
	if err := untar.Wait(); err != nil {
		return "", err
	}
	binary := filepath.Join(dir, "game")
	build := exec.CommandContext(ctx, "go", "build", "-o", binary, "./server/cmd/game")
	build.Dir = source
	if output, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build at %s: %w\n%s", ref, err, output)
	}
	return binary, nil
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// clockTicksPerSecond is what /proc counts the time of a process in: 100 on Linux.
const clockTicksPerSecond = 100

// cpuSeconds is the time that the process has spent running, in seconds: user and system.
func cpuSeconds(pid int) (float64, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	// the name of the process is in brackets and may hold spaces: the fields count from the last
	// bracket
	text := string(data)
	fields := strings.Fields(text[strings.LastIndex(text, ")")+2:])
	if len(fields) < 13 {
		return 0, fmt.Errorf("the stat of the process %d is short", pid)
	}
	user, err := strconv.ParseUint(fields[11], 10, 64)
	if err != nil {
		return 0, err
	}
	system, err := strconv.ParseUint(fields[12], 10, 64)
	if err != nil {
		return 0, err
	}
	return float64(user+system) / clockTicksPerSecond, nil
}

// memoryKB is what the process holds in memory now (resident) and the most it has held, in
// kilobytes.
func memoryKB(pid int) (resident, peak int64, err error) {
	file, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		name, rest, ok := strings.Cut(scanner.Text(), ":")
		if !ok {
			continue
		}
		value := func() int64 {
			n, _ := strconv.ParseInt(strings.Fields(rest)[0], 10, 64)
			return n
		}
		switch name {
		case "VmRSS":
			resident = value()
		case "VmHWM":
			peak = value()
		}
	}
	return resident, peak, scanner.Err()
}

// threadCount is how many threads the process has.
func threadCount(pid int) int {
	entries, err := os.ReadDir(fmt.Sprintf("/proc/%d/task", pid))
	if err != nil {
		return 0
	}
	return len(entries)
}

// directorySize is how many bytes the files under a directory take.
func directorySize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil //nolint:nilerr // a file that goes away while it is counted is not counted
		}
		if info, infoErr := entry.Info(); infoErr == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// ownCPUSeconds is the time that this program has spent running, in seconds.
func ownCPUSeconds() float64 {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0
	}
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano()).Seconds()
}

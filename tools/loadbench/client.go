package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// clientResult is what the real clients measured of themselves: bench/clients.test.ts writes it.
type clientResult struct {
	Version                 string  `json:"version"`
	Clients                 int     `json:"clients"`
	Seconds                 float64 `json:"seconds"`
	CPUMsPerSecond          float64 `json:"cpuMsPerSecond"`
	CPUMsPerSecondPerClient float64 `json:"cpuMsPerSecondPerClient"`
	HeapMBTotal             float64 `json:"heapMBTotal"`
	HeapMBPerClient         float64 `json:"heapMBPerClient"`
	HeapMBGrowthInMeasure   float64 `json:"heapMBGrowthInMeasure"`
	RSSMB                   float64 `json:"rssMB"`
	EntitiesAverage         float64 `json:"entitiesAverage"`
	EntitiesMost            int     `json:"entitiesMost"`
	Failures                int     `json:"failures"`
	Closed                  int     `json:"closed"`
}

// runClients measures the clients of a version: its server on four processors with a crowd of
// players walking about, and some real clients of the same version among them, in a process of
// their own on the processors of the players.
func runClients(o options, v version) error {
	if len(o.serverCPUs) < 4 {
		return fmt.Errorf("the run of the clients needs four processors for the server")
	}
	name := v.name + "-clients"
	fmt.Printf("%s: start %s\n", time.Now().Format("15:04:05"), name)
	if err := prepareClient(o, v); err != nil {
		return err
	}
	runDir := filepath.Join(o.out, "runs", name)
	srv, err := startServer(v.binary, v.world, runDir, o.serverCPUs[:4], 50*time.Millisecond)
	if err != nil {
		return err
	}
	defer srv.stop()
	c := &crowd{url: srv.url, behaviour: spread}
	defer c.stop()
	if err := c.join(o.clientBot, 0, 1); err != nil {
		return err
	}
	time.Sleep(o.warmup)
	result := filepath.Join(o.out, "runs", name, "client.json")
	repo, _ := filepath.Abs(o.repo)
	_ = repo
	cmd := exec.Command(
		"taskset", "-c", cpuList(o.loadCPUs), "npx", "vitest", "run", "--config",
		"vitest.bench.config.ts",
	)
	cmd.Dir = v.clientDir
	cmd.Env = append(os.Environ(),
		"LB_URL="+srv.url, "LB_VERSION="+v.name, "LB_CLIENTS="+strconv.Itoa(o.clients),
		"LB_WARM_MS="+strconv.Itoa(int(o.warmup.Milliseconds())),
		"LB_MEASURE_MS="+strconv.Itoa(int(o.measure.Milliseconds())), "LB_OUT="+result,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("the clients: %w\n%s", err, output)
	}
	data, err := os.ReadFile(result)
	if err != nil {
		return err
	}
	var r clientResult
	if err := json.Unmarshal(data, &r); err != nil {
		return err
	}
	file, err := appendFile(filepath.Join(o.out, "clients.jsonl"))
	if err != nil {
		return err
	}
	defer file.Close()
	line, _ := json.Marshal(r)
	_, err = fmt.Fprintf(file, "%s\n", line)
	return err
}

// prepareClient puts the benchmark of the clients in the client of a version, and the packages
// that it runs on: the client of an old version is a copy taken out of git, which has none.
func prepareClient(o options, v version) error {
	repo, err := filepath.Abs(o.repo)
	if err != nil {
		return err
	}
	for _, name := range []string{"vitest.bench.config.ts", "bench/clients.test.ts"} {
		data, err := os.ReadFile(filepath.Join(repo, "client", name))
		if err != nil {
			return err
		}
		target := filepath.Join(v.clientDir, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o600); err != nil {
			return err
		}
	}
	modules := filepath.Join(v.clientDir, "node_modules")
	if _, err := os.Lstat(modules); err != nil {
		return os.Symlink(filepath.Join(repo, "client", "node_modules"), modules)
	}
	return nil
}

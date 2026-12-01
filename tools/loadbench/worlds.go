package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// The world that the benchmark runs on: the config, the entities and the placements of world 1 on a
// map of the same size with no water, so that a player who walks in a straight line is not stopped
// by a river, one zonelayer that holds every player, and the time of the ticks logged often.
const (
	benchLogTicksEvery   = 200
	benchLayerCapacity   = 3000
	sightVariableOfWorld = "world.join.sight_units"
)

// makeWorld writes the world file of a version, and the files that it points to, in a directory,
// and returns the path of the world file. The version that has no sight does not know the variable
// of the sight, and refuses a file that gives it.
func makeWorld(repo, dir string, withSight bool) (string, error) {
	var world map[string]any
	if err := readJSON(filepath.Join(repo, "test", "world-test-big.json"), &world); err != nil {
		return "", err
	}
	config, _ := world["config"].(map[string]any)
	if config == nil {
		return "", fmt.Errorf("the world file of the tests has no config")
	}
	config["engine.log_tick_times_every_ticks"] = benchLogTicksEvery
	if !withSight {
		delete(config, sightVariableOfWorld)
	}
	world["cwd"] = "configs"
	world["zones"] = []any{map[string]any{
		"map": "maps/bench.json", "tickMs": 50, "layers": 1, "capacity": benchLayerCapacity,
		"regenEveryMs": 500,
	}}
	var mapFile map[string]any
	village := filepath.Join(repo, "test", "configs", "maps", "big.json")
	if err := readJSON(village, &mapFile); err != nil {
		return "", err
	}
	delete(mapFile, "wallRows")
	if err := writeJSON(filepath.Join(dir, "configs", "maps", "bench.json"), mapFile); err != nil {
		return "", err
	}
	entities, err := os.ReadFile(filepath.Join(repo, "test", "configs", "entities.json"))
	if err != nil {
		return "", err
	}
	target := filepath.Join(dir, "configs", "entities.json")
	if err := os.WriteFile(target, entities, 0o600); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "world.json")
	return path, writeJSON(path, world)
}

func readJSON(path string, into any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

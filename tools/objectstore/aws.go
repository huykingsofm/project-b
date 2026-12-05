package objectstore

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// run runs the program of the store with its profile, and returns what it printed; its error
// holds what it said when it failed.
func (store Store) run(args ...string) (string, error) {
	command := exec.Command(store.AWS, append(args, "--profile", store.Profile)...)
	var out, problem bytes.Buffer
	command.Stdout, command.Stderr = &out, &problem
	if err := command.Run(); err != nil {
		said := strings.TrimSpace(problem.String())
		return "", fmt.Errorf("%s %s: %w: %s", store.AWS, args[0], err, said)
	}
	return out.String(), nil
}

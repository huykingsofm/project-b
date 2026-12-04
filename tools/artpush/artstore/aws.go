package artstore

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// run runs the program of the store with the profile of the options, and returns what it printed;
// its error holds what it said when it failed.
func run(o Options, args ...string) (string, error) {
	command := exec.Command(o.AWS, append(args, "--profile", o.Profile)...)
	var out, problem bytes.Buffer
	command.Stdout, command.Stderr = &out, &problem
	if err := command.Run(); err != nil {
		said := strings.TrimSpace(problem.String())
		return "", fmt.Errorf("%s %s: %w: %s", o.AWS, args[0], err, said)
	}
	return out.String(), nil
}

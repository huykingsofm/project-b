// Package configtest makes the configuration that tests run with: the document of a world, with
// the value of every variable that the program under test declares.
package configtest

import (
	"maps"
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
)

// platform is the value of every variable of the platform, as a test world has them.
var platform = map[string]string{
	"action.max_depth":                      "4",
	"bounce.max_attempts":                   "3",
	"checkpoint.every_ticks":                "600",
	"engine.log_tick_times_every_ticks":     "6000",
	"eventlog.hash_every_ticks":             "20",
	"replay.line_cache_every_ticks":         "600",
	"unsettled_messages.resend_first_ticks": "20",
	"unsettled_messages.resend_most_ticks":  "200",
	"unsettled_messages.resend_step_ticks":  "20",
}

// Document returns the values of the platform joined with the values of the others, for the
// variables that the program declares, as the text of their JSON: a document that is a whole
// configuration when every variable of the program has a value in one of them. The others win.
func Document(others ...map[string]string) map[string]string {
	all := maps.Clone(platform)
	for _, other := range others {
		maps.Copy(all, other)
	}
	document := map[string]string{}
	for _, name := range config.Names() {
		if text, ok := all[name]; ok {
			document[name] = text
		}
	}
	return document
}

// Snapshot is the configuration of Document. It fails the test when a variable has no value.
func Snapshot(t testing.TB, others ...map[string]string) *config.Snapshot {
	t.Helper()
	snapshot, err := config.Build(Document(others...))
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

// Store is a store that holds the configuration of Document. It fails the test when a variable
// has no value.
func Store(t testing.TB, others ...map[string]string) *config.Store {
	t.Helper()
	store, err := config.NewStore(Document(others...))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

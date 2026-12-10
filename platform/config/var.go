package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/huykingsofm/project-b/shared/stablemap"
)

// std is the registry that NewVar uses.
var std = newRegistry()

// Var is a declared variable of type T. Get reads its value from a Snapshot.
type Var[T any] struct {
	name     string
	position int
}

// NewVar declares a variable of type T with options (limits, flags, and a parser of its own when
// json.Unmarshal is not the way the value is written). It has no default: the value comes from the
// document that the configuration is loaded from, which must give every variable. Call it while
// the program starts.
func NewVar[T any](name string, opts ...Option[T]) Var[T] {
	return declare(std, name, opts)
}

func declare[T any](r *registry, name string, opts []Option[T]) Var[T] {
	s := spec[T]{parse: func(text string) (T, error) {
		var v T
		if err := json.Unmarshal([]byte(text), &v); err != nil {
			return v, fmt.Errorf("%q is not a valid %T: %w", text, v, err)
		}
		return v, nil
	}}
	for _, o := range opts {
		o(&s)
	}
	parse := func(text string) (any, error) {
		v, err := s.parse(text)
		if err != nil {
			return nil, err
		}
		if err := s.check(v); err != nil {
			return nil, err
		}
		return v, nil
	}
	position := r.add(declaration{name: name, fixed: s.fixed, public: s.public, parse: parse})
	return Var[T]{name: name, position: position}
}

// Name is the name the variable was declared with.
func (v Var[T]) Name() string { return v.name }

// Get returns the value of the variable in s, or the zero value of its type when s is nil or holds
// none. A value that is a slice or a map is shared by every reader of the snapshot: do not change
// it.
func (v Var[T]) Get(readOnlySnapshot ReadOnlySnapshot) T {
	var zero T
	if readOnlySnapshot == nil {
		return zero
	}
	if value, ok := readOnlySnapshot.lookup(v.position); ok {
		if typed, isT := value.(T); isT {
			return typed
		}
	}
	return zero
}

// declaration is what the registry keeps of a variable. It carries everything that depends on
// the type of the variable, so the registry and the snapshot never look at a type.
type declaration struct {
	name   string
	fixed  bool // the value is never changed after it is first loaded
	public bool // the value is told to the clients when they log in
	// parse reads the text of a value into the type of the variable and checks its options.
	parse func(text string) (any, error)
}

// registry is the set of declared variables. Variables are declared once, while packages are
// initialized; the first snapshot freezes the registry, so every snapshot has a value for every
// variable.
type registry struct {
	mu     sync.Mutex
	decls  []declaration
	byName map[string]int
	frozen bool
}

func newRegistry() *registry { return &registry{byName: map[string]int{}} }

// declarations returns the declared variables, in the order they were declared. It ends the
// declaration of variables, as a snapshot does.
func (registry *registry) declarations() []declaration {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.frozen = true
	return registry.decls
}

func (registry *registry) add(d declaration) int {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	switch {
	case d.name == "":
		panic("config: a variable needs a name")
	case registry.frozen:
		panic(fmt.Sprintf("config: %q is declared after the first snapshot was built", d.name))
	}
	if _, dup := registry.byName[d.name]; dup {
		panic(fmt.Sprintf("config: %q is declared twice", d.name))
	}
	registry.byName[d.name] = len(registry.decls)
	registry.decls = append(registry.decls, d)
	return len(registry.decls) - 1
}

// build makes a snapshot from the document, which is the text of a JSON value by variable name and
// must give every declared variable. Every value is parsed into the type of its variable and
// checked against its options: if any of them is wrong, or a variable is missing, no snapshot is
// made and the error names each one, so a bad document never replaces a good configuration. A name
// that is not declared keeps its text, after the declared ones and in the order of the names, and
// is read by Lazy: what a mechanism reads by a name that it only knows when it runs (a skill by
// its name) is not declared beforehand.
func (registry *registry) build(document map[string]string) (*Snapshot, error) {
	registry.mu.Lock()
	registry.frozen = true
	decls := registry.decls
	registry.mu.Unlock()

	vals := make([]any, len(decls))
	var texts stablemap.Map[string, string]
	var errs []error
	var missing []string
	for i, d := range decls {
		text, ok := document[d.name]
		if !ok {
			missing = append(missing, d.name)
			continue
		}
		v, perr := d.parse(text)
		if perr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", d.name, perr))
			continue
		}
		vals[i] = v
		texts.Set(d.name, text)
	}
	if len(missing) > 0 {
		errs = append(
			errs, fmt.Errorf("the document gives no value for %s", strings.Join(missing, ", ")),
		)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	for _, name := range slices.Sorted(maps.Keys(document)) {
		if _, declared := registry.byName[name]; !declared {
			texts.Set(name, document[name])
		}
	}
	return &Snapshot{vals: vals, texts: texts}, nil
}

// names returns the names of the declared variables, in the order they were declared.
func (registry *registry) names() []string {
	decls := registry.declarations()
	names := make([]string, 0, len(decls))
	for _, d := range decls {
		names = append(names, d.name)
	}
	return names
}

// declares says whether the name is a declared variable.
func (registry *registry) declares(name string) bool {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	_, declared := registry.byName[name]
	return declared
}

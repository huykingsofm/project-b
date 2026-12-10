package config

import (
	"fmt"
	"iter"
	"maps"
	"reflect"
	"strings"

	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/stablemap"
)

// ReadOnlySnapshot is what a reader of the configuration is given: the value of every variable
// through Var.Get. Only a *Snapshot is one, so no one outside this package can make
// a configuration that a variable would read, and no one can change one.
type ReadOnlySnapshot interface {
	// lookup returns the value of the variable at the index, and false when there is none.
	lookup(position int) (any, bool)
	// text returns the text of the value that was given for the name, declared or not, and false
	// when none was.
	text(name string) (string, bool)
}

var _ ReadOnlySnapshot = (*Snapshot)(nil)

// Snapshot is the value of every variable at one moment, and the text of the JSON value of each
// variable that was set, which is what it was built from. It never changes after it is built, so
// any number of goroutines can read it, and a tick that reads one snapshot at its start sees one
// configuration.
type Snapshot struct {
	vals  []any
	texts stablemap.Map[string, string] // by name, in the order of the names
}

// DecodeSnapshot reads what Encode wrote, and builds the snapshot of the texts again. It returns an
// error for bytes that are cut, or texts that no snapshot can be made of.
func DecodeSnapshot(reader *binary.Reader) (*Snapshot, error) {
	n := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if n > uint64(reader.Left()) { // a variable takes at least two bytes
		return nil, fmt.Errorf("%w: %d variables", binary.ErrShort, n)
	}
	texts := make(map[string]string, n)
	for range n {
		name, text := reader.String(), reader.String()
		if err := reader.Err(); err != nil {
			return nil, err
		}
		texts[name] = text
	}
	return Build(texts)
}

// Build returns the snapshot of the document, which must give every declared variable. It keeps
// the text of a name that is not declared too, which Lazy reads.
func Build(document map[string]string) (*Snapshot, error) {
	return std.build(document)
}

// Names returns the names of the declared variables, in the order they were declared. The first
// call, like Build, ends the declaration of variables.
func Names() []string { return std.names() }

// Texts returns the name of each variable that was set, the declared ones in the order of the names
// and then the ones that are not declared, with the text of its JSON value: what Build makes the
// same snapshot from.
func (snapshot *Snapshot) Texts() iter.Seq2[string, string] { return snapshot.texts.All() }

// Encode writes the texts of the variables that were set, declared or not, which is all that
// DecodeSnapshot needs.
func (snapshot *Snapshot) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(snapshot.texts.Len()))
	for name, text := range snapshot.texts.All() {
		writer.String(name)
		writer.String(text)
	}
}

// PublicTexts returns the text of the value of each variable that is public, by name: what the
// clients are told when they log in.
func (snapshot *Snapshot) PublicTexts() map[string]string {
	texts := map[string]string{}
	for _, d := range std.declarations() {
		if d.public {
			text, _ := snapshot.texts.Get(d.name)
			texts[d.name] = text
		}
	}
	return texts
}

// Apply returns the snapshot that has the variables of set at the text of their value, and every
// other variable as s has it. A name that no variable declares is set the same way, and taken away
// by an empty text. It returns s itself when no variable ends with another value than it
// had, and an error, with no snapshot, when a value is wrong or when it changes a fixed variable.
func (snapshot *Snapshot) Apply(set map[string]string) (*Snapshot, error) {
	texts := maps.Collect(snapshot.texts.All())
	maps.Copy(texts, set)
	for name, text := range set {
		if text == "" && !std.declares(name) {
			delete(texts, name) // a name that no variable declares is taken away by an empty text
		}
	}
	next, err := Build(texts)
	if err != nil {
		return nil, err
	}
	if err := next.checkFixed(snapshot); err != nil {
		return nil, err
	}
	if len(next.Diff(snapshot)) == 0 {
		return snapshot, nil
	}
	return next, nil
}

// checkFixed returns an error that names every fixed variable whose value in s is not the one in
// before.
func (snapshot *Snapshot) checkFixed(before *Snapshot) error {
	var changed []string
	for i, d := range std.declarations() {
		if !d.fixed {
			continue
		}
		was, _ := before.lookup(i)
		now, _ := snapshot.lookup(i)
		if !reflect.DeepEqual(was, now) {
			changed = append(changed, d.name)
		}
	}
	if len(changed) > 0 {
		return fmt.Errorf("a fixed variable cannot be changed: %s", strings.Join(changed, ", "))
	}
	return nil
}

// Diff returns the names of the variables whose value in s is not the value in other, in the order
// they were declared, and then the names that are not declared and whose text is not the same. A
// nil other, or one that is not a snapshot of this package, has no value for any variable.
func (snapshot *Snapshot) Diff(other ReadOnlySnapshot) []string {
	var changed []string
	for i, d := range std.declarations() {
		mine, _ := snapshot.lookup(i)
		theirs := any(nil)
		if other != nil {
			theirs, _ = other.lookup(i)
		}
		if !reflect.DeepEqual(mine, theirs) {
			changed = append(changed, d.name)
		}
	}
	return append(changed, snapshot.undeclaredDiff(other)...)
}

// undeclaredDiff returns the names that the registry does not declare and whose text in s is not
// the text in other, or that only one of them has.
func (snapshot *Snapshot) undeclaredDiff(other ReadOnlySnapshot) []string {
	var changed []string
	theirs, isSnapshot := other.(*Snapshot)
	for name, text := range snapshot.texts.All() {
		if std.declares(name) {
			continue
		}
		if theirText, has := theirs.text(name); !isSnapshot || !has || theirText != text {
			changed = append(changed, name)
		}
	}
	if !isSnapshot {
		return changed
	}
	for name := range theirs.texts.All() {
		if _, has := snapshot.texts.Get(name); !has && !std.declares(name) {
			changed = append(changed, name)
		}
	}
	return changed
}

// Text returns the text of the JSON value that was given for the name, declared or not, and false
// when none was.
func (snapshot *Snapshot) Text(name string) (string, bool) { return snapshot.text(name) }

func (snapshot *Snapshot) text(name string) (string, bool) {
	if snapshot == nil {
		return "", false
	}
	return snapshot.texts.Get(name)
}

func (snapshot *Snapshot) lookup(position int) (any, bool) {
	if snapshot == nil || position >= len(snapshot.vals) {
		return nil, false
	}
	return snapshot.vals[position], true
}

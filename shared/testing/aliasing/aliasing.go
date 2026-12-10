// Package aliasing finds the places where two values of a program share memory that can be changed,
// which a copy that was meant to be separate must not do. It is for tests: it uses reflect, and
// walks everything a value can reach, unexported fields too. It imports nothing of the project.
//
// Disjoint says whether two values share a map, a pointer, a channel, or the array behind a slice.
// CheckCloneable says whether a type obeys the rule of data that is copied: it is a value, or it
// has a Clone method that copies everything it holds.
package aliasing

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// Disjoint returns nil when a and b share no memory that can be changed, and otherwise an error
// that says, by the path to each, what they share. Strings are not looked at: they cannot be
// changed. Functions are not looked at either: two closures of one function literal have one
// address.
func Disjoint(a, b any) error {
	ra, rb := collect(reflect.ValueOf(a)), collect(reflect.ValueOf(b))
	sort.Slice(ra, func(i, j int) bool { return ra[i].start < ra[j].start })
	sort.Slice(rb, func(i, j int) bool { return rb[i].start < rb[j].start })
	var shared []string
	for i, j := 0, 0; i < len(ra) && j < len(rb); {
		x, y := ra[i], rb[j]
		if x.start < y.end && y.start < x.end {
			shared = append(shared, fmt.Sprintf("%s and %s", x.path, y.path))
			if len(shared) == 5 {
				break
			}
		}
		if x.end <= y.end {
			i++
		} else {
			j++
		}
	}
	if len(shared) > 0 {
		return fmt.Errorf("the values share memory: %s", strings.Join(shared, "; "))
	}
	return nil
}

// CheckCloneable returns nil when t obeys the rule of data that is copied, and otherwise an error
// that says, by the path of its fields, where it does not.
//
//   - A value type (numbers, bool, string, and arrays and structs of them) is copied by assignment.
//   - Any other type must have a method Clone() T (or Clone() *T, or Clone() I for an interface I
//     that *T implements), which is trusted to copy what
//     the type holds. What the type holds is still looked at: a slice, a map or a pointer inside it
//     is allowed, but the types they hold must be values or have Clone too, because a container
//     copies them with Clone when they have it and by assignment when they have not.
//   - A channel and a function are never allowed. An interface is allowed when Rules says so, and
//     as the key of a map, because a key is an identifier.
func CheckCloneable(t reflect.Type, rules Rules) error {
	c := checker{rules: rules, active: map[reflect.Type]bool{}}
	return c.element(t, t.String(), false, false)
}

// Rules are what CheckCloneable allows besides values and types with Clone.
type Rules struct {
	// Interfaces are interface types that may be held. An interface held in a state is implemented
	// only by value types, which the type itself cannot say: whoever allows one says it is so.
	Interfaces []reflect.Type
	// Shared are types that may be shared on purpose because they never change once made, like the
	// map of a zone. They are named by the type that is shared, for example *tilemap.TileMap.
	Shared []reflect.Type
	// Boundary is for the types of what crosses from one goroutine to another (a command, an
	// action, an event): a struct of such a type is accepted when each of its fields is a value or
	// has Clone, without a Clone of its own, because it is the one that stores a field that copies
	// it. Without it a struct that holds anything but values must have Clone itself.
	Boundary bool
	// Skip are fields that are not data and are not copied, named "type.field" as reflect writes
	// the type (for example "*zonelayer.State.events").
	Skip []string
}

func (rules Rules) has(list []reflect.Type, t reflect.Type) bool {
	return slices.Contains(list, t)
}

// ref is a piece of memory that a value refers to: the map, the pointee or the array behind a
// slice.
type ref struct {
	start, end uintptr
	path       string
}

type visit struct {
	addr uintptr
	typ  reflect.Type
}

type checker struct {
	rules  Rules
	active map[reflect.Type]bool
}

// element checks a type that is held as a value, as an element of a container or a field: it is a
// value, or a type with Clone whose contents are right too. Inside a type with Clone (trusted) a
// slice, a map or a pointer is a structure of that type, which its Clone copies, and only the types
// at its leaves are looked at. That is as far as a type can see: a container whose element is
// itself a slice would share it, and Disjoint finds that on a value that holds data.
func (checker *checker) element(t reflect.Type, path string, isKey, trusted bool) error {
	switch {
	case pure(t) || checker.rules.has(checker.rules.Shared, t):
		return nil
	case trusted && (t.Kind() == reflect.Slice || t.Kind() == reflect.Array ||
		t.Kind() == reflect.Map || t.Kind() == reflect.Pointer):
		// a structure inside a type with Clone: that Clone is trusted to copy it, and its leaves
		// are looked at
		return checker.held(t, path)
	case t.Kind() == reflect.Interface:
		if checker.rules.has(checker.rules.Interfaces, t) || isKey {
			return nil
		}
		return fmt.Errorf("%s is the interface %s, which the rules do not allow", path, t)
	case t.Kind() == reflect.Chan || t.Kind() == reflect.Func || t.Kind() == reflect.UnsafePointer:
		return fmt.Errorf("%s is a %s, which cannot be copied", path, t.Kind())
	case !hasClone(t) && t.Kind() == reflect.Struct && checker.rules.Boundary:
		for f := range t.Fields() {
			if slices.Contains(checker.rules.Skip, t.String()+"."+f.Name) {
				continue
			}
			if err := checker.element(f.Type, path+"."+f.Name, false, false); err != nil {
				return err
			}
		}
		return nil
	case !hasClone(t):
		return fmt.Errorf("%s is %s, which holds a reference and has no Clone method", path, t)
	}
	if checker.active[t] {
		return nil // a type that holds itself: looked at where it began
	}
	checker.active[t] = true
	defer delete(checker.active, t)
	return checker.contents(t, path)
}

// contents checks what a type with Clone holds: its Clone copies it, so references are allowed in
// it, but the types they lead to are checked as elements.
func (checker *checker) contents(t reflect.Type, path string) error {
	switch t.Kind() {
	case reflect.Struct:
		for f := range t.Fields() {
			if slices.Contains(checker.rules.Skip, t.String()+"."+f.Name) ||
				slices.Contains(checker.rules.Skip, "*"+t.String()+"."+f.Name) {
				continue
			}
			if err := checker.held(f.Type, path+"."+f.Name); err != nil {
				return err
			}
		}
		return nil
	default:
		return checker.held(t, path)
	}
}

// held checks a type that is a field of a type with Clone.
func (checker *checker) held(t reflect.Type, path string) error {
	switch t.Kind() {
	case reflect.Slice, reflect.Array, reflect.Pointer:
		if checker.rules.has(checker.rules.Shared, t) {
			return nil
		}
		return checker.element(t.Elem(), path+"[]", false, true)
	case reflect.Map:
		if err := checker.element(t.Key(), path+"[key]", true, true); err != nil {
			return err
		}
		return checker.element(t.Elem(), path+"[value]", false, true)
	case reflect.Struct:
		if pure(t) || hasClone(t) {
			return checker.element(t, path, false, true)
		}
		return checker.contents(t, path) // part of the same implementation
	default:
		return checker.element(t, path, false, true)
	}
}

func collect(value reflect.Value) []ref {
	var out []ref
	walk(value, "value", map[visit]bool{}, &out)
	return out
}

func add(out *[]ref, start uintptr, size uintptr, path string) {
	if start == 0 {
		return
	}
	*out = append(*out, ref{start: start, end: start + max(size, 1), path: path})
}

func walk(value reflect.Value, path string, seen map[visit]bool, out *[]ref) {
	switch value.Kind() {
	case reflect.Pointer:
		if value.IsNil() {
			return
		}
		add(out, value.Pointer(), value.Type().Elem().Size(), path)
		if key := (visit{value.Pointer(), value.Type()}); !seen[key] {
			seen[key] = true
			walk(value.Elem(), "(*"+path+")", seen, out)
		}
	case reflect.Map:
		if value.IsNil() {
			return
		}
		add(out, value.Pointer(), 1, path)
		if key := (visit{value.Pointer(), value.Type()}); !seen[key] {
			seen[key] = true
			it := value.MapRange()
			for it.Next() {
				walk(it.Key(), path+"[key]", seen, out)
				walk(it.Value(), path+"[value]", seen, out)
			}
		}
	case reflect.Slice:
		if value.IsNil() {
			return
		}
		// the elements of a slice of zero-size values (a set is a map to struct{}) take no memory,
		// and Go gives all such slices the same address: there is nothing there to share
		if size := value.Type().Elem().Size(); size > 0 {
			add(out, value.Pointer(), size*uintptr(value.Cap()), path)
		}
		for i := range value.Len() {
			walk(value.Index(i), fmt.Sprintf("%s[%d]", path, i), seen, out)
		}
	case reflect.Array:
		for i := range value.Len() {
			walk(value.Index(i), fmt.Sprintf("%s[%d]", path, i), seen, out)
		}
	case reflect.Struct:
		for i := range value.NumField() {
			walk(value.Field(i), path+"."+value.Type().Field(i).Name, seen, out)
		}
	case reflect.Interface:
		if !value.IsNil() {
			walk(value.Elem(), path, seen, out)
		}
	case reflect.Chan, reflect.UnsafePointer:
		if !value.IsNil() {
			add(out, value.Pointer(), 1, path)
		}
	}
}

// hasClone says whether the type, or its pointer, has a method Clone that returns the type, a
// pointer to it, or an interface that the pointer implements (a type that is copied behind an
// interface, as a state is).
func hasClone(t reflect.Type) bool {
	p := reflect.PointerTo(t)
	m, ok := p.MethodByName("Clone")
	if !ok || m.Type.NumIn() != 1 || m.Type.NumOut() != 1 {
		return false
	}
	out := m.Type.Out(0)
	return out == t || out == p || (out.Kind() == reflect.Interface && p.Implements(out))
}

// pure says whether assignment copies everything the type holds.
func pure(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128, reflect.String:
		return true
	case reflect.Array:
		return pure(t.Elem())
	case reflect.Struct:
		for field := range t.Fields() {
			if !pure(field.Type) {
				return false
			}
		}
		return true
	}
	return false
}

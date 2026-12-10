package config

import (
	"cmp"
	"fmt"
)

// Option changes how a variable is declared: a limit, a parser, or a flag. A new option is a new
// function over the spec of the declaration; nothing in this package has to change for it. A flag
// is a generic function that is given as it is, and its type is that of the variable:
// NewVar[int32]("name", Range[int32](1, 9), Public).
type Option[T any] func(*spec[T])

// Check is a limit made of a function that returns an error for a value that is not allowed: a
// value that fails it is refused.
func Check[T any](f func(T) error) Option[T] {
	return func(s *spec[T]) { s.checks = append(s.checks, f) }
}

// Min requires a value of at least lo.
func Min[T cmp.Ordered](lo T) Option[T] {
	return Check(func(v T) error {
		if v < lo {
			return fmt.Errorf("%v is below the minimum %v", v, lo)
		}
		return nil
	})
}

// Max requires a value of at most hi.
func Max[T cmp.Ordered](hi T) Option[T] {
	return Check(func(v T) error {
		if v > hi {
			return fmt.Errorf("%v is above the maximum %v", v, hi)
		}
		return nil
	})
}

// Range requires a value from lo to hi, both included.
func Range[T cmp.Ordered](lo, hi T) Option[T] {
	return Check(func(v T) error {
		if v < lo || v > hi {
			return fmt.Errorf("%v is outside %v to %v", v, lo, hi)
		}
		return nil
	})
}

// Parse replaces json.Unmarshal as the way the text of a value is read into the type of the
// variable, for a kind of value that is not written as JSON.
func Parse[T any](f func(text string) (T, error)) Option[T] {
	return func(s *spec[T]) { s.parse = f }
}

// Fixed says that the value of the variable is set when the configuration is first loaded and is
// never changed after it: a later document that gives another value is refused. It is for the
// roots of the game that what was written and what the client holds depend on.
func Fixed[T any](s *spec[T]) { s.fixed = true }

// Public says that the value of the variable is told to the clients when they log in, for the
// numbers that a client needs to act at once (the range of an attack, a cooldown).
func Public[T any](s *spec[T]) { s.public = true }

// spec is what the options of a declaration build: how the text of a value is read, the checks
// that a value has to pass, and the flags.
type spec[T any] struct {
	parse  func(text string) (T, error)
	checks []func(T) error
	fixed  bool
	public bool
}

func (spec *spec[T]) check(v T) error {
	for _, c := range spec.checks {
		if err := c(v); err != nil {
			return err
		}
	}
	return nil
}

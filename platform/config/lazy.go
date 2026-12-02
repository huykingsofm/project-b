package config

import "github.com/huykingsofm/project-b/shared/logging"

// Lazy reads the value of a name that no package declares, when the mechanism that needs it knows
// the name: a skill reads `monster.rabbit.skill.normal_attack.range_units` once it knows that the
// rabbit owns the normal attack. The text is read by parse, and the value is the fallback, with
// one line in the log, when the document gives no text for the name or parse refuses it. It never
// fails and nothing declares the name beforehand, so a new kind of thing brings its own names.
func Lazy[T any](
	s ReadOnlySnapshot, name string, parse func(text string) (T, error), fallback T,
) T {
	text, given := s.text(name)
	if !given {
		logging.Warn("config: the document gives no value, the default is used",
			"name", name, "default", fallback)
		return fallback
	}
	value, err := parse(text)
	if err != nil {
		logging.Warn("config: the value is not valid, the default is used",
			"name", name, "text", text, "err", err, "default", fallback)
		return fallback
	}
	return value
}

package state

// FormID is the form that a character is in: a number of its species, counted from 0, the first
// form. A species with one form has form 0 only. A form is a whole template of a character (its
// stats, its skills, what it does by itself, its picture), and a character takes another when a
// rule says so, keeping its place. A number is never changed or reused, because checkpoints and
// the event log write it.
type FormID uint8

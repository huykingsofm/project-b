package worldtext

import (
	"errors"
	"strings"
)

// optionKinds are the kinds of argument whose style is a list of options, each a message.
var optionKinds = map[string]bool{"plural": true, "select": true, "selectordinal": true}

// messageReader reads an ICU message from its start, keeping the names of its arguments.
type messageReader struct {
	text      string
	at        int
	arguments []string
}

// readText reads words up to the end, or up to the `}` that closes an option when inside one.
func (reader *messageReader) readText(inOption bool) error {
	for reader.at < len(reader.text) {
		switch reader.text[reader.at] {
		case '{':
			reader.at++
			if err := reader.readArgument(); err != nil {
				return err
			}
		case '}':
			if !inOption {
				return errors.New("a } closes nothing")
			}
			reader.at++
			return nil
		default:
			reader.at++
		}
	}
	if inOption {
		return errors.New("an option is not closed")
	}
	return nil
}

// readArgument reads an argument after its `{`: its name, then its kind and its style, if any.
func (reader *messageReader) readArgument() error {
	name := strings.TrimSpace(reader.readUntil(",}"))
	if name == "" {
		return errors.New("an argument has no name")
	}
	reader.arguments = append(reader.arguments, name)
	if reader.at >= len(reader.text) {
		return errors.New("an argument is not closed")
	}
	if reader.text[reader.at] == '}' {
		reader.at++
		return nil
	}
	reader.at++
	kind := strings.TrimSpace(reader.readUntil(",}"))
	if reader.at >= len(reader.text) {
		return errors.New("an argument is not closed")
	}
	if reader.text[reader.at] == '}' {
		reader.at++
		return nil
	}
	reader.at++
	if optionKinds[kind] {
		return reader.readOptions()
	}
	return reader.skipStyle()
}

// readOptions reads the options of a plural or a select, each a selector and its message, up to the
// `}` that closes the argument.
func (reader *messageReader) readOptions() error {
	for reader.at < len(reader.text) {
		switch reader.text[reader.at] {
		case '}':
			reader.at++
			return nil
		case '{':
			reader.at++
			if err := reader.readText(true); err != nil {
				return err
			}
		default:
			reader.at++
		}
	}
	return errors.New("the options of an argument are not closed")
}

// skipStyle passes over the style of a number, a date or a time, up to the `}` that closes the
// argument.
func (reader *messageReader) skipStyle() error {
	depth := 0
	for ; reader.at < len(reader.text); reader.at++ {
		switch reader.text[reader.at] {
		case '{':
			depth++
		case '}':
			if depth == 0 {
				reader.at++
				return nil
			}
			depth--
		}
	}
	return errors.New("the style of an argument is not closed")
}

// readUntil reads up to one of the stops, which it leaves to be read.
func (reader *messageReader) readUntil(stops string) string {
	start := reader.at
	for reader.at < len(reader.text) && !strings.ContainsRune(stops, rune(reader.text[reader.at])) {
		reader.at++
	}
	return reader.text[start:reader.at]
}

// messageArguments are the names of the arguments of an ICU message, in the order that they come
// and inside the options of a plural or a select too ("{count, plural, one {# {name}} other {…}}"
// names count and name). A quote is not read as an escape: the words of the content have none.
func messageArguments(message string) ([]string, error) {
	reader := &messageReader{text: message}
	if err := reader.readText(false); err != nil {
		return nil, err
	}
	return reader.arguments, nil
}

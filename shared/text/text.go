// Package text is a word that a player reads, as a key and its parameters, which a client writes
// in the language of its player, and the things of a content with their properties, which a
// description of the content names. A server that tells a Text never writes a sentence, so one
// event is the same for every viewer whatever their language (plan/en/i18n.md). It knows nothing
// of a game: the keys, the units and the kinds of thing are the game's.
package text

// The kinds of a Value.
const (
	// RawValueKind is a word that is shown as it is: a name of a player, a chat.
	RawValueKind ValueKind = iota + 1
	// QuantityValueKind is an amount in a unit ("milliseconds", "basis_points"), which the client
	// writes in the language of its player.
	QuantityValueKind
	// ThingValueKind is a thing of the content by its kind and its name ("item", "sword"), whose
	// name the client writes in the language of its player.
	ThingValueKind
	// TextValueKind is a Text inside the Text.
	TextValueKind
)

// ValueKind is what a Value holds.
type ValueKind uint8

// Text is a word that a player reads: the key of its message and its parameters, in order. A value
// (R13) with Clone.
type Text struct {
	Key    string
	Params []Param
}

// Clone copies the text and everything it holds.
func (text Text) Clone() Text {
	params := make([]Param, len(text.Params))
	for index, param := range text.Params {
		params[index] = param.Clone()
	}
	if text.Params == nil {
		params = nil
	}
	return Text{Key: text.Key, Params: params}
}

// Param is a named parameter of a Text.
type Param struct {
	Name  string
	Value Value
}

// Clone copies the parameter and its value.
func (param Param) Clone() Param { return Param{Name: param.Name, Value: param.Value.Clone()} }

// Value is the value of a parameter or of a property: one of its kinds, made by Raw, Quantity,
// Thing or Nested.
type Value struct {
	kind      ValueKind
	raw       string
	amount    int64
	unit      string
	thingKind string
	thingName string
	text      *Text
}

// Raw is a value that is shown as it is.
func Raw(word string) Value { return Value{kind: RawValueKind, raw: word} }

// Quantity is an amount in the unit.
func Quantity(amount int64, unit string) Value {
	return Value{kind: QuantityValueKind, amount: amount, unit: unit}
}

// Thing is the thing of the content of the kind and the name.
func Thing(kind, name string) Value {
	return Value{kind: ThingValueKind, thingKind: kind, thingName: name}
}

// Nested is a value that is a Text of its own.
func Nested(inside Text) Value {
	cloned := inside.Clone()
	return Value{kind: TextValueKind, text: &cloned}
}

// Kind is what the value holds.
func (value Value) Kind() ValueKind { return value.kind }

// RawWord is the word of a raw value.
func (value Value) RawWord() string { return value.raw }

// Amount is the amount of a quantity.
func (value Value) Amount() int64 { return value.amount }

// Unit is the unit of a quantity.
func (value Value) Unit() string { return value.unit }

// ThingKind is the kind of a thing.
func (value Value) ThingKind() string { return value.thingKind }

// ThingName is the name of a thing.
func (value Value) ThingName() string { return value.thingName }

// NestedText is the Text of a value that is one, a copy; an empty Text for any other.
func (value Value) NestedText() Text {
	if value.text == nil {
		return Text{}
	}
	return value.text.Clone()
}

// Clone copies the value and the Text it holds.
func (value Value) Clone() Value {
	if value.text != nil {
		cloned := value.text.Clone()
		value.text = &cloned
	}
	return value
}

// ContentThing is a thing of the content (a kind of item, a skill, a species, a stat): its kind,
// its number, the name that the configuration calls it by, and its properties, which its
// description names. A value (R13) with Clone.
type ContentThing struct {
	Kind       string
	Number     uint32
	Name       string
	Properties []Property
}

// Clone copies the thing and its properties.
func (thing ContentThing) Clone() ContentThing {
	properties := make([]Property, len(thing.Properties))
	for index, property := range thing.Properties {
		properties[index] = property.Clone()
	}
	if thing.Properties == nil {
		properties = nil
	}
	thing.Properties = properties
	return thing
}

// Property is a named property of a thing of the content, and whether a description of the thing
// shows it as a line of its own.
type Property struct {
	Name  string
	Value Value
	Shown bool
}

// Clone copies the property and its value.
func (property Property) Clone() Property {
	property.Value = property.Value.Clone()
	return property
}

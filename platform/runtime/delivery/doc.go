// Package delivery carries what the engines emit to the connections of the clients, whatever the
// game is. It has no network and no game: a gateway reads what it gives each connection, and an
// adapter of the game says what the events, the channels and the tags are.
//
// A Hub gets the events of every engine at every tick, in one queue and from one goroutine. For
// each event the game says which channels it belongs to; the events of a channel at a tick are one
// Block, built once and shared by every connection that subscribes to the channel. What a
// connection holds (its claims) and what it subscribes to are the game's to say, and a change in
// them takes effect at one exact place of the stream. That is what lets a client keep the frames it
// gets, ask for a state, and apply the frames after it without losing an event.
package delivery

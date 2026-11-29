// Package deliverygame is what the delivery of events (platform/runtime/delivery) needs of this
// game: where each event goes, what a connection subscribes to, what a connection that holds a
// character is told of each engine, and the table that says where each character is.
//
// A connection holds one claim: the person who plays (PlayerClaimKey). The tags of what it holds
// are the person, the character that the person plays, and where the character is: the zone and
// the zonelayer it stands in, which the CharacterDirectory keeps from the events of the world (who
// plays whom) and of the zonelayers (where). From the tags the game says what the connection
// subscribes to (Game.ChannelsOf), and what each engine tells it when it asks for a state (the
// View of the state, with the tags).
//
// The bytes of an event and of a view are made by a ClientEncoder, which the code that makes the
// protocol files gives.
package deliverygame

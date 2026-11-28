package delivery

// ConnectionID names a connection of a Hub.
type ConnectionID uint64

// ClaimKey names a thing that a connection holds alone: what kind of thing it is and which one of
// its kind. The meaning of both numbers is the game's: the platform never reads them.
type ClaimKey struct {
	Kind uint16
	ID   uint64
}

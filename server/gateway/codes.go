package gateway

// The close codes of a connection: those under 4000 are of the protocol of WebSocket, and those
// from 4000 are of this protocol (plan/en/protocol.md).
const (
	CloseNormal          = 1000
	CloseInternal        = 1011
	CloseInvalidFrame    = 4000
	CloseVersion         = 4001
	CloseCredentials     = 4002
	CloseQueueFull       = 4003
	CloseTooManyCommands = 4004
	CloseStopping        = 4005
	CloseReplaced        = 4006
	CloseSyncTimeout     = 4007
	CloseSilent          = 4008
)

// The refusals of the gateway: the codes under RefusalGameFrom are its own, and the game uses the
// others.
const (
	RefusalAccepted RefusalCode = 0
	RefusalTooFast  RefusalCode = 1
	RefusalGameFrom RefusalCode = 100
)

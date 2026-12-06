package state

// Gait is how a character goes: it walks, or it runs and goes faster (by the run speed bonus of its
// stats). The server says it, so that a client draws the clip of the gait.
type Gait uint8

// The gaits.
const (
	GaitWalk Gait = iota
	GaitRun
)

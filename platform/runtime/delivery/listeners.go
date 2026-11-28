package delivery

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
)

// listeners is who listens to what, for the goroutine of the Hub: the connections of each channel
// and the connections of each engine, in the order they started to listen.
type listeners struct {
	ofChannel map[Channel][]*Connection
	ofEngine  map[sim.StateID][]*Connection
}

func newListeners() *listeners {
	return &listeners{
		ofChannel: map[Channel][]*Connection{}, ofEngine: map[sim.StateID][]*Connection{},
	}
}

func (l *listeners) addChannel(channel Channel, connection *Connection) {
	l.ofChannel[channel] = append(l.ofChannel[channel], connection)
}

func (l *listeners) removeChannel(channel Channel, connection *Connection) {
	rest := slices.DeleteFunc(l.ofChannel[channel], isConnection(connection))
	if len(rest) == 0 {
		delete(l.ofChannel, channel)
		return
	}
	l.ofChannel[channel] = rest
}

func (l *listeners) addEngine(engine sim.StateID, connection *Connection) {
	l.ofEngine[engine] = append(l.ofEngine[engine], connection)
}

func (l *listeners) removeEngine(engine sim.StateID, connection *Connection) {
	rest := slices.DeleteFunc(l.ofEngine[engine], isConnection(connection))
	if len(rest) == 0 {
		delete(l.ofEngine, engine)
		return
	}
	l.ofEngine[engine] = rest
}

func isConnection(wanted *Connection) func(*Connection) bool {
	return func(c *Connection) bool { return c == wanted }
}

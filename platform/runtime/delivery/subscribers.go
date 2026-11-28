package delivery

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
)

// subscribers is who subscribes to what, for the goroutine of the Hub: the connections of each
// channel and the connections of each engine, in the order they started to subscribe.
type subscribers struct {
	ofChannel map[Channel][]*Connection
	ofEngine  map[sim.StateID][]*Connection
}

func newSubscribers() *subscribers {
	return &subscribers{
		ofChannel: map[Channel][]*Connection{}, ofEngine: map[sim.StateID][]*Connection{},
	}
}

func (l *subscribers) addChannel(channel Channel, connection *Connection) {
	l.ofChannel[channel] = append(l.ofChannel[channel], connection)
}

func (l *subscribers) removeChannel(channel Channel, connection *Connection) {
	rest := slices.DeleteFunc(l.ofChannel[channel], matchesConnection(connection))
	if len(rest) == 0 {
		delete(l.ofChannel, channel)
		return
	}
	l.ofChannel[channel] = rest
}

func (l *subscribers) addEngine(engine sim.StateID, connection *Connection) {
	l.ofEngine[engine] = append(l.ofEngine[engine], connection)
}

func (l *subscribers) removeEngine(engine sim.StateID, connection *Connection) {
	rest := slices.DeleteFunc(l.ofEngine[engine], matchesConnection(connection))
	if len(rest) == 0 {
		delete(l.ofEngine, engine)
		return
	}
	l.ofEngine[engine] = rest
}

func matchesConnection(wanted *Connection) func(*Connection) bool {
	return func(c *Connection) bool { return c == wanted }
}

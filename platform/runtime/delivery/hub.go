package delivery

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/channels"
	"github.com/huykingsofm/project-b/shared/logging"
)

// HubConfig is what a Hub is made of: the ports of the game, where the published copies of the
// engines are read, and the limits. A limit that is zero takes the value in the comment.
type HubConfig[V any] struct {
	// Tags keeps what is true of the things that connections hold
	Tags TagTracker
	// ClaimObserver is told when a connection lets go of its claims
	ClaimObserver ClaimObserver
	// Subscriptions says what a connection subscribes to
	Subscriptions SubscriptionMaker
	// Routes says which channels an event goes to
	Routes EventRouter
	// EventEncoder writes an event as bytes
	EventEncoder EventEncoder
	// Views makes the state of an engine that a connection asks for
	Views ViewBuilder[V]
	// LatestCopySource is where the published copies of the engines are read: the StateStore of the
	// cluster
	LatestCopySource stable.LatestCopySource

	// QueueSize is how many frames wait for a connection that does not read, before it is
	// closed (256)
	QueueSize int
	// BacklogWarnAt is the length of the list of the dispatcher above which it is logged (100000),
	// and WarnEvery how often at most (10 seconds)
	BacklogWarnAt int
	WarnEvery     time.Duration
	// StateEvery is the period of the rounds that answer the requests for a state (10
	// milliseconds), StateBuildsPerRound how many states a round makes at most (64), and StateWait
	// how long a request waits for the copy it needs (5 seconds)
	StateEvery          time.Duration
	StateBuildsPerRound int
	StateWait           time.Duration
	// StateMaxTicksAhead is how far above the latest tick of an engine a request may ask for a
	// state (10 ticks), and CopyLagWarnTicks how far the published copy of an engine may be behind
	// its latest tick before it is logged (10 ticks)
	StateMaxTicksAhead uint64
	CopyLagWarnTicks   uint64
}

// Hub carries the events of the engines to the connections. It is the emitter that every engine
// gives its events to, and it is safe for any goroutine to use; the events, the claims and the
// requests are all handled in order by the goroutine that Run starts.
type Hub[V any] struct {
	config HubConfig[V]
	claims *ClaimTable
	inbox  *channels.Unbounded[func()]
	states *stateServer[V]
	nextID atomic.Uint64

	// owned by the goroutine of Run
	connections map[ConnectionID]*Connection
	subscribers *subscribers
	lastTick    map[sim.StateID]uint64
}

// NewHub makes a hub. It returns an error when a port of the game is missing.
func NewHub[V any](config HubConfig[V]) (*Hub[V], error) {
	if config.Tags == nil || config.ClaimObserver == nil || config.Subscriptions == nil ||
		config.Routes == nil || config.EventEncoder == nil || config.Views == nil ||
		config.LatestCopySource == nil {
		return nil, errors.New("delivery: a hub needs every port of the game and the copies")
	}
	config.QueueSize = withDefault(config.QueueSize, 256)
	config.BacklogWarnAt = withDefault(config.BacklogWarnAt, 100000)
	config.WarnEvery = withDefault(config.WarnEvery, 10*time.Second)
	config.StateEvery = withDefault(config.StateEvery, 10*time.Millisecond)
	config.StateBuildsPerRound = withDefault(config.StateBuildsPerRound, 64)
	config.StateWait = withDefault(config.StateWait, 5*time.Second)
	config.StateMaxTicksAhead = withDefault(config.StateMaxTicksAhead, 10)
	config.CopyLagWarnTicks = withDefault(config.CopyLagWarnTicks, 10)
	h := &Hub[V]{
		config:      config,
		claims:      NewClaimTable(),
		inbox:       channels.NewUnbounded[func()](),
		connections: map[ConnectionID]*Connection{},
		subscribers: newSubscribers(),
		lastTick:    map[sim.StateID]uint64{},
	}
	h.inbox.WarnAbove(config.BacklogWarnAt, config.WarnEvery, func(backlog int) {
		logging.Warn("the queue of the dispatcher is long", "backlog", backlog)
	})
	h.states = newStateServer(h)
	return h, nil
}

// Run handles the events, the claims and the requests until the context ends, and answers the
// requests for a state on a goroutine of its own. When the context ends it handles what was sent
// before, and then closes every connection with ErrHubStopped and frees its claims.
func (hub *Hub[V]) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() { hub.states.run(ctx) })
	for {
		batch, ok := hub.inbox.Take(ctx)
		if !ok {
			break
		}
		hub.runSteps(batch)
	}
	hub.inbox.Close()
	hub.runSteps(hub.inbox.TakeNow())
	for _, id := range slices.Sorted(maps.Keys(hub.connections)) {
		hub.closeConnection(hub.connections[id], ErrHubStopped, nil)
	}
	wg.Wait()
}

// Emit is what an engine gives its events to, at every tick, with no events as well. It never
// waits.
func (hub *Hub[V]) Emit(from sim.StateID, tick uint64, events []sim.Event) {
	hub.inbox.Send(func() { hub.fanOut(from, tick, events) })
}

// EngineRetired tells the hub that an engine ended and will emit no more (an engine tells the
// emitter that has this method when it retires): the connections that subscribed to it are told
// UnsubscribedFrame, and the game forgets what it kept about it.
func (hub *Hub[V]) EngineRetired(engine sim.StateID) {
	hub.inbox.Send(func() { hub.forgetRetiredEngine(engine) })
}

// Open makes a connection, which subscribes to what the game says an empty one subscribes to. A
// connection made after the hub stopped is closed with ErrHubStopped.
func (hub *Hub[V]) Open() *Connection {
	c := newConnection(ConnectionID(hub.nextID.Add(1)), hub.config.QueueSize)
	if !hub.inbox.Send(func() {
		hub.connections[c.id] = c
		hub.refresh(c)
	}) {
		c.close(ErrHubStopped)
	}
	return c
}

// Close ends the connection: it is closed at once, its claims are free at once, and the Hub stops
// subscribing for it.
func (hub *Hub[V]) Close(connection *Connection) {
	connection.close(ErrConnectionClosed)
	releasedBefore := hub.claims.Release(connection.id)
	hub.inbox.Send(func() { hub.closeConnection(connection, ErrConnectionClosed, releasedBefore) })
}

// Takeover gives the claims to the connection, and from the next event of the stream on it
// subscribes to what the game says those claims subscribe to. A claim that another connection holds
// is taken from it, and that connection is closed with ErrReplaced; the game is told nothing of the
// claims that were taken, since they were never free, and is told of the others that the older
// connection held. It returns an error that wraps ErrClaimKindHeld and changes nothing when the
// connection would hold two claims of one kind, and ErrHubStopped when the hub has stopped.
func (hub *Hub[V]) Takeover(connection *Connection, claims []ClaimKey) error {
	replaced, err := hub.claims.Take(connection.id, claims)
	if err != nil {
		return err
	}
	if !hub.inbox.Send(func() {
		hub.closeReplaced(replaced)
		hub.refresh(connection)
	}) {
		hub.claims.Release(connection.id)
		return ErrHubStopped
	}
	return nil
}

// Holder returns the connection that holds the claim.
func (hub *Hub[V]) Holder(claim ClaimKey) (ConnectionID, bool) { return hub.claims.Holder(claim) }

// RequestState asks for the state of an engine for the connection, at the tick given or later, of
// the generation the connection was told. What comes back is a StateReadyFrame or a
// StateRefusedFrame in the queue of the connection. A repeated request for the same generation is
// ignored.
func (hub *Hub[V]) RequestState(connection *Connection, engine sim.StateID, generation,
	minTick uint64) {
	hub.inbox.Send(func() { hub.takeStateRequest(connection, engine, generation, minTick) })
}

// WaitUntilCaughtUp returns when everything that was sent to the hub before the call has been
// handled; Run must be running. Only a test uses it, to know that the hub has caught up.
func (hub *Hub[V]) WaitUntilCaughtUp() {
	handled := make(chan struct{})
	if hub.inbox.Send(func() { close(handled) }) {
		<-handled
	}
}

// Backlog is how many events, claims and requests wait to be handled.
func (hub *Hub[V]) Backlog() int { return hub.inbox.Backlog() }

// runSteps runs the steps in order.
func (hub *Hub[V]) runSteps(steps []func()) {
	for _, step := range steps {
		step()
	}
}

func (hub *Hub[V]) fanOut(from sim.StateID, tick uint64, events []sim.Event) {
	hub.lastTick[from] = tick
	blocks, changed := hub.buildBlocks(from, tick, events)
	for _, block := range blocks {
		for _, c := range block.subscribers.connections {
			c.pending = append(c.pending, block)
		}
		block.subscribers.block = nil
	}
	for _, c := range hub.subscribers.ofEngine[from] {
		blocks := c.pending
		c.pending = nil
		hub.give(c, TickFrame{
			Engine: from, Tick: tick, Generation: c.links[from].generation, Blocks: blocks,
		})
	}
	hub.refreshClaimHolders(changed)
}

// buildBlocks lets the game take each event into its tags, which is the claims that it returns
// (the connections that hold them subscribe to what they should from the next event of the stream),
// and makes one block for each channel that has an event and a connection that subscribes to it. An
// event is encoded once, however many channels it has, and not at all when no connection subscribes
// to any.
func (hub *Hub[V]) buildBlocks(
	from sim.StateID, tick uint64, events []sim.Event,
) (blocks []*Block, changed []ClaimKey) {
	// the entry of each event, encoded once, which every block that holds the event refers to
	entries := make([][]byte, len(events))
	for i, event := range events {
		// the game takes the event into what it keeps before it says where the event goes, so that
		// the places that it keeps are the ones of the engine when it emitted the event
		for _, claim := range hub.config.Tags.ApplyEvent(from, event) {
			if !slices.Contains(changed, claim) {
				changed = append(changed, claim)
			}
		}
		var entry []byte
		isEncoded := false
		for _, key := range hub.config.Routes.Resolve(from, event) {
			subs := hub.subscribers.ofChannel[Channel{Engine: from, Key: key}]
			if subs == nil {
				continue
			}
			if !isEncoded {
				entry, isEncoded = hub.config.EventEncoder.EncodeEvent(from, uint32(i), event), true
				entries[i] = entry
			}
			if len(entry) == 0 {
				break
			}
			block := subs.block
			if block == nil {
				channel := Channel{Engine: from, Key: key}
				block = &Block{Channel: channel, Tick: tick, entries: entries, subscribers: subs}
				subs.block = block
				blocks = append(blocks, block)
			}
			block.add(uint32(i))
		}
	}
	return blocks, changed
}

// dropEngine ends the subscribing of every connection to an engine that retired, and lets the game
// forget it.
func (hub *Hub[V]) forgetRetiredEngine(engine sim.StateID) {
	for _, c := range slices.Clone(hub.subscribers.ofEngine[engine]) {
		hub.unsubscribeFromEngine(c, engine)
	}
	delete(hub.lastTick, engine)
	hub.refreshClaimHolders(hub.config.Tags.ApplyEngineRetirement(engine))
}

// refreshClaimHolders makes the connections that hold the claims subscribe to what they should.
func (hub *Hub[V]) refreshClaimHolders(claims []ClaimKey) {
	for _, claim := range claims {
		if id, ok := hub.claims.Holder(claim); ok {
			if c := hub.connections[id]; c != nil {
				hub.refresh(c)
			}
		}
	}
}

// refresh makes the connection subscribe to what the game says its claims subscribe to: it starts
// the channels it did not subscribe to and stops the ones it should not, for each engine in turn.
func (hub *Hub[V]) refresh(connection *Connection) {
	if connection.isClosed() {
		return
	}
	newSubscription := map[sim.StateID]map[ChannelKey]struct{}{}
	claims := hub.claims.ClaimsOf(connection.id)
	for _, channel := range hub.config.Subscriptions.ChannelsOf(claims) {
		if newSubscription[channel.Engine] == nil {
			newSubscription[channel.Engine] = map[ChannelKey]struct{}{}
		}
		newSubscription[channel.Engine][channel.Key] = struct{}{}
	}
	for _, engine := range slices.Sorted(maps.Keys(connection.links)) {
		if _, ok := newSubscription[engine]; !ok {
			hub.unsubscribeFromEngine(connection, engine)
		}
	}
	for _, engine := range slices.Sorted(maps.Keys(newSubscription)) {
		hub.setSubscriptionsInEngine(connection, engine, newSubscription[engine])
	}
}

// setSubscriptionsInEngine makes the channels that the connection subscribes to in the engine the
// wanted ones. When it starts with the engine, or a channel starts or stops, it is a new generation
// and the connection is told: the events of a channel change the state of the engine, so what a
// client has of it is not enough for the channels it subscribes to now.
func (hub *Hub[V]) setSubscriptionsInEngine(
	connection *Connection, engine sim.StateID, wanted map[ChannelKey]struct{},
) {
	link := connection.links[engine]
	changed := false
	if link == nil {
		link = &engineLink{channels: map[ChannelKey]struct{}{}}
		connection.links[engine] = link
		hub.subscribers.addEngine(engine, connection)
		changed = true
	}
	for key := range link.channels {
		if _, ok := wanted[key]; !ok {
			hub.subscribers.removeChannel(Channel{Engine: engine, Key: key}, connection)
			delete(link.channels, key)
			changed = true
		}
	}
	for key := range wanted {
		if _, ok := link.channels[key]; !ok {
			hub.subscribers.addChannel(Channel{Engine: engine, Key: key}, connection)
			link.channels[key] = struct{}{}
			changed = true
		}
	}
	if changed {
		connection.generations[engine]++
		link.generation, link.requested = connection.generations[engine], false
		hub.give(connection, SubscribedFrame{Engine: engine, Generation: link.generation})
	}
}

func (hub *Hub[V]) unsubscribeFromEngine(connection *Connection, engine sim.StateID) {
	hub.forgetLink(connection, engine)
	hub.give(connection, UnsubscribedFrame{Engine: engine})
}

func (hub *Hub[V]) forgetLink(connection *Connection, engine sim.StateID) {
	link := connection.links[engine]
	if link == nil {
		return
	}
	for key := range link.channels {
		hub.subscribers.removeChannel(Channel{Engine: engine, Key: key}, connection)
	}
	hub.subscribers.removeEngine(engine, connection)
	delete(connection.links, engine)
}

func (hub *Hub[V]) takeStateRequest(connection *Connection, engine sim.StateID, generation,
	minTick uint64) {
	link := connection.links[engine]
	switch {
	case connection.isClosed():
		return
	case link == nil || link.generation != generation:
		hub.give(connection, StateRefusedFrame{
			Engine: engine, Generation: generation, Reason: ErrStaleGeneration,
		})
		return
	case link.requested:
		return
	case minTick > hub.lastTick[engine]+hub.config.StateMaxTicksAhead:
		hub.give(connection,
			StateRefusedFrame{Engine: engine, Generation: generation, Reason: ErrTooFarAhead})
		return
	}
	link.requested = true
	hub.states.add(stateJob[V]{
		connection: connection, engine: engine, generation: generation, minTick: minTick,
		viewer:   hub.config.Views.ViewerOf(hub.claims.ClaimsOf(connection.id)),
		deadline: time.Now().Add(hub.config.StateWait), emitted: hub.lastTick[engine],
	})
}

// give puts a frame in the queue of the connection without waiting. A connection that does not read
// is closed at once, and the hub drops what it holds, on its goroutine.
func (hub *Hub[V]) give(connection *Connection, frame Frame) {
	if connection.offer(frame) {
		logging.Warn("a connection does not read and is closed", "connection", connection.id)
		hub.inbox.Send(func() { hub.closeConnection(connection, ErrQueueFull, nil) })
	}
}

// closeReplaced closes the connections that lost a claim to a newer one. The claims that they still
// hold are freed, and the game is told of them.
func (hub *Hub[V]) closeReplaced(ids []ConnectionID) {
	for _, id := range ids {
		if older, ok := hub.connections[id]; ok {
			hub.closeConnection(older, ErrReplaced, nil)
		}
	}
}

// closeConnection ends the connection and frees what it held. The claims that it held before are
// given, since a close that is asked for frees them at once, and the game is told of all of them,
// except when the hub stops.
func (hub *Hub[V]) closeConnection(connection *Connection, reason error,
	releasedBefore []ClaimKey) {
	connection.close(reason)
	delete(hub.connections, connection.id)
	for _, engine := range slices.Sorted(maps.Keys(connection.links)) {
		hub.forgetLink(connection, engine)
	}
	released := append(releasedBefore, hub.claims.Release(connection.id)...)
	if reason != ErrHubStopped && len(released) > 0 {
		hub.config.ClaimObserver.ClaimsReleased(released)
	}
}

// withDefault is the value, or the fallback when the value is the zero value of its type.
func withDefault[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}

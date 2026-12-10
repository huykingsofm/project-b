// Package deliverytest is a toy game for the tests of the delivery: events that name their
// channels and change what claims subscribe to, and a state that is a number.
package deliverytest

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/runtime/testkit"
	"github.com/huykingsofm/project-b/platform/sim"
)

var (
	_ delivery.TagTracker          = (*Game)(nil)
	_ delivery.ClaimObserver       = (*Game)(nil)
	_ delivery.SubscriptionMaker   = (*Game)(nil)
	_ delivery.EventRouter         = (*Game)(nil)
	_ delivery.EventEncoder        = (*Game)(nil)
	_ delivery.ViewBuilder[string] = (*Game)(nil)
)

// PublishToy publishes a toy state of the engine at the tick, with the number as its total.
func PublishToy(store *stable.StateStore, engine sim.StateID, tick uint64, total int64) {
	state := testkit.NewToyStateAtTick(tick)
	state.Total = total
	store.Publish(engine, state)
}

// StartHub makes a hub of the game on the store and runs it, and returns it with the function that
// stops it and waits until it has stopped.
func StartHub(
	t testing.TB, game *Game, store *stable.StateStore, adjust func(*delivery.HubConfig[string]),
) (*delivery.Hub[string], func()) {
	t.Helper()
	config := delivery.HubConfig[string]{
		Tags: game, ClaimObserver: game, Subscriptions: game, Routes: game, EventEncoder: game,
		Views: game, LatestCopySource: store, StateEvery: 2 * time.Millisecond,
	}
	if adjust != nil {
		adjust(&config)
	}
	hub, err := delivery.NewHub(config)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		hub.Run(ctx)
	}()
	return hub, func() {
		cancel()
		<-done
	}
}

// RunHub makes a hub of the game on the store, runs it until the test ends, and returns it.
func RunHub(
	t testing.TB, game *Game, store *stable.StateStore, adjust func(*delivery.HubConfig[string]),
) *delivery.Hub[string] {
	t.Helper()
	hub, stop := StartHub(t, game, store, adjust)
	t.Cleanup(stop)
	return hub
}

// Event is an event of the toy game: the keys of the channels of its engine that it belongs to, and
// the changes of what claims subscribe to that it makes when the game takes it in.
type Event struct {
	Text      string
	To        []delivery.ChannelKey
	Subscribe []Subscribing
}

// Subscribing says what a claim subscribes to from now on.
type Subscribing struct {
	Claim    delivery.ClaimKey
	Channels []delivery.Channel
}

// Game is every port of the delivery for the toy game. A claim subscribes to what was set for it,
// and nothing else.
type Game struct {
	mu            sync.Mutex
	subscriptions map[delivery.ClaimKey][]delivery.Channel
	released      [][]delivery.ClaimKey
	encodes       atomic.Int64
}

// NewGame makes a game in which no claim subscribes to anything.
func NewGame() *Game { return &Game{subscriptions: map[delivery.ClaimKey][]delivery.Channel{}} }

// SetSubscriptions sets what the claim subscribes to.
func (game *Game) SetSubscriptions(claim delivery.ClaimKey, channels ...delivery.Channel) {
	game.mu.Lock()
	defer game.mu.Unlock()
	game.subscriptions[claim] = channels
}

// ClaimsReleased keeps the claims that a connection let go of.
func (game *Game) ClaimsReleased(claims []delivery.ClaimKey) {
	game.mu.Lock()
	defer game.mu.Unlock()
	game.released = append(game.released, claims)
}

// Released is the claims that connections let go of, in the order they were told.
func (game *Game) ReleasedClaims() [][]delivery.ClaimKey {
	game.mu.Lock()
	defer game.mu.Unlock()
	return slices.Clone(game.released)
}

// EncodeCalls is how many events were encoded.
func (game *Game) EncodeCalls() int64 { return game.encodes.Load() }

// ApplyEvent sets what the event says, and returns the claims it changed.
func (game *Game) ApplyEvent(_ sim.StateID, event sim.Event) []delivery.ClaimKey {
	toy, ok := event.(Event)
	if !ok {
		return nil
	}
	var changed []delivery.ClaimKey
	for _, subscribing := range toy.Subscribe {
		game.SetSubscriptions(subscribing.Claim, subscribing.Channels...)
		changed = append(changed, subscribing.Claim)
	}
	return changed
}

// ApplyEngineRetirement takes the engine out of what every claim subscribes to, and returns the
// claims that subscribed to it.
func (game *Game) ApplyEngineRetirement(engine sim.StateID) []delivery.ClaimKey {
	game.mu.Lock()
	defer game.mu.Unlock()
	var changed []delivery.ClaimKey
	for claim, channels := range game.subscriptions {
		kept := channels[:0:0]
		for _, channel := range channels {
			if channel.Engine != engine {
				kept = append(kept, channel)
			}
		}
		if len(kept) != len(channels) {
			game.subscriptions[claim] = kept
			changed = append(changed, claim)
		}
	}
	slices.SortFunc(changed, func(a, b delivery.ClaimKey) int { return int(a.ID) - int(b.ID) })
	return changed
}

// ChannelsOf is the union of what the claims subscribe to, in the order they are given.
func (game *Game) ChannelsOf(claims []delivery.ClaimKey) []delivery.Channel {
	game.mu.Lock()
	defer game.mu.Unlock()
	var all []delivery.Channel
	seen := map[delivery.Channel]bool{}
	for _, claim := range claims {
		for _, channel := range game.subscriptions[claim] {
			if !seen[channel] {
				seen[channel] = true
				all = append(all, channel)
			}
		}
	}
	return all
}

// Resolve is the channels that the event names.
func (game *Game) Resolve(_ sim.StateID, event sim.Event) []delivery.ChannelKey {
	toy, ok := event.(Event)
	if !ok {
		return nil
	}
	return toy.To
}

// EncodeEvent is the text of the event.
func (game *Game) EncodeEvent(_ sim.StateID, _ uint32, event sim.Event) []byte {
	game.encodes.Add(1)
	toy, _ := event.(Event)
	return []byte(toy.Text)
}

// ViewerOf is the claims, as text.
func (game *Game) ViewerOf(claims []delivery.ClaimKey) string { return fmt.Sprint(claims) }

// BuildState is the number that the published toy state holds, as text.
func (game *Game) BuildState(_ sim.StateID, published sim.State, _ string) ([]byte, error) {
	toy, ok := published.(*testkit.ToyState)
	if !ok {
		return nil, fmt.Errorf("deliverytest: the copy is a %T, not a toy state", published)
	}
	return fmt.Appendf(nil, "%d", toy.Total), nil
}

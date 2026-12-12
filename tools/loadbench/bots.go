package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lxzan/gws"
	"google.golang.org/protobuf/proto"

	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
)

// The map of the benchmark, in units: 400 cells of 16.
const mapUnits = 6400

// point is a place of the map.
type point struct{ x, y int32 }

// behaviour says where the players of a scenario stand and walk.
type behaviour int

const (
	// spread players have a place each, anywhere on the map, and walk about it
	spread behaviour = iota
	// hotspot players all have a place within 250 units of the spawn, in one crowd
	hotspot
	// idle players enter the world and stand where they come in
	idle
	// churn players are spread, and some of them leave and are replaced by others all the time
	churn
)

var spawn = point{x: 3224, y: 3144}

// groupOf is the group of the player with the index: the players are in groups of the size of the
// scenario, one after the other, from the group 1; 0 is no group.
func (crowd *crowd) groupOf(index int) uint64 {
	if crowd.groupSize < 2 {
		return 0
	}
	return uint64(index/crowd.groupSize) + 1
}

func homeOf(r *rand.Rand, b behaviour) point {
	switch b {
	case hotspot:
		return point{spawn.x + r.Int32N(500) - 250, spawn.y + r.Int32N(500) - 250}
	default:
		return point{300 + r.Int32N(mapUnits-600), 300 + r.Int32N(mapUnits-600)}
	}
}

// crowd is the players of a run: connections to the server that follow the protocol the way a
// client does (they log in, enter, ask for the state of each engine they subscribe to) and walk,
// and count what the server tells them.
type crowd struct {
	url       string
	behaviour behaviour
	groupSize int
	bots      []*bot

	// what is counted, from the moment that measuring is on
	measuring atomic.Bool
	bytes     atomic.Int64
	frames    atomic.Int64
	closes    atomic.Int64
	refusals  atomic.Int64
	joined    atomic.Int64

	mu        sync.Mutex
	intervals []time.Duration

	// botsMu holds bots, which churn changes while the others read it
	botsMu sync.Mutex
	// names counts the players that were made, to give each a name of its own
	names atomic.Int64
	// churned is how many players were replaced
	churned atomic.Int64
}

// bot is one player.
type bot struct {
	crowd  *crowd
	index  int
	home   point
	rand   *rand.Rand
	socket *gws.Conn
	seq    atomic.Uint32
	// joined is set when the bot has sent JoinWorld, once it knows its character
	joined atomic.Bool
	// ready is set when the zonelayer of the player is subscribed to: the character can be moved
	ready   atomic.Bool
	stopped atomic.Bool
	// the last tick of the zonelayer that came, to measure the time between two
	lastTick time.Time
	watched  bool
}

// join opens the connections of the players, a few at a time, and returns when they have all said
// Welcome or after a time.
func (c *crowd) join(count int, watched int, seed uint64) error {
	r := rand.New(rand.NewPCG(seed, 99))
	c.bots = make([]*bot, count)
	c.names.Store(int64(count))
	limit := make(chan struct{}, 40)
	var wg sync.WaitGroup
	var failed atomic.Int64
	for i := range count {
		b := &bot{
			crowd: c, index: i, home: homeOf(r, c.behaviour),
			rand: rand.New(rand.NewPCG(seed+uint64(i), 7)), watched: i < watched,
		}
		c.bots[i] = b
		limit <- struct{}{}
		wg.Go(func() {
			defer func() { <-limit }()
			if err := b.connect(); err != nil {
				failed.Add(1)
			}
		})
	}
	wg.Wait()
	if failed.Load() > 0 {
		return fmt.Errorf("%d of %d players could not connect", failed.Load(), count)
	}
	return nil
}

func (bot *bot) connect() error {
	socket, _, err := gws.NewClient(bot, &gws.ClientOption{
		Addr: bot.crowd.url, ReadMaxPayloadSize: 64 << 20,
	})
	if err != nil {
		return err
	}
	bot.socket = socket
	go socket.ReadLoop()
	return bot.send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_Hello{
		Hello: &transportv1.Hello{
			ProtocolVersion: 1, Client: "loadbench",
			Credentials: &transportv1.Hello_Guest{Guest: &transportv1.Guest{Token: guestToken()}},
		},
	}})
}

func (bot *bot) send(frame *transportv1.ClientFrame) error {
	data, err := proto.Marshal(frame)
	if err != nil {
		return err
	}
	return bot.socket.WriteMessage(gws.OpcodeBinary, data)
}

func (bot *bot) command(message *gamev1.ClientMessage) {
	body, err := proto.Marshal(message)
	if err != nil {
		return
	}
	_ = bot.send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_Game{
		Game: &transportv1.GameCommand{Seq: bot.seq.Add(1), Message: body},
	}})
}

// joinWorld brings the character of the bot into the world, once.
func (bot *bot) joinWorld() {
	if bot.joined.CompareAndSwap(false, true) {
		bot.command(&gamev1.ClientMessage{Body: &gamev1.ClientMessage_JoinWorld{
			JoinWorld: &gamev1.JoinWorld{},
		}})
	}
}

// isCharacterCreated reports whether the batch tells the player its new character.
func isCharacterCreated(batch *transportv1.EventBatch) bool {
	for _, event := range batch.GetEvents() {
		var message gamev1.ServerMessage
		if proto.Unmarshal(event.GetMessage(), &message) == nil &&
			message.GetPlayerCharacterCreated() != nil {
			return true
		}
	}
	return false
}

// walkTo sends the character in a straight line to a place.
func (bot *bot) walkTo(to point) {
	bot.command(&gamev1.ClientMessage{Body: &gamev1.ClientMessage_MoveTo{MoveTo: &gamev1.MoveTo{
		Points: []*gamev1.Vec{{X: to.x, Y: to.y}},
	}}})
}

// keepAlive says something every few seconds, as a client does: a connection that is silent for two
// periods of the heartbeat is closed, and a player that stands still sends nothing else.
func (bot *bot) keepAlive() {
	for !bot.stopped.Load() {
		time.Sleep(5 * time.Second)
		if bot.stopped.Load() {
			return
		}
		_ = bot.send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_Ping{
			Ping: &transportv1.Ping{ClientTimeMs: uint64(time.Now().UnixMilli())},
		}})
	}
}

// wander sends the character to its home, and then to a place near it every few seconds.
func (bot *bot) wander() {
	bot.walkTo(bot.home)
	for !bot.stopped.Load() {
		time.Sleep(2*time.Second + time.Duration(bot.rand.IntN(2000))*time.Millisecond)
		if bot.stopped.Load() || bot.crowd.behaviour == idle {
			continue
		}
		bot.walkTo(point{
			x: clampUnits(bot.home.x + bot.rand.Int32N(800) - 400),
			y: clampUnits(bot.home.y + bot.rand.Int32N(800) - 400),
		})
	}
}

func clampUnits(v int32) int32 { return max(100, min(mapUnits-100, v)) }

// churn replaces a player that is not watched, `perSecond` times a second, until the crowd stops:
// it closes the connection of one, which the server answers by taking its character out of the
// world, and opens another in its place, which enters the world and walks.
func (c *crowd) churn(perSecond, watched int, seed uint64) {
	r := rand.New(rand.NewPCG(seed, 5))
	ticker := time.NewTicker(time.Second / time.Duration(perSecond))
	defer ticker.Stop()
	for range ticker.C {
		c.botsMu.Lock()
		if len(c.bots) <= watched || c.bots[0] == nil || c.bots[0].stopped.Load() {
			c.botsMu.Unlock()
			return
		}
		i := watched + r.IntN(len(c.bots)-watched)
		old := c.bots[i]
		index := int(c.names.Add(1))
		next := &bot{
			crowd: c, index: index, home: homeOf(r, c.behaviour),
			rand: rand.New(rand.NewPCG(seed+uint64(index), 7)),
		}
		c.bots[i] = next
		c.botsMu.Unlock()
		old.stopped.Store(true)
		if old.socket != nil {
			_ = old.socket.NetConn().Close()
		}
		c.churned.Add(1)
		go func() { _ = next.connect() }()
	}
}

// stop closes the connections.
func (crowd *crowd) stop() {
	crowd.botsMu.Lock()
	defer crowd.botsMu.Unlock()
	for _, b := range crowd.bots {
		if b == nil {
			continue
		}
		b.stopped.Store(true)
		if b.socket != nil {
			_ = b.socket.NetConn().Close()
		}
	}
}

func (bot *bot) OnOpen(*gws.Conn) {}

func (bot *bot) OnClose(_ *gws.Conn, _ error) {
	if !bot.stopped.Load() && bot.crowd.measuring.Load() {
		bot.crowd.closes.Add(1)
	}
}

func (bot *bot) OnPing(socket *gws.Conn, payload []byte) { _ = socket.WritePong(payload) }

func (bot *bot) OnPong(*gws.Conn, []byte) {}

func (bot *bot) OnMessage(_ *gws.Conn, message *gws.Message) {
	defer message.Close()
	received := time.Now()
	if bot.crowd.measuring.Load() {
		bot.crowd.bytes.Add(int64(message.Data.Len()))
		bot.crowd.frames.Add(1)
	}
	var frame transportv1.ServerFrame
	if err := proto.Unmarshal(message.Bytes(), &frame); err != nil {
		return
	}
	switch body := frame.Body.(type) {
	case *transportv1.ServerFrame_Welcome:
		bot.crowd.joined.Add(1)
		go bot.keepAlive()
		if body.Welcome.HasCharacter {
			bot.joinWorld()
			return
		}
		bot.command(&gamev1.ClientMessage{Body: &gamev1.ClientMessage_CreateCharacter{
			CreateCharacter: &gamev1.CreateCharacter{
				Name: fmt.Sprintf("bot%d", bot.index), GroupId: bot.crowd.groupOf(bot.index),
				StartZone: 1,
			},
		}})
	case *transportv1.ServerFrame_Subscribed:
		engine := body.Subscribed.EngineId
		_ = bot.send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_StateRequest{
			StateRequest: &transportv1.StateRequest{
				EngineId: engine, Generation: body.Subscribed.Generation,
			},
		}})
		if engine>>56 == zoneLayerType && bot.ready.CompareAndSwap(false, true) {
			go bot.wander()
		}
	case *transportv1.ServerFrame_Refusal:
		if bot.crowd.measuring.Load() {
			bot.crowd.refusals.Add(1)
		}
	case *transportv1.ServerFrame_Batch:
		if !bot.joined.Load() && isCharacterCreated(body.Batch) {
			bot.joinWorld()
		}
		if bot.watched && body.Batch.EngineId>>56 == zoneLayerType && bot.crowd.measuring.Load() {
			if !bot.lastTick.IsZero() {
				bot.crowd.mu.Lock()
				bot.crowd.intervals = append(bot.crowd.intervals, received.Sub(bot.lastTick))
				bot.crowd.mu.Unlock()
			}
			bot.lastTick = received
		}
	}
}

// intervalStats are the times between two ticks of the zonelayer, as the watched players saw
// them: a server that holds its tick gives 50 ms each time, and one that is late gives longer.
type intervalStats struct {
	P50, P80, P90, P95, P99, P999, Longest time.Duration
}

func (crowd *crowd) intervalStats() intervalStats {
	crowd.mu.Lock()
	defer crowd.mu.Unlock()
	if len(crowd.intervals) == 0 {
		return intervalStats{}
	}
	sorted := append([]time.Duration(nil), crowd.intervals...)
	slices.Sort(sorted)
	at := func(q float64) time.Duration { return sorted[int(float64(len(sorted)-1)*q)] }
	return intervalStats{
		P50: at(0.5), P80: at(0.8), P90: at(0.9), P95: at(0.95), P99: at(0.99), P999: at(0.999),
		Longest: sorted[len(sorted)-1],
	}
}

func cpuList(cpus []int) string {
	parts := make([]string, len(cpus))
	for i, c := range cpus {
		parts[i] = fmt.Sprint(c)
	}
	return strings.Join(parts, ",")
}

// guestToken is a new token of a guest: 32 random bytes in base64url, as a client makes it. A bot
// needs one that no other has, not one that cannot be guessed.
func guestToken() string {
	random := make([]byte, 0, 32)
	for len(random) < cap(random) {
		random = binary.LittleEndian.AppendUint64(random, rand.Uint64())
	}
	return base64.RawURLEncoding.EncodeToString(random)
}

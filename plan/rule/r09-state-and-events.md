# R9. State is data, the events are a region of its own, and containers keep their order

A state is data and nothing else: no function, channel or connection. Only the goroutine of the engine that owns it changes it, and only through the methods of the state, which keep the rules of the state and write the events. Each state has two regions: the **data** (the engine publishes a `Clone` of it at the end of the tick for the other engines to read) and the **events** (the list of what to tell the clients; never cloned or published). An action never makes a change itself. The state of each scope is in a package of its own (`state/world`, `state/zone`, `state/zonelayer`), and the events of each state are in a package of its own below it (`event`); each scope defines its own events, and the same name in two scopes is not a clash.

## Ordered containers

State uses `stablemap.Map`, `ring.Ring` and `table.Table`, never a plain `map`, because the iteration order of a Go map is random and breaks a replay. Every place that visits a container of the state sees the same order for the same sequence of inputs. Time is the tick count, with no system clock; randomness comes from the seeded RNG of the engine; configuration comes from a snapshot taken once at the start of the tick.

## Floating-point numbers

Positions, lengths and what a state holds are integers. A decision that an action works out with floating-point numbers (the search for a way) is deterministic, so that a replay on another machine takes the same way, only when it uses `+`, `-`, `*`, `/`, the square root, and `floor` and `ceil`, which are exact to the last bit, and nothing else: never `Hypot`, powers or trigonometry. A product that is added to something is written with an explicit conversion (`float64(a*b) + c`), since Go may fuse a product and a sum into one operation on some machines and the result would differ. Halves are rounded up (`floor(x + 0.5)`), the same in the client, which works out the same way; ties are broken by the index of the cell.

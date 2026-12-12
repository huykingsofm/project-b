# R2. Business stays in its own layer (hard)

A layer never carries the business of another layer: not in its names, comments, options, queries or tests. An inner layer offers a mechanism that knows nothing of who uses it (`config.List[T]` with the options `Sensitive` and `Each`, a table of channels), and the layer that owns the business declares it, fills it in and interprets it (`auth` declares `auth.token_keys` and checks the keys; `config` has never heard of keys, tokens or sessions).

A word of one layer's business in another layer is a leak, to be fixed in the change that finds it, by [R6](r06-refactor.md). [R1](r01-layer-dependency.md) says who may import whom; [R2](r02-business-in-own-layer.md) says what each layer may know.

## What only the client cares about stays on the client

The server, its config and the protocol carry only what the server reads, or what a formula that both sides run needs. A value that only the client uses (the color of a skill, how a hit effect looks, the size of a shake, how long something is drawn) lives in client code or in client files, in a table keyed by the id or the name of the thing it describes, and never in a server config variable, `config.Public` or a field of the proto. The test before any new field is: does the server read it? If not, it is the client's.

## The tag `base-v1`

The base is generic multiplayer game machinery, and the core is its first part: state, entities, actions, plan, effects, engines, zones, zonelayers; storage, network, accounts, the client and the tools join it in the later phases of the [plan](../en/phases.md). The base was tagged `base-v1` on 2026-12-03, at the commit where the platform last changed. Before the tag the mechanisms, names and config variables of the base carried none of this game's own business (cultivation, realms, spiritual roots, sects, techniques, tribulation, talismans, territory wars). Since the tag the business enters through the extension points the base offers (effects, actions, entities, content, config variables), not by editing `platform` or `shared`, which never carry it: the stats of a character (magic attack, enlightenment, luck) are such content, in `server/game`.

**Examples are allowed.** Sample game content may be added to the base as an example, such as an item, a monster, a stat, a skill or an action like picking up an item. An example:

- uses neutral names, and says in its comment or its file that it is an example;
- lives in a place of its own (a sample content package, a sample action or entry), so the mechanism around it does not depend on it;
- can be replaced or removed without changing the mechanism, because a game built on the base replaces the examples with its own.

Examples exist to show early where a design does not fit, and to stay as models for later work.

When the base is complete, a semantic review of every package finds what still carries business meaning outside the examples, and only then is the tag made.

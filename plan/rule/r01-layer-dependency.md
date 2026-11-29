# R1. Layers depend on each other only through interfaces the caller defines (hard)

- Layers never import each other. The packages every layer may import are `config`, `shared`, `sim` (where a layer runs or describes the simulation), and `proto` (the files of the protocol and their generated code: the contract that the gateway and the adapter of the game share).
- **One exception: the gateway** (`server/gateway`) imports `platform/runtime/delivery` (the hub, its connections and frames) and `server/service/*` (the login and the accounts) directly. It is the network face of both: they have no other caller, and an interface that repeats their types would add code and no choice. Everything else the gateway needs of the game goes through an interface that it defines.
- A layer uses another layer through an interface that the **caller** defines, in the caller's own package, in the caller's own general (provider-neutral) vocabulary, with only the methods that caller uses.
- An interface is defined only when a caller needs it. There are no spare interfaces and none kept "in case". A second caller with different needs defines its own interface; an interface is never widened.
- An adapter implements the interface of a caller on top of a provider: one adapter per interface, in `adapters/<caller><provider>`. Only `cmd/*` imports adapters and wires the pieces together.
- A plug-in family (sign-in methods, effects, transports, stores) is one interface at the caller plus one package per implementation.
- Only `store` and `adapters` import `pgx` or `database/sql`.
- The rule is enforced by machine (`depguard`) as soon as project-b has a linter; until then the author keeps it.

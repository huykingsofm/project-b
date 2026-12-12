# Plan for project-b

The plan covers everything an online game needs: the simulation engine, space, characters and combat, effects, storage, network, accounts, client, tools and content.

## Principles

- Every idea is designed for project-b itself, and the owner approves a design before any code is written.
- The owner decides every state method, action and mechanism (R5). The plan only lists proposals, marked `pending approval`.
- The plan is divided into phases and tasks, and every phase has a measurable acceptance. A later phase builds on an earlier one.
- The rules in `plan/rule/` (R0 to R16) apply to every phase.

## Files

| File | Content |
|---|---|
| [proposed-designs.md](proposed-designs.md) | The proposed designs; what `observe` and `effects` are |
| [phases.md](phases.md) | Phases 0 to 10: tasks and acceptance |
| [decisions.md](decisions.md) | The owner's decisions: decided and open |
| [protocol.md](protocol.md) | The protocol between the client and the server: layers, messages, choices |
| [client.md](client.md) | The web client: the layers, the data flow, the art, the tools; the demo first |
| [move-and-attack.md](move-and-attack.md) | The unit of the world, the move to a point, the normal attack and the facing; pending approval |
| [prediction.md](prediction.md) | The system that predicts what the player does (a move, a blow, a skill, a projectile); the structure and the move are built |
| [art-storage.md](art-storage.md) | Every picture in an object store behind a CDN, owned by the client through a catalog; the server tells only IDs, the client serves only the page; done |
| [items.md](items.md) | Items, the inventory, equipment, the skills an item teaches, usable items, the modifiers of the stats, the first projectile and the loot of a rabbit, all as samples; agreed |
| [mailbox.md](mailbox.md) | The mailbox of a character in the world: a sender, a title, a text and items to take; the one way an item comes from the world; agreed, after the items |
| [i18n.md](i18n.md) | Translation: every word a player reads is a key with parameters (`Text`), the numbers of a description are properties of the content, one tooltip for everything; vi and en now, ready for Japanese and Chinese; agreed |
| [accounts.md](accounts.md) | The temporary account (development only) and the guest account that is kept in sqlite3, its token in a cookie, the hidden engine that holds a character while its player is away, and its time that runs on; agreed |
| [looks.md](looks.md) | The look of a character, chosen once and kept by the server: the head from the look, the body from the realm, only the weapon drawn of what it wears; agreed |
| [skill-areas.md](skill-areas.md) | What a skill hits (a line, a circle at the point, a circle around the caster), worked out by the formulas of the skill and drawn while it is aimed; agreed |
| [skill-activities.md](skill-activities.md) | What a character does that lasts (an activity), numbered, with the tags that each kind declares; the entities and the effects of the skills with a detail of each skill; the footprint that says who sees an entity; one set of numbers of the skills told in `Welcome`, and their formulas in the client and the server; the dragon flight that charges, and samples drawn from the art already drawn; agreed |
| [forms.md](forms.md) | A character that changes its shape where it stands: a form is a whole template; the tables of triggers and of reactions to a hit; the pig (a piglet that turns into a student pig and runs from whoever hits it); agreed |
| [gait-and-stamina.md](gait-and-stamina.md) | Walk and run for every character, stamina for the player (Shift, a yellow bar), health, energy and stamina counted in hundredths of a point, the pig that runs from a person; built |
| [human-sprites.md](human-sprites.md) | The one drawn male character (Nam 1) in place of the layered body and the coded pose: the manifest of the designer in the catalog, a rig that plays an action by state, the sword as a layer, the meditation; built |
| [cultivation.md](cultivation.md) | The ladders of cultivation of each kind of character, the spiritual qi of a zone and how it is absorbed, experience and level, potential points and their reset, seclusion; pending approval |
| [realm-outfits.md](realm-outfits.md) | The art of a look by major realm: a mortal breaks through to the Qi Refining realm and every client draws its new outfit; agreed |
| [character-effects.md](character-effects.md) | The visual effect and the sound at the feet of a character that goes up a level, goes up a step of its cultivation or fails a breakthrough, seen and heard by everyone who sees it; made new in the way of pixelfx; agreed |
| [chat-bubbles.md](chat-bubbles.md) | The pixel bubble with a line over a character: said at random after a minute idle, said for an event, and the typed chat; the client picks the line and tells the server, which tells whoever sees it; agreed |
| [breakthrough.md](breakthrough.md) | The breakthrough of a player to the next step: the chance by the step, the enlightenment, the surplus qi and the pills; the failure; the cooldown; the mortal that cannot hold qi or energy; the page of the book; pending approval |
| [auto-config.md](auto-config.md) | The auto as a tab of the settings: a bitmask of whom it goes after, a bitmask of the groups of item it picks up, a switch to skip the skill books it has, a box for items first; the button only turns it on and off; pending approval |
| [world-map.md](world-map.md) | The world map: a graph of the zones (a point each, with its name) and of the tunnels between them (a line each), that glows, most at the zone of the character; its places in a file of their own; a button beside the bag and the key N; agreed |
| [health-bar-trail.md](health-bar-trail.md) | The bar over a head does not jump when health falls: the lost part turns gray, the number shows, then the gray drains, with the slash and plus sprites of the designer and only for a big enough change; a visual effect of the client; pending approval |
| [roadmap.md](roadmap.md) | What is to be done soonest, in order |

## Status of an item

- `done`: built and tested.
- `agreed`: in the plan, not yet designed in detail.
- `pending approval`: proposed, not yet approved.

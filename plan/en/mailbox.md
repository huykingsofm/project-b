# The mailbox

Status: `agreed` (the owner, 2026-12-05). It is built after the items ([items.md](items.md)); its details are designed then.

## Why

The inventory is in the `Character` of the zonelayer ([items](items.md#where-the-items-are)). Some items come from the world: an item bought from the system with a limit over the whole world, a reward of a draw, a letter, the items given back to a character when a season starts. The world decides them, and they have to reach a character who may be in any zonelayer, or not online. The mailbox is the one way for all of them.

## What it is

- The mailbox of a character is in the world. A mail has a sender, a title, a text, and items or none.
- A mail with items has a button to take them. Taking moves the items to the inventory; what does not fit stays in the mail.
- Each item has exactly one owner at every moment ([R12](../rule/r12-one-owner-per-datum.md)): the mail, the message that carries it, or the `Character`.

## How an item reaches the inventory

1. The world makes the mail in one action of its own (it takes the stock of a limited item, draws the reward, writes the letter, or gives back the items of a season), so nothing races.
2. The player takes the items: the command goes to the zonelayer of the character, which asks the world for them. The world removes them from the mail and sends them in the same action; a message on its way is in the journal and sent again until it is taken ([unsettled messages](../../docs/unsettled_messages.md)).
3. The zonelayer puts in the inventory what fits. What does not fit, or what finds the character gone, goes back to the mailbox as a new mail. Nothing is lost or made.

An item moves whole, and what it does is done where it is: the mail carries items, never their effects.

## A new season

A tool reads the items of the season before and writes them as mails in the world of the new one, by player; the player takes them as any other mail.

## Open

The size of a mailbox, how long a mail is kept, mail between players, and the panel of the client are designed when the work begins.

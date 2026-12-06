import type { ClientKey } from '../i18n/clientWords.js';
import type { Words } from '../i18n/words.js';
import { CloseCode } from '../net/transport.js';
import { RefusalReason } from '../proto/game/v1/game_pb.js';
import { ACTIVITY_KINDS } from '../skills/activities.js';

// TOO_FAST is the code of the gateway for a command refused because too many came at once.
const TOO_FAST = 1;

// REFUSAL_KEYS are the words of why the server did not take a command, by the code of the gateway
// or of game.v1.RefusalReason (R0: a new reason is a row).
const REFUSAL_KEYS: ReadonlyMap<number, ClientKey> = new Map<number, ClientKey>([
  [TOO_FAST, 'refusal.too_fast'],
  [RefusalReason.BAD_MESSAGE, 'refusal.bad_message'],
  [RefusalReason.BAD_NAME, 'refusal.bad_name'],
  [RefusalReason.BAD_TEXT, 'refusal.bad_text'],
  [RefusalReason.NOT_IN_WORLD, 'refusal.not_in_world'],
  [RefusalReason.BUSY, 'refusal.busy'],
  [RefusalReason.HAS_CHARACTER, 'refusal.has_character'],
  [RefusalReason.NO_CHARACTER, 'refusal.no_character'],
]);

// CLOSE_KEYS are the words of why a connection ended, by its close code (R0).
const CLOSE_KEYS: ReadonlyMap<number, ClientKey> = new Map<number, ClientKey>([
  [CloseCode.Normal, 'close.normal'],
  [CloseCode.InvalidFrame, 'close.invalid_frame'],
  [CloseCode.Version, 'close.version'],
  [CloseCode.Credentials, 'close.credentials'],
  [CloseCode.QueueFull, 'close.queue_full'],
  [CloseCode.TooManyCommands, 'close.too_many_commands'],
  [CloseCode.Stopping, 'close.stopping'],
  [CloseCode.Replaced, 'close.replaced'],
  [CloseCode.SyncTimeout, 'close.sync_timeout'],
  [CloseCode.Silent, 'close.silent'],
]);

// refusalText says in words why the server did not take a command.
export function refusalText(words: Words, code: number): string {
  return words.t(REFUSAL_KEYS.get(code) ?? 'refusal.unknown', { code });
}

// closeText says in words why a connection ended.
export function closeText(words: Words, code: number): string {
  return words.t(CLOSE_KEYS.get(code) ?? 'close.unknown', { code });
}

// activityRefusalText says in words that an activity of the player's character, of the kind,
// refused what they did.
export function activityRefusalText(words: Words, activityKind: number): string {
  const nameKey = ACTIVITY_KINDS.get(activityKind)?.nameKey;
  return nameKey === undefined
    ? words.t('refusal.unknown', { code: activityKind })
    : words.t('refusal.activity', { activity: words.t(nameKey) });
}

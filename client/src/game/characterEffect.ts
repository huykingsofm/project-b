import { CharacterEffectKind } from '../proto/game/v1/game_pb.js';
import { AUDIO_SOUNDS } from '../audio/audioCatalog.js';

// What a character shows at its feet for something that happened to it (plan/en/character-effects.md):
// the server tells the kind and the client maps it to a strip of frames of the art and a sound.

// ShownEffectKind is a kind that the client draws.
export type ShownEffectKind =
  | CharacterEffectKind.LEVEL_UP
  | CharacterEffectKind.BREAKTHROUGH_SUCCESS
  | CharacterEffectKind.BREAKTHROUGH_FAILURE;

// CharacterEffect is an effect that the scene has not shown yet.
export interface CharacterEffect {
  entityId: bigint;
  kind: ShownEffectKind;
  at: number;
}

// EffectLook is the picture of the art that an effect is drawn with and the sound it makes.
export interface EffectLook {
  art: string;
  framesPerSecond: number;
  soundId: string;
}

export const EFFECT_LOOKS: Record<ShownEffectKind, EffectLook> = {
  [CharacterEffectKind.LEVEL_UP]: {
    art: 'effect/character/level-up', framesPerSecond: 30, soundId: AUDIO_SOUNDS.levelUp,
  },
  [CharacterEffectKind.BREAKTHROUGH_SUCCESS]: {
    art: 'effect/character/breakthrough-success', framesPerSecond: 30, soundId: AUDIO_SOUNDS.breakthroughSuccess,
  },
  [CharacterEffectKind.BREAKTHROUGH_FAILURE]: {
    art: 'effect/character/breakthrough-failure', framesPerSecond: 30, soundId: AUDIO_SOUNDS.breakthroughFailure,
  },
};

export function isShownEffectKind(kind: number): kind is ShownEffectKind {
  return kind in EFFECT_LOOKS;
}

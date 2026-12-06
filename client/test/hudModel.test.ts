import { describe, expect, it } from 'vitest';
import { fromBasisPoints, hudKey, realmIndexOf, share, statValues } from '../src/ui/hudModel.js';
import type { CharacterDetail } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';

function detail(stats = aStats()): CharacterDetail {
  return {
    id: 1n, name: 'a', health: 5, energy: 2, stamina: 0, running: false, stats, progress: aProgress(), species: 0, formId: 0,
    skills: [], groupId: 0n, sharesSight: false, weaponItemId: 0, lookId: 1, majorRealm: 0,
  };
}

describe('the numbers of the HUD', () => {
  it('shows a number in basis points as a whole number, 10,000 being 100 and 0 being 0', () => {
    expect(fromBasisPoints(10_000)).toBe(100);
    expect(fromBasisPoints(0)).toBe(0);
    expect(fromBasisPoints(1_249)).toBe(12);
    expect(fromBasisPoints(1_250)).toBe(13);
  });

  it('gives each stat of the grid, the sight in cells and the rates, rounded', () => {
    const values = statValues(
      detail(aStats({
        physicalAttack: 700, magicAttack: 300, physicalDefense: 150, magicDefense: 1,
        criticalRateBasisPoints: 1_200, criticalDamageBasisPoints: 10_000, accuracy: 9_449,
        dodge: 0, walkSpeedPerSecond: 120, sightUnits: 1_000, enlightenment: 24, luck: 18,
      })),
      64, 0, 100,
    );
    expect(values).toEqual({
      'physical-attack': 7, 'magic-attack': 3, 'physical-defense': 2, 'magic-defense': 1,
      'critical-rate': 12, 'critical-damage': 100, accuracy: 94, dodge: 0,
      speed: 120, sight: 16, enlightenment: 24, luck: 18,
    });
    expect(statValues(detail(aStats({ sightUnits: 500 })), 0, 0, 100).sight).toBe(0);
  });

  it('adds what the ground adds to the speed, and keeps a character with no speed still', () => {
    const slow = detail(aStats({ walkSpeedPerSecond: 100 }));
    expect(statValues(slow, 64, 0, 100).speed).toBe(100);
    expect(statValues(slow, 64, 40, 100).speed).toBe(140);
    expect(statValues(slow, 64, -500, 100).speed).toBe(0);
    // an activity cuts the speed of the character before the ground adds to it
    expect(statValues(slow, 64, 0, 50).speed).toBe(50);
    expect(statValues(slow, 64, 40, 50).speed).toBe(90);
    expect(statValues(detail(aStats({ walkSpeedPerSecond: 0 })), 64, 40, 100).speed).toBe(0);
  });

  it('makes a key of a character whose ID is a bigint, and a different one when a number changes', () => {
    const first = hudKey(detail(), 64, 0, 100);
    expect(hudKey(detail(), 64, 0, 100)).toBe(first);
    expect(hudKey({ ...detail(), health: 4 }, 64, 0, 100)).not.toBe(first);
    expect(hudKey(detail(), 32, 0, 100)).not.toBe(first);
    expect(hudKey(detail(), 64, 40, 100)).not.toBe(first);
    expect(hudKey(detail(), 64, 0, 50)).not.toBe(first);
  });

  it('shows the last realm for a major realm beyond the last, and keeps a bar between 0 and 1', () => {
    expect(realmIndexOf(0)).toBe(0);
    expect(realmIndexOf(5)).toBe(5);
    expect(realmIndexOf(9)).toBe(5);
    expect(share(5, 10)).toBe(0.5);
    expect(share(50, 10)).toBe(1);
    expect(share(3, 0)).toBe(0);
  });
});

describe('the speed of the HUD', () => {
  it('has the run speed bonus while the server says that the character runs', () => {
    const stats = aStats({ walkSpeedPerSecond: 200, runSpeedBonusPerSecond: 40 });
    expect(statValues(detail(stats), 64, 0, 100).speed).toBe(200);
    expect(statValues({ ...detail(stats), running: true }, 64, 0, 100).speed).toBe(240);
  });
});

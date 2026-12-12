import { describe, expect, it } from 'vitest';
import { effectLines, effectText, groupsOf, slotsOf, statRowsOf } from '../src/ui/book/bookView.js';
import { inventoryLastRow } from '../src/ui/book/bookPages.js';
import type { CharacterDetail } from '../src/world/model.js';
import type { OwnItems } from '../src/world/ownItems.js';
import { EMPTY_CULTIVATION } from './cultivationFixture.js';

const names = {
  statName: (name: string) => `stat:${name}`,
  groupName: (name: string) => `group:${name}`,
};

describe('book view', () => {
  it('writes what a point adds, a stat in basis points as a percent', () => {
    expect(effectText(names, 'en', 'max_health', 10)).toBe('+10 stat:max_health');
    expect(effectText(names, 'en', 'critical_rate_basis_points', 10)).toBe('+0.1% stat:critical_rate_basis_points');
    expect(effectText(names, 'en', 'critical_damage_basis_points', 20)).toBe('+0.2% stat:critical_damage_basis_points');
  });

  it('puts two effects on a line', () => {
    const group = {
      name: 'strength',
      stats: [
        { stat: 'max_health', perPoint: 10 }, { stat: 'physical_attack', perPoint: 2 },
        { stat: 'physical_defense', perPoint: 2 },
      ],
    };
    expect(effectLines(names, 'en', group)).toEqual([
      '+10 stat:max_health · +2 stat:physical_attack', '+2 stat:physical_defense',
    ]);
  });

  it('gives each group its seal, its title and its color, and a color to a group it does not know', () => {
    const cultivation = {
      ...EMPTY_CULTIVATION, groups: [{ name: 'strength', stats: [] }, { name: 'other', stats: [] }],
    };
    const groups = groupsOf(cultivation, names, 'en', (group) => `seal:${group}`);
    expect(groups.map((group) => [group.name, group.title, group.seal])).toEqual([
      ['strength', 'group:strength', 'seal:strength'], ['other', 'group:other', 'seal:other'],
    ]);
    expect(groups[0]?.color).not.toBe(groups[1]?.color);
  });

  it('shows the stacks of the inventory in the order of its slots and nothing for an empty slot', () => {
    const own = {
      inventory: [{ itemId: 4, count: 3 }, { itemId: 0, count: 0 }],
    } as unknown as OwnItems;
    expect(slotsOf(own, (itemId) => `item/${itemId}`)).toEqual([{ image: 'item/4', count: 3 }, undefined]);
  });

  it('lists the stats of the two pages, the critical ones as percents and with the icons of the HUD', () => {
    const detail = {
      stats: {
        maxHealth: 10000, maxEnergy: 2000, maxStamina: 8000, physicalAttack: 500, magicAttack: 600, physicalDefense: 200,
        magicDefense: 100, criticalRateBasisPoints: 500, criticalDamageBasisPoints: 15000, accuracy: 0, dodge: 0,
        walkSpeedPerSecond: 240, runSpeedBonusPerSecond: 40, sightUnits: 640, enlightenment: 1, luck: 0,
      },
      running: false,
    } as unknown as CharacterDetail;
    const { left, right } = statRowsOf(names, (picture) => `url/${picture}`, detail, 32, 0, 100);
    expect(left.map((row) => row.name)).toEqual([
      'stat:max_health', 'stat:max_energy', 'stat:max_stamina', 'stat:physical_attack', 'stat:magic_attack',
      'stat:physical_defense', 'stat:magic_defense',
    ]);
    expect(left[0]).toEqual({ name: 'stat:max_health', value: '100', icon: undefined });
    expect(right.find((row) => row.name === 'stat:critical_rate_basis_points')).toEqual({
      name: 'stat:critical_rate_basis_points', value: '5%', icon: 'url/ui/icon/stat/critical-chance',
    });
    expect(right.find((row) => row.name === 'stat:sight_units')?.value).toBe('20');
    expect(right.find((row) => row.name === 'stat:walk_speed_per_second')?.value).toBe('240');
  });

  it('scrolls an inventory of more than five rows of five slots by the rows that do not fit', () => {
    expect(inventoryLastRow(0)).toBe(0);
    expect(inventoryLastRow(25)).toBe(0);
    expect(inventoryLastRow(26)).toBe(1);
    expect(inventoryLastRow(40)).toBe(3);
  });
});

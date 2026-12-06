import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { SKILL_FORMULAS } from '../src/skills/formulaTable.js';

// The formulas of the skills that the server runs, worked out again: Go ran each on random inputs
// and on the inputs at their edges, and wrote what it found to a file (`go test
// ./server/game/worldfile -run SkillFormulaVectors -update` makes it again). The client works the
// same formulas out to draw and to predict, so each case must give the same.

interface Vector {
  formula: string;
  inputs: Record<string, number>;
  gives: number;
}

const root = path.resolve(import.meta.dirname, '../..');
const vectors: Vector[] = JSON.parse(
  readFileSync(path.join(root, 'server/game/worldfile/testdata/skill_formula_vectors.json'), 'utf8'),
);

describe('the formulas of the skills of the server', () => {
  it('are each a formula of the client', () => {
    const names = new Set(vectors.map((vector) => vector.formula));

    expect([...names].sort()).toEqual([...SKILL_FORMULAS.keys()].sort());
  });

  it('give what the client works out, case by case', () => {
    expect(vectors.length).toBeGreaterThan(100);
    const failures: string[] = [];
    for (const vector of vectors) {
      const gives = SKILL_FORMULAS.get(vector.formula)?.(vector.inputs);
      if (gives !== vector.gives) {
        failures.push(`${vector.formula} ${JSON.stringify(vector.inputs)}: ${gives}, want ${vector.gives}`);
      }
    }
    expect(failures.slice(0, 5)).toEqual([]);
  });
});

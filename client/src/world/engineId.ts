// An engine ID is a 64-bit number whose top 8 bits are the type of the state of the engine (the
// game says what each type is), and the rest its number among those of that type.
export const StateType = { World: 1, Zone: 2, ZoneLayer: 3 } as const;

export function engineType(engine: bigint): number {
  return Number(engine >> 56n);
}

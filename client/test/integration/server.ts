import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';

// The real server, the program of server/cmd/game, started for a test: built once, run on a world
// file with a short tick so that a walk takes little time, with every line it logs kept.

export interface RunningServer {
  url: string;
  // lines is every line the server logged, in order
  lines: string[];
  stop(): Promise<void>;
}

export const ROOT = path.resolve(import.meta.dirname, '../../..');

// The tick that the world files of the repository are made for, in milliseconds.
const FILE_TICK_MS = 50;

// shortenedWorld is the world file with every tick shortened to tickMs, and what is told in time and
// in speed changed with it, so that a character goes as many units in a tick and a cooldown is as
// many ticks as in the file, in less time: a walk takes little time in a test.
function shortenedWorld(worldFile: string, tickMs: number): string {
  const world = JSON.parse(readFileSync(path.join(ROOT, worldFile), 'utf8')) as {
    cwd: string;
    config: Record<string, number>;
    tickMs: number;
    zones: Array<{ tickMs: number; regenEveryMs: number }>;
  };
  const ratio = tickMs / FILE_TICK_MS;
  // the files that it points to stay where they are: the copy is somewhere else
  world.cwd = path.join(ROOT, path.dirname(worldFile), world.cwd);
  world.tickMs = tickMs;
  for (const name of [
    'player.stats.walk_speed_per_second', 'player.stats.run_speed_bonus_per_second',
    'terrain.road.speed_delta_per_second',
  ]) {
    world.config[name] = Math.round((world.config[name] ?? 0) / ratio);
  }
  const regenPeriod = 'zonelayer.regen.period_milliseconds';
  world.config[regenPeriod] = Math.round((world.config[regenPeriod] ?? 0) * ratio);
  const cooldown = 'skills.normal_attack.cooldown_milliseconds';
  world.config[cooldown] = Math.round((world.config[cooldown] ?? 0) * ratio);
  for (const zone of world.zones) {
    zone.tickMs = tickMs;
    zone.regenEveryMs = Math.round(zone.regenEveryMs * ratio);
  }
  return JSON.stringify(world);
}

export async function startServer(worldFile: string, tick: string): Promise<RunningServer> {
  const directory = mkdtempSync(path.join(tmpdir(), 'game-field-test-'));
  const binary = path.join(directory, 'game');
  execFileSync('go', ['build', '-o', binary, './server/cmd/game'], { cwd: ROOT });
  const patched = path.join(directory, 'world.json');
  writeFileSync(patched, shortenedWorld(worldFile, Number.parseInt(tick, 10)));
  const server: ChildProcess = spawn(
    binary,
    ['-dir', path.join(directory, 'data'), '-world', patched, '-addr', '127.0.0.1:0', '-tick', tick, '-environment', 'development'],
    { stdio: ['ignore', 'pipe', 'pipe'] },
  );
  const lines: string[] = [];
  let pending = '';
  const keep = (text: string): void => {
    pending += text;
    const parts = pending.split('\n');
    pending = parts.pop() ?? '';
    lines.push(...parts);
  };
  server.stderr?.setEncoding('utf8');
  server.stderr?.on('data', keep);
  const url = await new Promise<string>((resolve, reject) => {
    server.on('exit', (code) => reject(new Error(`the server ended with ${code}`)));
    server.stdout?.setEncoding('utf8');
    server.stdout?.on('data', (text: string) => {
      keep(text);
      const found = /listening (\S+)/.exec(text);
      if (found?.[1] !== undefined) resolve(`ws://${found[1]}/ws`);
    });
  });
  return {
    url,
    lines,
    stop: async () => {
      if (server.exitCode === null) {
        server.kill('SIGTERM');
        await new Promise((resolve) => server.once('exit', resolve));
      }
      rmSync(directory, { recursive: true, force: true });
    },
  };
}

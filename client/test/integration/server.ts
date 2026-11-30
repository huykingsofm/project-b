import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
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

export async function startServer(worldFile: string, tick: string): Promise<RunningServer> {
  const directory = mkdtempSync(path.join(tmpdir(), 'game-field-test-'));
  const binary = path.join(directory, 'game');
  execFileSync('go', ['build', '-o', binary, './server/cmd/game'], { cwd: ROOT });
  const server: ChildProcess = spawn(
    binary,
    ['-dir', path.join(directory, 'data'), '-world', path.join(ROOT, worldFile), '-addr', '127.0.0.1:0', '-tick', tick],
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

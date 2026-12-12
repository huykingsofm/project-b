import { createCharacter, joinWorld, type CommandSender } from '../game/commands.js';
import { RefusalReason } from '../proto/game/v1/game_pb.js';
import type { WorldModel } from '../world/model.js';

// CharacterChoice is what a player gives for a new character: its name, its group (0n: none), its
// look and the number of the zone that it starts in, counted from 1.
export interface CharacterChoice {
  name: string;
  groupId: bigint;
  lookId: number;
  startZone: number;
}

// EnteringWorld is what Entering reads of the model of the world: the character that the world
// told, and the zonelayer where it stands.
export type EnteringWorld = Pick<WorldModel, 'ownCharacterId' | 'zoneLayerOfSelf'>;

// EnteringEvents are what Entering tells: the character stands in the world.
export interface EnteringEvents {
  entered(): void;
}

// What Entering waits for: the player to choose a character, the world to tell the new character,
// the character to stand in a zonelayer, or nothing more.
type Phase = 'asking' | 'creating' | 'joining' | 'entered';

// Entering brings the character of the player into the world, as the server allows it: JoinWorld
// for an account that has a character, and for one that has none, CreateCharacter with what the
// player chooses and JoinWorld once the world tells the character (WorldModel.ownCharacterId). The
// server refuses the one that does not fit: NO_CHARACTER asks the player again, HAS_CHARACTER
// joins. It is told each frame that was taken (check) and each refusal (refused).
export class Entering {
  private phase: Phase = 'asking';
  private createSeq = -1;
  private joinSeq = -1;

  constructor(
    private readonly commands: CommandSender,
    private readonly world: EnteringWorld,
    private readonly askCharacter: () => Promise<CharacterChoice>,
    private readonly events: EnteringEvents,
  ) {}

  // start begins with what Welcome said: whether the account has a character.
  start(hasCharacter: boolean): void {
    if (hasCharacter) this.join();
    else this.ask();
  }

  // check goes on when what it waits for has come: the new character, or the character in a
  // zonelayer.
  check(): void {
    if (this.phase === 'creating' && this.world.ownCharacterId !== 0n) this.join();
    else if (this.phase === 'joining' && this.world.zoneLayerOfSelf() !== undefined) {
      this.phase = 'entered';
      this.events.entered();
    }
  }

  // refused takes the refusal of a command, and says whether Entering took it as its own answer;
  // one that it did not is for the player to read. A CreateCharacter that is refused for another
  // reason (a name that is not allowed) asks the player again.
  refused(seq: number, code: number): boolean {
    if (this.phase === 'joining' && seq === this.joinSeq && code === RefusalReason.NO_CHARACTER) {
      this.ask();
      return true;
    }
    if (this.phase !== 'creating' || seq !== this.createSeq) return false;
    if (code === RefusalReason.HAS_CHARACTER) {
      this.join();
      return true;
    }
    this.ask();
    return false;
  }

  private ask(): void {
    this.phase = 'asking';
    void this.askCharacter().then((choice) => {
      this.createSeq = this.commands.send(createCharacter(choice.name, choice.groupId, choice.lookId, choice.startZone));
      this.phase = 'creating';
      this.check();
    });
  }

  private join(): void {
    this.joinSeq = this.commands.send(joinWorld());
    this.phase = 'joining';
    this.check();
  }
}

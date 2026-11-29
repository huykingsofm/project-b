import { RefusalReason } from '../proto/game/v1/game_pb.js';

// refusalText says in words why the server did not take a command: the code of the gateway (1 is
// too fast) or one of game.v1.RefusalReason.
export function refusalText(code: number): string {
  switch (code) {
    case 1:
      return 'Too many commands at once.';
    case RefusalReason.BAD_MESSAGE:
      return 'The server did not understand that.';
    case RefusalReason.BAD_NAME:
      return 'That name is not allowed.';
    case RefusalReason.BAD_MOVE:
      return 'That move is not allowed.';
    case RefusalReason.BAD_TEXT:
      return 'That text is not allowed.';
    case RefusalReason.NOT_IN_WORLD:
      return 'You are not in the world yet.';
    case RefusalReason.BUSY:
      return 'The server is busy: try again.';
    default:
      return `The server refused (${code}).`;
  }
}

// The model of the world as the client knows it: for each engine that it follows, what the server
// told it. It is changed only by applying a state or an event (see game/decoder.ts), and read by
// whoever draws or shows it. A position is in units of the ground, as the server says it.

export interface Motion {
  fromX: number;
  fromY: number;
  toX: number;
  toY: number;
  // startedAt is the time, in milliseconds of the clock of the client, when the server said it
  startedAt: number;
}

export interface CharacterDetail {
  id: bigint;
  name: string;
  health: number;
  maxHealth: number;
}

export interface ItemDetail {
  itemId: number;
  count: number;
}

export interface Entity {
  id: bigint;
  x: number;
  y: number;
  radius: number;
  character?: CharacterDetail;
  item?: ItemDetail;
  motion?: Motion;
  dead: boolean;
  // hit is the last damage or heal that it got, for an effect to show
  hit?: { at: number; change: number };
}

export interface Exit {
  entityId: bigint;
  minX: number;
  minY: number;
  maxX: number;
  maxY: number;
  toZoneId: bigint;
}

export class ZoneLayerModel {
  zoneId = 0n;
  // viewerCharacterId is 0 when the viewer holds no character in the zonelayer
  viewerCharacterId = 0n;
  viewerEntityId = 0n;
  entities = new Map<bigint, Entity>();
}

export class ZoneModel {
  widthTiles = 0;
  heightTiles = 0;
  // walls is one bit for each tile, row by row, the first tile in the lowest bit of the first byte
  walls: Uint8Array = new Uint8Array();
  exits: Exit[] = [];

  isWall(tileX: number, tileY: number): boolean {
    if (tileX < 0 || tileY < 0 || tileX >= this.widthTiles || tileY >= this.heightTiles) return true;
    const index = tileY * this.widthTiles + tileX;
    return ((this.walls[index >> 3] ?? 0) >> (index & 7)) & 1 ? true : false;
  }
}

export interface ChatLine {
  scope: 'zonelayer' | 'zone';
  fromName: string;
  text: string;
  // receivedAt is in milliseconds of the clock of the client
  receivedAt: number;
}

export class WorldModel {
  readonly zoneLayers = new Map<bigint, ZoneLayerModel>();
  readonly zones = new Map<bigint, ZoneModel>();
  readonly chat: ChatLine[] = [];

  // zoneLayerOfSelf is the zonelayer where the character of the player stands: the one whose state
  // names a viewer. The character of the player is known from the state and not from the event
  // PlayerJoined of the world: when what the player subscribes to in the world changes, the
  // client gets a new state and drops the frames that came before it, and that event with them.
  zoneLayerOfSelf(): ZoneLayerModel | undefined {
    for (const layer of this.zoneLayers.values()) {
      if (layer.viewerCharacterId !== 0n) return layer;
    }
    return undefined;
  }

  // selfEntity is the entity of the character of the player.
  selfEntity(): Entity | undefined {
    const layer = this.zoneLayerOfSelf();
    return layer?.entities.get(layer.viewerEntityId);
  }

  zoneOfSelf(): ZoneModel | undefined {
    const layer = this.zoneLayerOfSelf();
    return layer === undefined ? undefined : this.zones.get(layer.zoneId);
  }

  // nameOf is the name of a character that is in a zonelayer that the client follows.
  nameOf(characterId: bigint): string {
    for (const layer of this.zoneLayers.values()) {
      for (const entity of layer.entities.values()) {
        if (entity.character?.id === characterId) return entity.character.name;
      }
    }
    return '?';
  }
}

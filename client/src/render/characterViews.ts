import { Container, Graphics, Sprite, Text } from 'pixi.js';
import { steadyFacing } from '../game/facing.js';
import type { Point } from '../world/geometry.js';
import { isTownsfolk, SPECIES_PERSON, type Entity } from '../world/model.js';
import type { ClientKey } from '../i18n/clientWords.js';
import { ACTIVITY_KINDS, activityTagged } from '../skills/activities.js';
import { ActorRig } from './actorRig.js';
import { attackActionOf, type ActorState } from './actorClip.js';
import { formNumberOf, type LookArt } from './catalog.js';
import { monsterFrameOf, scaleOf } from './monsterFrame.js';
import { MonsterRig } from './monsterRig.js';
import { columnOf, rowOfFacing } from './monsterSheet.js';
import { facingOf } from './directions.js';
import type { Effects } from './effects.js';
import {
  bodyAlphaOf, DEATH_MOTES, DEATH_MOTES_RISE_PX_PER_SECOND, DEATH_MOTES_TINT, deathMotesFrames,
} from './deathMotes.js';
import { flashOf, HIT_FEEL, hitTintOf, hitWeightOf, pushOf, type HitWeight } from './hitFeel.js';
import { HealthBarView } from './healthBarView.js';
import { motionReduced } from './motion.js';
import type { PictureClips } from './pictureClips.js';
import type { Placer } from './placer.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

interface EntityView {
  root: Container;
  rig: ActorRig | MonsterRig;
  shadow: Graphics;
  name: Text;
  // status is what the character does that is told over its name (meditating), empty for none
  status: Text;
  bar: Graphics;
  lastHit: object | undefined;
  isSelf: boolean;
  // feel is the last blow that this character felt: when, how hard, and the way that it was pushed
  // (a unit step on the screen, or none when the blow came from no known place)
  feel: { at: number; weight: HitWeight; dirX: number; dirY: number } | undefined;
  barView: HealthBarView;
  // deathMotes are the copies of the strip of motes that rise from a person who died, while they play; deathMotesPlayed says that they were shown for this death
  deathMotes: Sprite[];
  deathMotesPlayed: boolean;
  // travel is how far the character has gone in all, in units, and last where it was drawn
  travel: number;
  last: Point;
  // lastAt is the time that it was last drawn at
  lastAt: number;
  // facing is the way the player's own character looks while it walks on what the player did: the way of
  // the stretch of the walk, held by `steadyFacing`
  facing: number;
  // worn is the kind of the weapon that the rig was last drawn holding
  worn: number;
  // deadSince is when the character was first seen dead, or nothing while it lives
  deadSince: number | undefined;
  // form is the form of its species that the rig of a monster was made for
  form: number;
}

// CORPSE_FALL_MS is how long a corpse that was just laid takes to fall over, in milliseconds.
const CORPSE_FALL_MS = 300;

// CharacterWords are what the names over the heads are written with: the name of a species and of
// the role of a townsfolk in the language of the player, and the family of the font of the
// language.
export interface CharacterWords {
  nameOf(kind: 'form', formNumber: number): string;
  thingName(kind: 'townsfolk', name: string): string;
  t(key: ClientKey): string;
  readonly language: { readonly fonts: { readonly text: string } };
}

// CharacterViews are the drawn characters: one for each character of the zonelayer, with its name and
// its health, a person as the action of its look that what it does says (actorClip.ts), a monster as
// the frame of the atlas of its form.
export class CharacterViews {
  private readonly views = new Map<bigint, EntityView>();
  private readonly corpses = new Map<bigint, Sprite>();
  // highlighted is the character whose outline is on, if any
  private highlighted: bigint | undefined;
  // felt are the blows that the player's own character gave or took since the scene last took them,
  // for the screen to shake
  readonly felt: HitWeight[] = [];

  constructor(
    // things is where the views are put, sorted with the props by how far down the screen they are
    private readonly things: Container,
    private readonly art: WorldArt,
    private readonly placer: Placer,
    private readonly effects: Effects,
    private readonly projection: Projection,
    private readonly clips: PictureClips,
    private readonly words?: CharacterWords,
  ) {}

  // show draws a character at the time, and makes its view when it has none.
  show(entity: Entity, isSelf: boolean, now: number): void {
    const detail = entity.character;
    if (detail === undefined) return;
    const view = this.views.get(entity.id) ?? this.make(entity, isSelf, now);
    view.isSelf = isSelf;
    const at = this.placer.screenOf(entity, isSelf, now);
    view.root.position.set(at.x, at.y);
    view.root.zIndex = at.y;
    const dx = at.x - view.last.x;
    const dy = (at.y - view.last.y) / this.projection.ratio;
    // the steps of the clip follow the pace that the prediction goes at, even from tick to tick, and
    // not the little changes of the pace that the character is drawn at while the Smoother takes a
    // difference away; where the prediction stands and the character still moves, what it moved
    const going = at.pace !== undefined && at.pace > 0 ? at.pace * Math.min(100, now - view.lastAt) : undefined;
    if (at.moving) view.travel += going ?? Math.hypot(dx, dy);
    view.lastAt = now;
    if (view.rig instanceof MonsterRig && detail.formId !== view.form) this.remake(entity, view);
    if (view.rig instanceof ActorRig && view.rig.look !== this.lookOf(entity)) this.dress(entity, view);
    view.last = { x: at.x, y: at.y };
    // the server tells the facing of the player's own character a round trip late, so while it walks
    // on what the player did, it looks the way that the stretch of its walk goes, and not the way
    // each frame moved it, which is a little different each time
    const predicted = isSelf && this.placer.predicted(now);
    if (predicted && at.moving) {
      if (at.heading !== undefined) view.facing = steadyFacing(view.facing, at.heading.x, at.heading.y);
    } else {
      view.facing = at.facing ?? entity.facing;
    }
    const facing = view.facing;
    const castAge = entity.swing === undefined ? undefined : now - entity.swing.at;
    const phase = Number(detail.id % 7n) / 7;
    if (view.rig instanceof MonsterRig) {
      const struckAge = entity.struckAt === undefined ? undefined : now - entity.struckAt - this.impactMs();
      const input = {
        travel: view.travel, moving: at.moving, running: detail.running, castAge, struckAge,
        seconds: now / 1000, phase,
      };
      view.rig.show(facing, facingOf(facing), monsterFrameOf(input, view.rig.atlas));
    } else {
      this.showPerson(entity, view, view.rig, at.moving, castAge, now);
    }
    view.name.text = this.nameOf(entity);
    const font = this.words === undefined ? undefined : [this.words.language.fonts.text, 'sans-serif'];
    if (font !== undefined && String(view.name.style.fontFamily) !== String(font)) view.name.style.fontFamily = font;
    // a person's body fades out with the motes that rise from it, and is clear when the server takes it off the ground
    const solid = view.rig instanceof ActorRig && view.deadSince !== undefined ? bodyAlphaOf(now - view.deadSince) : 1;
    view.rig.root.alpha = solid;
    view.shadow.alpha = solid;
    view.bar.alpha = solid;
    view.name.alpha = (entity.dead ? 0.5 : 1) * solid;
    const statusKey = entity.activities?.map((each) => ACTIVITY_KINDS.get(each.kind)?.statusKey).find((key) => key !== undefined);
    view.status.text = statusKey === undefined || this.words === undefined ? '' : this.words.t(statusKey);
    view.status.style.fontFamily = view.name.style.fontFamily;
    view.status.position.y = view.name.position.y - STATUS_ABOVE_NAME;
    view.status.alpha = view.name.alpha;
    const impact = this.impactMs(entity.hit?.skillId);
    if (view.bar.visible) {
      view.barView.show(
        { health: detail.health, maxHealth: detail.stats.maxHealth, hit: entity.hit, impactMs: impact, now },
        entity.dead,
      );
    }
    if (entity.hit !== undefined && entity.hit !== view.lastHit && now >= entity.hit.at + impact) {
      view.lastHit = entity.hit;
      if (this.effects.isFresh(entity.hit.at + impact, now)) {
        this.effects.damage(at.x, at.y, entity.hit.change, now);
        if (entity.hit.change < 0) this.strike(entity, view, at, now);
      }
    }
    this.showStruck(view, now);
    if (view.rig instanceof ActorRig) this.showDeathMotes(entity, view, now);
  }

  // showDeathMotes plays the motes over a person that went down, a while after it did, copy after copy until
  // its body is clear, and takes them away when it lives again.
  private showDeathMotes(entity: Entity, view: EntityView, now: number): void {
    if (!entity.dead || view.deadSince === undefined) {
      for (const copy of view.deathMotes.splice(0)) copy.destroy();
      view.deathMotesPlayed = false;
      return;
    }
    const clip = this.clips.clipOf(DEATH_MOTES);
    const frames = deathMotesFrames(now - view.deadSince, clip.textures.length);
    if (frames.every((shown) => shown === undefined)) {
      if (view.deathMotes.length > 0) {
        for (const copy of view.deathMotes.splice(0)) copy.destroy();
        view.deathMotesPlayed = true;
      }
      return;
    }
    if (view.deathMotesPlayed || motionReduced()) return;
    while (view.deathMotes.length < frames.length) {
      const copy = new Sprite();
      copy.eventMode = 'none';
      view.root.addChildAt(copy, view.root.getChildIndex(view.rig.root) + 1);
      view.deathMotes.push(copy);
    }
    frames.forEach((shown, number) => {
      const copy = view.deathMotes[number];
      const texture = shown === undefined ? undefined : clip.textures[shown.frame];
      const offset = shown === undefined ? undefined : clip.offsets[shown.frame];
      if (copy === undefined) return;
      copy.visible = texture !== undefined && offset !== undefined;
      if (shown === undefined || texture === undefined || offset === undefined) return;
      copy.tint = DEATH_MOTES_TINT;
      copy.blendMode = 'add';
      // every other copy is turned the other way round, about the foot
      copy.scale.x = number % 2 === 0 ? 1 : -1;
      copy.texture = texture;
      copy.position.set(
        number % 2 === 0 ? offset[0] : -offset[0],
        offset[1] - (shown.ageMs / 1000) * DEATH_MOTES_RISE_PX_PER_SECOND,
      );
    });
  }

  // strike shows a blow that took health from a character at the moment that it lands: the picture of
  // its weight in the colour of its skill, and what the body and the screen feel of it.
  private strike(entity: Entity, view: EntityView, at: Point, now: number): void {
    const hit = entity.hit;
    if (hit === undefined) return;
    const weight = hitWeightOf(hit.change, entity.character?.stats.maxHealth ?? 0);
    this.effects.hit(at.x, at.y, weight, hitTintOf(hit.skillId), now);
    // the attack that told the hit says who gave it; a skill tells none, and pushes no one
    const told = entity.struckAt !== undefined && Math.abs(entity.struckAt - hit.at) < STRIKE_MATCH_MS;
    const attacker = told && entity.struckBy !== undefined ? this.views.get(entity.struckBy) : undefined;
    let dirX = 0;
    let dirY = 0;
    if (attacker !== undefined) {
      const length = Math.hypot(at.x - attacker.root.x, at.y - attacker.root.y);
      if (length > 0) {
        dirX = (at.x - attacker.root.x) / length;
        dirY = (at.y - attacker.root.y) / length;
      }
    }
    view.feel = { at: now, weight, dirX, dirY };
    if (view.isSelf || attacker?.isSelf === true) this.felt.push(weight);
  }

  // showStruck whitens the body that felt a blow, and pushes it back and in again, until it is over.
  private showStruck(view: EntityView, now: number): void {
    const feel = view.feel;
    if (feel === undefined) return;
    const age = now - feel.at;
    const { flashMs, pushMs } = HIT_FEEL[feel.weight];
    if (age >= Math.max(flashMs, pushMs)) {
      view.rig.setStruck(0, 0, 0);
      view.feel = undefined;
      return;
    }
    const push = motionReduced() ? 0 : pushOf(feel.weight, age);
    view.rig.setStruck(flashOf(feel.weight, age), feel.dirX * push, feel.dirY * push);
  }

  // keepOnly drops the views of the characters that are not among the entities any more.
  keepOnly(entities: ReadonlyMap<bigint, Entity>): void {
    for (const [id, view] of this.views) {
      if (!entities.has(id)) {
        view.root.destroy({ children: true });
        this.views.delete(id);
      }
    }
    for (const [id, corpse] of this.corpses) {
      if (!entities.has(id)) {
        corpse.destroy();
        this.corpses.delete(id);
      }
    }
  }

  // showCorpse draws what a monster left where it died, and makes its view when it has none: the
  // monster of its species standing, lying on its side, a stand-in for the art of a corpse that
  // there is not yet. A corpse that was just laid falls over from standing in CORPSE_FALL_MS.
  showCorpse(entity: Entity, now: number): void {
    let corpse = this.corpses.get(entity.id);
    if (corpse === undefined) {
      const atlasId = this.art.catalog.atlasOfForm(entity.corpse?.species ?? SPECIES_PERSON, 0);
      const atlas = this.art.atlas(atlasId);
      // the corpse lies facing south
      corpse = new Sprite(this.art.cell(atlasId, rowOfFacing(atlas, 4, 'south'), columnOf(atlas, 'idle', 0)));
      corpse.anchor.set(0.5, (atlas.baseline ?? atlas.cell) / atlas.cell);
      corpse.scale.set(scaleOf(atlas));
      corpse.tint = 0x9a9a9a;
      corpse.alpha = 0.75;
      this.things.addChild(corpse);
      this.corpses.set(entity.id, corpse);
    }
    const at = this.placer.screenOf(entity, false, now);
    const fallen = entity.appeared === undefined
      ? 1 : Math.min(Math.max(now - entity.appeared.at, 0) / CORPSE_FALL_MS, 1);
    corpse.rotation = (Math.PI / 2) * fallen;
    corpse.position.set(at.x, at.y - corpse.scale.x * 6 * fallen);
    corpse.zIndex = at.y - 1;
  }

  // clear forgets every view, when what they were put in is made again.
  clear(): void {
    this.views.clear();
    this.corpses.clear();
  }

  // setHighlighted outlines the character with the id, and no other; nothing takes the outline off.
  setHighlighted(id: bigint | undefined): void {
    if (this.highlighted !== undefined && id !== this.highlighted) {
      this.views.get(this.highlighted)?.rig.setHighlighted(false);
    }
    this.highlighted = id;
    if (id !== undefined) this.views.get(id)?.rig.setHighlighted(true);
  }

  // footOf is where on the screen the view of an entity stands, or nothing when it has none.
  footOf(id: bigint): Point | undefined {
    const view = this.views.get(id);
    return view === undefined ? undefined : { x: view.root.x, y: view.root.y };
  }

  // topOf is where on the screen the top of what is written over the head of an entity is, or nothing
  // when it has no view: a bubble stands on it.
  topOf(id: bigint): Point | undefined {
    const view = this.views.get(id);
    if (view === undefined) return undefined;
    return { x: view.root.x, y: view.root.y + view.name.position.y - view.name.height - (view.status.text === '' ? BUBBLE_GAP : STATUS_ABOVE_NAME) };
  }

  // remake draws a monster that took another form with the sheet of the form, where it stands.
  private remake(entity: Entity, view: EntityView): void {
    const detail = entity.character;
    if (detail === undefined) return;
    const rig = new MonsterRig(this.art, this.art.catalog.atlasOfForm(detail.species, detail.formId));
    view.root.addChildAt(rig.root, view.root.getChildIndex(view.rig.root));
    view.rig.root.destroy({ children: true });
    view.rig = rig;
    placeLabels(rig, view.name, view.bar);
    view.form = detail.formId;
    if (this.highlighted === entity.id) rig.setHighlighted(true);
  }

  // dress draws a person in the outfit that its realm picks now, where it stands.
  private dress(entity: Entity, view: EntityView): void {
    const rig = this.actorRigOf(entity);
    view.root.addChildAt(rig.root, view.root.getChildIndex(view.rig.root));
    view.rig.root.destroy({ children: true });
    view.rig = rig;
    view.worn = -1;
    if (this.highlighted === entity.id) rig.setHighlighted(true);
  }

  // impactMs is how long after a skill is cast that its blow lands: what the hit shows is held back
  // by it, to meet the blow that is drawn. It is the blow of the action that casting the skill plays,
  // and of the normal attack for a blow that no skill is told for.
  private impactMs(skillId?: number): number {
    const look = this.art.catalog.lookArt(this.art.catalog.lookIds()[0] ?? 0);
    return look?.actions[attackActionOf(skillId)]?.impactMs ?? 0;
  }

  // nameOf is the name written over the head of a character: a person's own, the name of the role of
  // a townsfolk, and for a monster, which has no name of its own, the name of its form.
  private nameOf(entity: Entity): string {
    const detail = entity.character;
    if (detail === undefined) return '';
    if (this.words === undefined) return detail.name;
    if (isTownsfolk(entity)) return this.words.thingName('townsfolk', detail.name);
    return detail.name !== '' ? detail.name : this.words.nameOf('form', formNumberOf(detail.species, detail.formId));
  }

  // lookOf is the look that a person or a townsfolk is drawn with: the look that its player chose,
  // the look of the townsfolk, or the first look of the catalog for one that has none.
  private lookOf(entity: Entity): LookArt {
    const catalog = this.art.catalog;
    const realm = entity.character?.majorRealm ?? 0;
    const lookId = entity.character?.lookId ?? 0;
    const look = (isTownsfolk(entity) ? catalog.townsfolkLookArt(lookId) : catalog.lookArt(lookId, realm)) ??
      catalog.lookArt(catalog.lookIds()[0] ?? 0, realm);
    if (look === undefined) throw new Error('the catalog has no look');
    return look;
  }

  private actorRigOf(entity: Entity): ActorRig {
    const look = this.lookOf(entity);
    return new ActorRig(this.art, look, entity.character?.majorRealm ?? 0);
  }

  // showPerson puts a person in the clip that its state plays.
  private showPerson(
    entity: Entity, view: EntityView, rig: ActorRig, moving: boolean, castAge: number | undefined, now: number,
  ): void {
    const detail = entity.character;
    if (detail === undefined) return;
    const catalog = this.art.catalog;
    const look = this.lookOf(entity);
    rig.setRealm(detail.majorRealm);
    if (detail.weaponItemId !== view.worn) {
      view.worn = detail.weaponItemId;
      rig.wear(detail.weaponItemId !== 0 && catalog.itemArt(detail.weaponItemId).name === look.weaponItem);
    }
    if (!entity.dead) view.deadSince = undefined;
    else view.deadSince ??= now;
    const impact = this.impactMs();
    const struckAge = entity.struckAt === undefined ? undefined : now - entity.struckAt - impact;
    const state: ActorState = {
      dead: entity.dead,
      deadAge: view.deadSince === undefined ? 0 : now - view.deadSince,
      struckAge: struckAge !== undefined && struckAge >= 0 ? struckAge : undefined,
      swingAge: castAge,
      swingSkillId: entity.swing?.skillId,
      meditating: activityTagged(entity.activities, 'seclusion') !== undefined,
      moving,
      running: detail.running,
      travel: view.travel,
      now,
    };
    rig.show(view.facing, state);
  }

  private make(entity: Entity, isSelf: boolean, now: number): EntityView {
    const root = new Container();
    const shadow = new Graphics();
    const species = entity.character?.species ?? SPECIES_PERSON;
    const townsfolk = isTownsfolk(entity);
    const isMonster = species !== SPECIES_PERSON && !townsfolk;
    shadow.ellipse(0, 0, isMonster ? 12 : 18, isMonster ? 5 : 7).fill({ color: 0x000000, alpha: 0.28 });
    if (isSelf) shadow.ellipse(0, 0, 22, 9).stroke({ color: 0xfff1a8, alpha: 0.9, width: 2 });
    const rig = isMonster
      ? new MonsterRig(this.art, this.art.catalog.atlasOfForm(species, entity.character?.formId ?? 0))
      : this.actorRigOf(entity);
    const name = new Text({
      text: '',
      style: {
        fontSize: 12, fill: isSelf ? 0xfff1a8 : townsfolk ? TOWNSFOLK_NAME_COLOR : 0xffffff,
        stroke: { color: 0x000000, width: 3 },
      },
    });
    const status = new Text({
      text: '',
      style: { fontSize: 11, fill: 0x9fe3ff, stroke: { color: 0x000000, width: 3 } },
    });
    status.anchor.set(0.5, 1);
    name.anchor.set(0.5, 1);
    const look = isMonster ? undefined : this.lookOf(entity);
    name.position.set(0, look === undefined ? -MONSTER_NAME_HEIGHT : -(look.restHeight * look.scale + HEAD_TO_NAME));
    const bar = new Graphics();
    // a townsfolk is never hurt: it has no bar of health
    bar.visible = !townsfolk;
    bar.position.set(-20, look === undefined ? -MONSTER_BAR_HEIGHT : -(look.restHeight * look.scale + HEAD_TO_BAR));
    root.addChild(shadow, rig.root, name, status, bar);
    if (rig instanceof MonsterRig) placeLabels(rig, name, bar);
    this.things.addChild(root);
    const at = this.placer.screenOf(entity, isSelf, now);
    const view: EntityView = {
      root, rig, shadow, name, status, bar, lastHit: undefined, isSelf, feel: undefined,
      barView: new HealthBarView(root, bar, this.clips, entity.character?.health ?? 0), deathMotes: [],
      deathMotesPlayed: false, travel: 0, last: at, lastAt: now, facing: entity.facing,
      worn: -1, deadSince: undefined, form: entity.character?.formId ?? 0,
    };
    this.views.set(entity.id, view);
    return view;
  }
}

// MONSTER_NAME_HEIGHT and MONSTER_BAR_HEIGHT are how high over its feet the name and the bar of a
// monster are when its sheet does not say how high its head is (the rabbit's); a sheet that does
// has them just over the head.
const MONSTER_NAME_HEIGHT = 38;
const MONSTER_BAR_HEIGHT = 36;
const HEAD_TO_BAR = 7;
// STATUS_ABOVE_NAME is how far over the name the status of a character is written, in pixels.
const STATUS_ABOVE_NAME = 14;
const HEAD_TO_NAME = 9;
// TOWNSFOLK_NAME_COLOR is the colour of the name of a townsfolk, apart from the white of the others and
// the yellow of the player's own.
const TOWNSFOLK_NAME_COLOR = 0xffc98a;
// STRIKE_MATCH_MS is how close in time an attack and the health that it took must be to be one blow.
const STRIKE_MATCH_MS = 300;
// BUBBLE_GAP is how far over the name a bubble stands when the character has no status, in pixels.
const BUBBLE_GAP = 4;

// placeLabels puts the name and the bar of a monster over its head.
function placeLabels(rig: MonsterRig, name: Text, bar: Graphics): void {
  const head = rig.headHeight;
  name.position.y = -(head === undefined ? MONSTER_NAME_HEIGHT : head + HEAD_TO_NAME);
  bar.position.y = -(head === undefined ? MONSTER_BAR_HEIGHT : head + HEAD_TO_BAR);
}


import { Application } from 'pixi.js';
import { watchPointer } from '../input/pointer.js';
import { closeText } from '../net/transport.js';
import { openWebSocket } from '../net/webSocketTransport.js';
import { audioElementOutput, MusicPlayer } from '../audio/musicPlayer.js';
import { AUDIO_CATALOG_URL, AUDIO_SOUNDS, loadAudioCatalog } from '../audio/audioCatalog.js';
import { SoundCues } from '../audio/soundCues.js';
import { SoundMixer } from '../audio/soundMixer.js';
import { WebAudioOutput } from '../audio/webAudioOutput.js';
import { CATALOG_URL, loadCatalog, type Catalog } from '../render/catalog.js';
import { loadWorldArt, type WorldArt } from '../render/worldArt.js';
import { wheelFactor } from '../render/zoom.js';
import { makeMagicFrames } from '../render/magic.js';
import { Scene } from '../render/scene.js';
import { Ui } from '../ui/ui.js';
import { AutoButton } from '../ui/autoButton.js';
import { HUD_LABELS } from '../ui/hudLabels.js';
import { MenuButtons } from '../ui/menuButtons.js';
import { Overlays } from '../ui/overlays.js';
import { SettingsPanel } from '../ui/settingsPanel.js';
import { Minimap } from '../ui/minimap.js';
import { Hud } from '../ui/hud.js';
import { Collision } from '../world/collision.js';
import { EnemyMemory } from '../world/enemyMemory.js';
import { groupIdOf } from '../game/commands.js';
import { CAMERA_KEY, keyLabel, PANELS_KEY, SETTINGS_KEY } from '../game/keyBindings.js';
import { findPath } from '../game/pathfinding.js';
import { SettingsError } from '../game/settings.js';
import type { ClientMessage } from '../proto/game/v1/game_pb.js';
import type { Point } from '../world/geometry.js';
import { zoneNumberOf, type WorldModel } from '../world/model.js';
import { Auto, AUTO_MODES, type AutoMode, type ModeMemory } from './auto.js';
import { Intent } from './intent.js';
import { Mover } from './mover.js';
import { Preferences, type KeptPreferences, type PreferenceMemory } from './preferences.js';
import { refusalText } from './refusals.js';
import { say, startSession, type Session } from './session.js';
import { blockContextMenu, blockToolKeys } from '../input/browserTools.js';
import { Clock } from '../predict/clock.js';
import { MoveRule } from '../predict/moveRule.js';
import { OwnProjectiles } from '../predict/ownProjectiles.js';
import { Predictor } from '../predict/predictor.js';
import type { Rule } from '../predict/rule.js';
import { smoothingFor } from '../predict/smoother.js';
import { StandRule } from '../predict/standRule.js';
import { ZoneReady } from './zoneReady.js';
import './page.css';

// The composition root: the only place that knows every piece, and gives each what it needs.

const GIVEN_UP = 'The state of the world could not be followed. Reload the page to enter again.';

// ENTER_WAIT_MS is how long the server has to put the character in a zone and tell its map.
const ENTER_WAIT_MS = 20_000;

// PICTURES_WAIT_MS is how long each group of pictures has to load: the catalog and the pictures of
// the HUD before the login, and those that the world is drawn with after it.
const PICTURES_WAIT_MS = 30_000;
const PICTURES_LOADING = 'Loading the pictures…';
const PICTURES_NOT_LOADED = 'The pictures could not be loaded. Reload the page to try again.';
// UI_BRANCH is the branch of the catalog of the pictures of the HUD and the cursor.
const UI_BRANCH = 'ui/';

// inTime is what the work gives, or an error when it does not give it within the time.
async function inTime<T>(work: Promise<T>, waitMs: number): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error(`the pictures were not loaded in ${waitMs} ms`)), waitMs);
  });
  try {
    return await Promise.race([work, late]);
  } finally {
    clearTimeout(timer);
  }
}

// loadUiPictures reads the catalog, then the pictures of the HUD and the cursor, so that the HUD is
// whole as soon as it shows.
async function loadUiPictures(): Promise<Catalog> {
  const catalog = await loadCatalog(CATALOG_URL);
  await Promise.all(catalog.idsUnder(UI_BRANCH).map(async (id) => {
    const image = new Image();
    image.src = catalog.url(id);
    await image.decode();
  }));
  return catalog;
}

// tickOfSelf is how long a tick of the zone of the player's character is, once the server told it,
// or nothing when it did not within the time.
async function tickOfSelf(world: WorldModel, waitMs: number): Promise<number | undefined> {
  const until = performance.now() + waitMs;
  for (;;) {
    const tickMs = world.zoneOfSelf()?.tickMs ?? 0;
    if (tickMs > 0) return tickMs;
    if (performance.now() > until) return undefined;
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
}

async function main(): Promise<void> {
  // the menu of the right button never opens; a built client also keeps the keys of the tools of the
  // browser from a hand that slips, which `npm run dev` leaves for debugging
  blockContextMenu(window);
  if (import.meta.env.PROD) blockToolKeys(window);
  const ui = new Ui(document.body);
  const app = new Application();
  await app.init({ resizeTo: window, background: 0x1d2b20, antialias: true });
  document.body.prepend(app.canvas);
  ui.setStatus(PICTURES_LOADING);
  let catalog: Catalog;
  try {
    catalog = await inTime(loadUiPictures(), PICTURES_WAIT_MS);
  } catch (error) {
    console.error(error);
    ui.setStatus(PICTURES_NOT_LOADED);
    return;
  }
  ui.setStatus('');
  // the cursor of the page is the one of the game, also where the canvas sets its own
  const cursor = `url(${catalog.url('ui/cursor')}) 6 2, default`;
  document.documentElement.style.cursor = cursor;
  app.renderer.events.cursorStyles.default = cursor;
  const minimap = new Minimap(document.body.appendChild(document.createElement('div')), catalog,
    fogDarknessOf(window.location.search));
  const enemies = new EnemyMemory();
  const magic = makeMagicFrames();

  const login = await ui.askLogin();
  const name = login.name;
  ui.setStatus('Entering…');
  // the pictures of the world load while the character enters
  const worldArtLoading: Promise<WorldArt | Error> = inTime(loadWorldArt(catalog), PICTURES_WAIT_MS)
    .catch((error: unknown) => (error instanceof Error ? error : new Error(String(error))));
  // and the audio with them; a game whose audio is not loaded plays with none. The player has
  // pressed to enter, so the browser lets the page play.
  const logAudio = (message: string, error: unknown) => console.error(message, error);
  const musicPlayer = new MusicPlayer(audioElementOutput(), Math.random, logAudio);
  const soundOutput = new WebAudioOutput();
  const soundMixer = new SoundMixer(soundOutput, Math.random);
  let soundCues: SoundCues | undefined;
  inTime(loadAudioCatalog(AUDIO_CATALOG_URL), PICTURES_WAIT_MS).then(
    (audio) => {
      musicPlayer.useSongs((zoneNumber) => audio.songsOfZone(zoneNumber));
      soundCues = new SoundCues(audio);
      void soundOutput.load(audio.soundUrls(), logAudio);
    },
    (error: unknown) => console.error('the audio is not loaded, and the game plays with none', error),
  );
  const socket = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws`;
  let session: Session;
  try {
    session = await startSession(openWebSocket(socket), name, groupIdOf(login.group), () => performance.now(), {
      refused: (code) => ui.setStatus(refusalText(code)),
      closed: (code) => ui.setStatus(`${closeText(code)} Reload the page to enter again.`),
      failed: () => ui.setStatus(GIVEN_UP),
    });
  } catch (error) {
    ui.setStatus(
      error instanceof SettingsError
        ? error.message
        : 'The server did not take the name. Reload the page to try again.',
    );
    return;
  }
  ui.setStatus('');
  ui.showChatBox();

  // the tick is the one of the zone that the character enters, which the server tells with its map
  const tickMs = await tickOfSelf(session.world, ENTER_WAIT_MS);
  if (tickMs === undefined) {
    ui.setStatus(GIVEN_UP);
    return;
  }
  const worldArt = await worldArtLoading;
  if (worldArt instanceof Error) {
    console.error(worldArt);
    ui.setStatus(PICTURES_NOT_LOADED);
    return;
  }
  const { settings } = session;
  ui.limitChat(settings.maxTextBytes);
  const clock = new Clock(tickMs, () => session.connection.roundTripMs);
  const rules = new Map<string, Rule<never>>([
    [MoveRule.kind, MoveRule],
    [StandRule.kind, StandRule],
  ]);
  // the speed of the player's character, in units a second, is what the server tells of it, and may
  // change
  const speedPerSecondOfSelf = () => session.world.selfEntity()?.character?.stats.speedPerSecond ?? 0;
  const predictor = new Predictor(session.world, clock, rules, speedPerSecondOfSelf, tickMs, {
    smoothing: smoothingFor(settings.cellUnit),
  });
  const ownProjectiles = new OwnProjectiles(tickMs, () => predictor.ackWaitMs());
  const scene = new Scene(app, worldArt, magic, {
    tickMs,
    presentedSelf: () => predictor.presented(),
    fogDarkness: dimOf(window.location.search),
    fogMist: mistOf(window.location.search),
  });
  let auto: Auto | undefined;
  const sender = {
    send: (message: ClientMessage) => {
      auto?.noticeOrder(message);
      return session.connection.sendCommand(message);
    },
  };
  const pather = {
    path: (from: Point, to: Point, radius: number) => {
      const zone = session.world.zoneOfSelf();
      const speedPerSecond = speedPerSecondOfSelf();
      return zone === undefined || speedPerSecond <= 0
        ? [to]
        : findPath(zone, from, to, radius, speedPerSecond, { maxPoints: settings.maxMovePoints });
    },
  };
  const mover = new Mover(sender, pather, tickMs, predictor);
  const preferences = new Preferences(browserPreferenceMemory);
  const intent = new Intent(
    session.world,
    sender,
    {
      characterAt: (x, y) => scene.characterAt(session.world, x, y),
      itemAt: (x, y) => scene.itemAt(session.world, x, y),
      groundAt: (x, y) => scene.groundAt(x, y),
      drawnSelf: () => predictor.presented() ?? undefined,
    },
    mover,
    settings,
    preferences.keys,
    { markMove: (ground, at) => scene.markMove(ground, at) },
    { forecast: predictor, thrower: ownProjectiles },
  );
  const hud = new Hud(document.body.appendChild(document.createElement('div')), catalog, sender,
    (slotIndex) => intent.useItemOfSlot(slotIndex, performance.now()),
    (skillId) => intent.skillCooldownOf(skillId));
  const settingsPanel = new SettingsPanel(preferences);
  document.body.append(settingsPanel.root);
  const overlays = new Overlays([hud.itemPanels, settingsPanel]);
  // panelsWereOpen is whether the panels of the items and of the settings were open the last frame,
  // for the sound of one that opens or closes
  let panelsWereOpen = [false, false];
  const showPreferences = () => {
    scene.focus.panPixelsPerSecond = preferences.panPixelsPerSecond;
    hud.showKeys(preferences.keys.current);
  };
  preferences.onChange(showPreferences);
  const playAtVolume = () => {
    const { masterVolume, musicVolume, soundEffectsVolume, muted } = preferences.sound;
    musicPlayer.setVolume(masterVolume * musicVolume, muted);
    soundMixer.setVolume(masterVolume * soundEffectsVolume, muted);
  };
  playAtVolume();
  preferences.onChange(playAtVolume);
  showPreferences();
  new MenuButtons(document.body.appendChild(document.createElement('nav')), catalog, [
    {
      picture: 'ui/menu/inventory', name: HUD_LABELS.inventory, key: keyLabel(PANELS_KEY),
      press: () => overlays.toggle(hud.itemPanels),
    },
    {
      picture: 'ui/menu/settings', name: HUD_LABELS.settings, key: keyLabel(SETTINGS_KEY),
      press: () => overlays.toggle(settingsPanel),
    },
  ]);
  // the right button on the minimap sends the character there, the left one takes the camera there
  minimap.onPress((button, ground) => {
    if (button === 'right') intent.goToOnMap(ground, performance.now());
    else scene.jumpCameraTo(ground);
  });
  const autoModes = AUTO_MODES.map((mode) => ({ name: mode.name, label: HUD_LABELS.autoModes[mode.name] ?? '' }));
  const autoButton = new AutoButton(
    document.body.appendChild(document.createElement('div')), catalog, autoModes, HUD_LABELS.autoMenu,
  );
  const playerAuto = new Auto(sender, intent, browserModeMemory);
  auto = playerAuto;
  autoButton.onClick(() => playerAuto.toggle());
  autoButton.onChoose((index) => {
    const mode = AUTO_MODES[index];
    if (mode !== undefined) playerAuto.choose(mode);
  });
  const showAuto = (on: boolean, mode: AutoMode) =>
    autoButton.show(on, autoModes[AUTO_MODES.indexOf(mode)] ?? { name: mode.name, label: '' });
  playerAuto.onChange(showAuto);
  showAuto(false, playerAuto.mode);
  let mouse: Point | undefined;
  watchPointer(app.canvas, window, {
    hover: (x, y) => {
      mouse = x === undefined || y === undefined ? undefined : { x, y };
      scene.focus.pointerAt(mouse);
    },
    rightClick: (x, y) => intent.rightClick(x, y, performance.now()),
    leftClick: (x, y) => intent.leftClick(x, y, performance.now()),
    key: (key) => {
      if (key === CAMERA_KEY) scene.focus.space(performance.now());
      else if (key === PANELS_KEY) overlays.toggle(hud.itemPanels);
      // Esc closes the overlay that is open, and opens the settings when none is
      else if (key === SETTINGS_KEY && !overlays.closeOpen()) overlays.toggle(settingsPanel);
      else intent.key(key, performance.now());
    },
    shift: (held) => scene.setRunning(held),
  });
  ui.onChat((text) => say(session, text));
  ui.onZoom((factor) => scene.zoomBy(factor));
  app.canvas.addEventListener(
    'wheel',
    (event) => {
      event.preventDefault();
      scene.zoomBy(wheelFactor(event.deltaY));
    },
    { passive: false },
  );
  const zoneReady = new ZoneReady();
  app.ticker.add(() => {
    const now = performance.now();
    zoneReady.prepare(session.world);
    predictor.update(now);
    intent.update(now);
    // the player's own projectiles are drawn once the clock of the server is known
    const drawnTick = predictor.drawnTick(now);
    if (drawnTick !== undefined) ownProjectiles.update(session.world.zoneLayerOfSelf(), now, drawnTick);
    scene.draw(session.world, now, intent.aiming?.detail.rangeUnits, {
      own: drawnTick === undefined ? [] : ownProjectiles.drawnAt(drawnTick).map(
        ({ projectile, distance }) => ({ key: projectile.key, flight: projectile.flight, distance }),
      ),
      takenOver: ownProjectiles.takenOver(),
    });
    scene.highlight(session.world, mouse);
    const layerOfSelf = session.world.zoneLayerOfSelf();
    if (layerOfSelf !== undefined) musicPlayer.playZone(zoneNumberOf(layerOfSelf.zoneId), now);
    musicPlayer.update(now);
    soundMixer.hearFrom(session.world.selfEntity());
    for (const cue of soundCues?.cuesOf(layerOfSelf, now) ?? []) soundMixer.play(cue, now);
    const panelsOpen = [hud.itemPanels.isOpen, settingsPanel.isOpen];
    panelsOpen.forEach((open, index) => {
      if (open === panelsWereOpen[index]) return;
      soundMixer.play({ soundId: open ? AUDIO_SOUNDS.panelOpen : AUDIO_SOUNDS.panelClose, own: true }, now);
    });
    panelsWereOpen = panelsOpen;
    if (layerOfSelf !== undefined) layerOfSelf.swingsOfOwnFromServer = auto?.isOn ?? false;
    enemies.update(layerOfSelf);
    const selfZone = session.world.zoneOfSelf();
    const selfEntity = session.world.selfEntity();
    // the ground under the character as it is drawn, so that the speed changes the moment it steps on
    const selfAt = predictor.presented() ?? selfEntity;
    const groundSpeed = selfZone === undefined || selfAt === undefined
      ? 0 : new Collision(selfZone).speedDeltaAt(selfAt);
    hud.show(selfEntity?.character, selfZone?.cellUnit ?? 0, groundSpeed, layerOfSelf?.own,
      session.world.itemKinds, now);
    const drawnAt = predictor.presented() ?? undefined;
    minimap.draw(
      session.world, enemies, drawnAt, scene.groundViewport(),
      selfEntity === undefined ? [] : mover.routeAhead(drawnAt ?? selfEntity),
    );
    ui.showChat(session.world.chat);
  });
}

// fogDarknessOf is how dim the minimap is where the character does not see, from the `fog` of the
// address (0 to 1, 0 for none); 0.5 when it has none.
function fogDarknessOf(search: string): number {
  const value = Number(new URLSearchParams(search).get('fog') ?? 0.5);
  return Number.isFinite(value) ? Math.min(1, Math.max(0, value)) : 0.5;
}

// dimOf is how dim the ground that is not seen is, from the `dim` of the address (0 to 1); 0, not
// dimmed, when it has none: the mist alone shows where the character does not see.
function dimOf(search: string): number {
  const value = Number(new URLSearchParams(search).get('dim') ?? 0);
  return Number.isFinite(value) ? Math.min(1, Math.max(0, value)) : 0;
}

// mistOf is how thick the mist is over the ground that is not seen, from the `mist` of the address
// (0 to 1, 0 for none); 0.6 when it has none.
function mistOf(search: string): number {
  const value = Number(new URLSearchParams(search).get('mist') ?? 0.6);
  return Number.isFinite(value) ? Math.min(1, Math.max(0, value)) : 0.6;
}

void main();

// AUTO_MODE_KEY is where the browser keeps the name of the mode of the auto that the player picked.
const AUTO_MODE_KEY = 'auto-mode';

// browserModeMemory keeps the mode of the auto in the storage of the browser; a browser that keeps
// nothing (a private window, blocked storage) forgets it, and the first mode is used.
const browserModeMemory: ModeMemory = {
  load: () => {
    try {
      return window.localStorage.getItem(AUTO_MODE_KEY) ?? undefined;
    } catch {
      return undefined;
    }
  },
  save: (name) => {
    try {
      window.localStorage.setItem(AUTO_MODE_KEY, name);
    } catch {
      // the browser keeps nothing: the mode is forgotten when the page closes
    }
  },
};

// PREFERENCES_KEY is where the browser keeps the preferences of the player: the speed of the camera
// and the keys of the slots.
const PREFERENCES_KEY = 'preferences';

// browserPreferenceMemory keeps the preferences in the storage of the browser; a browser that keeps
// nothing (a private window, blocked storage) forgets them, and the ones of the start are used.
const browserPreferenceMemory: PreferenceMemory = {
  load: () => {
    try {
      const kept = window.localStorage.getItem(PREFERENCES_KEY);
      return kept === null ? undefined : JSON.parse(kept) as unknown;
    } catch {
      return undefined;
    }
  },
  save: (preferences: KeptPreferences) => {
    try {
      window.localStorage.setItem(PREFERENCES_KEY, JSON.stringify(preferences));
    } catch {
      // the browser keeps nothing: the preferences are forgotten when the page closes
    }
  },
};

import { cooldownLeft } from '../game/cooldown.js';
import { Application } from 'pixi.js';
import { watchPointer } from '../input/pointer.js';
import type { Credentials } from '../net/connection.js';
import {
  guestTokenCookie, guestTokenOf, isLoggedOut, loggedOutCookie, makeGuestToken,
} from '../net/guestToken.js';
import type { Transport } from '../net/transport.js';
import { delayedTransport } from '../net/delayedTransport.js';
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
import { Scene, type ShownAim } from '../render/scene.js';
import { OverlayPlacement, type OverlayOffset } from '../ui/overlayPlacement.js';
import { Ui } from '../ui/ui.js';
import { AutoButton } from '../ui/autoButton.js';
import { MenuButtons, type MenuButton } from '../ui/menuButtons.js';
import { WORLD_MAP_BACKGROUND, WorldMapPanel } from '../ui/worldMapPanel.js';
import { Overlays } from '../ui/overlays.js';
import { TalkPanel } from '../ui/talkPanel.js';
import { nearTownsfolk } from './talkOrder.js';
import { SettingsPanel } from '../ui/settingsPanel.js';
import { Minimap } from '../ui/minimap.js';
import { Hud } from '../ui/hud.js';
import { Collision } from '../world/collision.js';
import { EnemyMemory } from '../world/enemyMemory.js';
import { ExitTaker } from './exitTaker.js';
import { groupIdOf, sayLine, setRun, setSeclusion } from '../game/commands.js';
import { OwnSpeech, OwnSpeechReader } from '../game/ownSpeech.js';
import { bubbleTextOfSpeech } from '../i18n/bubbleLines.js';
import { lookChoicesOf } from '../ui/lookChoices.js';
import { startChoicesOf } from '../ui/startChoices.js';
import { CAMERA_KEY, keyLabel, MEDITATE_KEY, PANELS_KEY, SETTINGS_KEY, WORLD_MAP_KEY } from '../game/keyBindings.js';
import { findPath } from '../game/pathfinding.js';
import { SettingsError } from '../game/settings.js';
import type { ClientMessage } from '../proto/game/v1/game_pb.js';
import type { Point } from '../world/geometry.js';
import { zoneNumberOf, type SkillDetail, type WorldModel } from '../world/model.js';
import { activityTagged, moveSpeedPercentOf } from '../skills/activities.js';
import { casterOf, type SkillCaster } from '../skills/caster.js';
import { clientSkillOf, type Skill } from '../skills/index.js';
import { Auto, type ChoiceMemory } from './auto.js';
import type { CharacterChoice } from './entering.js';
import { Intent } from './intent.js';
import { debugOn, exposeForDebug } from './debugHandle.js';
import { Mover } from './mover.js';
import { Preferences, type KeptPreferences, type PreferenceMemory } from './preferences.js';
import { activityRefusalText, closeText, refusalText } from './refusals.js';
import { CLIENT_WORDS, type ClientKey } from '../i18n/clientWords.js';
import { contentWordsFrom, TEXT_CATALOG_URL } from '../i18n/contentWords.js';
import { FONTS_CATALOG_URL, loadFonts } from '../i18n/fonts.js';
import { browserLanguage } from '../i18n/languages.js';
import { Words } from '../i18n/words.js';
import { Tooltip } from '../ui/tooltip.js';
import { say, startSession, type Session } from './session.js';
import { blockContextMenu, blockToolKeys } from '../input/browserTools.js';
import { Clock, OTHERS_BUFFER_TICKS } from '../predict/clock.js';
import { MoveRule } from '../predict/moveRule.js';
import { OwnFlights } from '../predict/ownFlights.js';
import { Predictor } from '../predict/predictor.js';
import type { Rule } from '../predict/rule.js';
import { smoothingFor } from '../predict/smoother.js';
import { StandRule } from '../predict/standRule.js';
import { ZoneReady } from './zoneReady.js';
import './page.css';

// The composition root: the only place that knows every piece, and gives each what it needs.

// ENTER_WAIT_MS is how long the server has to put the character in a zone and tell its map.
const ENTER_WAIT_MS = 20_000;

// PICTURES_WAIT_MS is how long each group of pictures has to load: the catalog and the pictures of
// the HUD before the login, and those that the world is drawn with after it.
const PICTURES_WAIT_MS = 30_000;
// WORDS_WAIT_MS is how long the words of the content of a language have to load before the game
// goes on without them, each shown by its key until they come.
const WORDS_WAIT_MS = 10_000;
// REFUSAL_SHOWN_MS is how long the line of status tells that an activity refused what the player did.
const REFUSAL_SHOWN_MS = 2_500;
// PING_SHOWN_EVERY_MS is how often the round trip on the screen is written again.
const PING_SHOWN_EVERY_MS = 1_000;
// UI_BRANCH is the branch of the catalog of the pictures of the HUD and the cursor.
const UI_BRANCH = 'ui/';

// inTime is what the work gives, or an error when it does not give it within the time.
async function inTime<T>(work: Promise<T>, waitMs: number): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error(`the work was not done in ${waitMs} ms`)), waitMs);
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
  const preferences = new Preferences(browserPreferenceMemory, browserLanguage(navigator.language));
  const words = new Words(CLIENT_WORDS, contentWordsFrom(TEXT_CATALOG_URL), preferences.language);
  // the page is in the language of the player, so that a character is drawn as the language draws
  // it, and in the fonts of the language
  words.bind(() => {
    const root = document.documentElement;
    root.lang = words.language.code;
    root.style.setProperty('--font-text', `"${words.language.fonts.text}"`);
    root.style.setProperty('--font-title', `"${words.language.fonts.title}"`);
  });
  loadFonts(FONTS_CATALOG_URL).catch((error: unknown) => console.error('the fonts are not loaded', error));
  await inTime(words.use(preferences.language), WORDS_WAIT_MS)
    .catch((error: unknown) => console.error('the words of the content are not loaded', error));
  // a language that the player chooses changes every word at once
  preferences.onChange(() => {
    if (preferences.language !== words.language.code) void words.use(preferences.language);
  });
  const ui = new Ui(document.body, words);
  const tooltip = new Tooltip(words);
  const app = new Application();
  await app.init({ resizeTo: window, background: 0x1d2b20, antialias: true });
  document.body.prepend(app.canvas);
  ui.setStatus(() => words.t('ui.status.loading_pictures'));
  let catalog: Catalog;
  try {
    catalog = await inTime(loadUiPictures(), PICTURES_WAIT_MS);
  } catch (error) {
    console.error(error);
    ui.setStatus(() => words.t('ui.status.pictures_not_loaded'));
    return;
  }
  ui.setStatus();
  // the cursor of the page is the one of the game, also where the canvas sets its own
  const cursor = `url(${catalog.url('ui/cursor')}) 6 2, default`;
  document.documentElement.style.cursor = cursor;
  app.renderer.events.cursorStyles.default = cursor;
  const minimap = new Minimap(document.body.appendChild(document.createElement('div')), catalog, words,
    fogDarknessOf(window.location.search));
  const enemies = new EnemyMemory();
  const magic = makeMagicFrames();

  // a browser that keeps a token logs in as its guest at once, unless the player logged out; then,
  // and in a browser that keeps none, the player is asked first. A new guest makes a new token, in
  // place of the one that was kept; a temporary account (development only) touches no cookie.
  const secureCookies = location.protocol === 'https:';
  const keptToken = guestTokenOf(document.cookie);
  const lookChoices = lookChoicesOf(catalog);
  const startChoices = startChoicesOf(catalog);
  let firstChoice: { name: string; group: string; lookId: number; startZone: number } | undefined;
  let credentials: Credentials;
  if (keptToken !== undefined && !isLoggedOut(document.cookie)) {
    credentials = { guest: keptToken };
  } else {
    const choice = await ui.askLogin({
      withTemporary: import.meta.env.DEV, keptGuest: keptToken !== undefined, looks: lookChoices,
      starts: startChoices,
    });
    if (choice.kind === 'continue' && keptToken !== undefined) {
      document.cookie = loggedOutCookie(false, secureCookies);
      credentials = { guest: keptToken };
    } else if (choice.kind === 'temporary') {
      firstChoice = choice;
      credentials = { temporary: choice.name };
    } else {
      firstChoice = choice.kind === 'guest' ? choice : undefined;
      const token = makeGuestToken();
      document.cookie = guestTokenCookie(token, secureCookies);
      document.cookie = loggedOutCookie(false, secureCookies);
      credentials = { guest: token };
    }
  }
  // the first character that an account makes is the one that the player gave at the login; the
  // form asks again when there is none, or when the server did not take it
  const askCharacter = async (): Promise<CharacterChoice> => {
    let choice = firstChoice;
    firstChoice = undefined;
    if (choice === undefined) {
      ui.setStatus();
      const asked = await ui.askLogin({
        withTemporary: false, keptGuest: false, looks: lookChoices, starts: startChoices,
      });
      // a form with no kept guest is never answered with continue
      choice = asked.kind === 'continue' ? { name: '', group: '', lookId: 0, startZone: 0 } : asked;
      ui.setStatus(() => words.t('ui.status.entering'));
    }
    return {
      name: choice.name, groupId: groupIdOf(choice.group), lookId: choice.lookId, startZone: choice.startZone,
    };
  };
  ui.setStatus(() => words.t('ui.status.entering'));
  // the pictures of the world load while the character enters
  const worldArtLoading: Promise<WorldArt | Error> = inTime(loadWorldArt(catalog), PICTURES_WAIT_MS)
    .catch((error: unknown) => (error instanceof Error ? error : new Error(String(error))));
  // and the audio with them; a game whose audio is not loaded plays with none. A player who came back
  // with a cookie entered with no press, and hears the music from the first press.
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
    session = await startSession(openTransport(socket), credentials, askCharacter, () => performance.now(), {
      refused: (code) => ui.setStatus(() => refusalText(words, code)),
      closed: (code) => ui.setStatus(() => words.t('ui.status.closed', { reason: closeText(words, code) })),
      failed: () => ui.setStatus(() => words.t('ui.status.given_up')),
    });
  } catch (error) {
    ui.setStatus(() => (error instanceof SettingsError
      ? words.t('ui.status.bad_settings', { detail: error.message })
      : words.t('ui.status.login_refused')));
    return;
  }
  ui.setStatus();
  words.knowContent(session.world.content);
  ui.showChatBox();

  // the tick is the one of the zone that the character enters, which the server tells with its map
  const tickMs = await tickOfSelf(session.world, ENTER_WAIT_MS);
  if (tickMs === undefined) {
    ui.setStatus(() => words.t('ui.status.given_up'));
    return;
  }
  const worldArt = await worldArtLoading;
  if (worldArt instanceof Error) {
    console.error(worldArt);
    ui.setStatus(() => words.t('ui.status.pictures_not_loaded'));
    return;
  }
  const { settings } = session;
  ui.limitChat(settings.maxTextBytes);
  const clock = new Clock(tickMs, () => session.connection.roundTripMs);
  // the round trip to the server, in milliseconds, in the top right corner of the screen
  const ping = document.body.appendChild(document.createElement('div'));
  ping.className = 'ping';
  setInterval(() => {
    ping.textContent = `${Math.round(session.connection.roundTripMs)} ms`;
  }, PING_SHOWN_EVERY_MS);
  const rules = new Map<string, Rule<never>>([
    [MoveRule.kind, MoveRule],
    [StandRule.kind, StandRule],
  ]);
  // the speed of the player's character, in units a second, is what the server tells of it, and may
  // change, and an activity may slow it (a charge)
  const speedPerSecondOfSelf = (running?: boolean) => {
    const self = session.world.selfEntity();
    const stats = self?.character?.stats;
    const speed = (stats?.walkSpeedPerSecond ?? 0) +
      ((running ?? self?.character?.running) === true ? (stats?.runSpeedBonusPerSecond ?? 0) : 0);
    return (speed * moveSpeedPercentOf(self?.activities, settings.configNumbers)) / 100;
  };
  const predictor = new Predictor(session.world, clock, rules, speedPerSecondOfSelf, tickMs, {
    smoothing: smoothingFor(settings.cellUnit),
  });
  const ownFlights = new OwnFlights(tickMs, () => predictor.ackWaitMs());
  const scene = new Scene(app, worldArt, magic, {
    tickMs,
    presentedSelf: () => predictor.presented(),
    drawnTickAt: (now) => clock.drawnTickAt(now, OTHERS_BUFFER_TICKS),
    fogDarkness: dimOf(window.location.search),
    fogMist: mistOf(window.location.search),
    words,
    skillNumbers: settings.configNumbers,
  });
  // mouse is where the pointer is on the canvas, none when it is off it
  let mouse: Point | undefined;
  let playerAuto: Auto;
  const sender = {
    send: (message: ClientMessage) => {
      playerAuto.noticeOrder(message);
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
  // what the player did that was refused (by an activity of the character) or only partly done (the
  // inventory was full) is told on the line of status, for a while
  let inventoryFullSeen = 0;
  let refusalShown: ReturnType<typeof setTimeout> | undefined;
  const tellForAWhile = (text: () => string) => {
    ui.setStatus(text);
    clearTimeout(refusalShown);
    refusalShown = setTimeout(() => ui.setStatus(), REFUSAL_SHOWN_MS);
  };
  const refusals = {
    refused: (activityKind: number) => tellForAWhile(() => activityRefusalText(words, activityKind)),
  };
  const mover = new Mover(sender, pather, tickMs, predictor, refusals);
  // what a townsfolk says when the player talks to it
  const talkPanel = new TalkPanel(words);
  document.body.append(talkPanel.root);
  const intent = new Intent(
    session.world,
    sender,
    {
      characterAt: (x, y) => scene.characterAt(session.world, x, y),
      itemAt: (x, y) => scene.itemAt(session.world, x, y),
      groundAt: (x, y) => scene.groundAt(x, y),
      pointedGround: () => (mouse === undefined ? undefined : scene.groundAt(mouse.x, mouse.y)),
      drawnSelf: () => predictor.presented() ?? undefined,
    },
    mover,
    settings,
    preferences.keys,
    { markMove: (ground, at) => scene.markMove(ground, at) },
    { forecast: predictor, thrower: ownFlights },
    refusals,
    talkPanel,
  );
  if (debugOn(window.location.search)) {
    exposeForDebug({ world: session.world, predictor, mover, intent, clock, ownFlights, scene });
  }
  playerAuto = new Auto(sender, intent, browserChoiceMemory);
  const hud = new Hud(document.body.appendChild(document.createElement('div')), catalog, words, tooltip, sender,
    settings.cultivation,
    (slotIndex) => intent.useItemOfSlot(slotIndex, performance.now()),
    (skillId) => intent.skillCooldownOf(skillId),
    (skillId, now) => intent.skillInactive(skillId, now));
  // logging out closes the connection, which hides a guest's character, and loads the page again,
  // which asks the player first since the cookie says that they logged out
  const logOut = () => {
    document.cookie = loggedOutCookie(true, secureCookies);
    session.connection.close();
    location.reload();
  };
  const settingsPanel = new SettingsPanel(preferences, words, tooltip, logOut, playerAuto);
  document.body.append(settingsPanel.root);
  // the world map, for a world that has one
  const worldMapDocument = catalog.worldMap();
  const worldMapBackground = catalog.document.pictures[WORLD_MAP_BACKGROUND]?.url;
  const worldMapPanel = worldMapDocument === undefined
    ? undefined
    : new WorldMapPanel(worldMapDocument, worldMapBackground, words, tooltip);
  if (worldMapPanel !== undefined) document.body.append(worldMapPanel.root);
  const overlays = new Overlays([
    hud.itemBook, settingsPanel, talkPanel, ...(worldMapPanel === undefined ? [] : [worldMapPanel]),
  ]);
  // each overlay stands over the HUD in the middle, or where the player dragged it by its bar
  const keptOffsetOf = (name: string) => ({
    offset: preferences.overlayOffset(name),
    keep: (offset: OverlayOffset) => preferences.setOverlayOffset(name, offset),
  });
  new OverlayPlacement(hud.itemBook.root, hud.itemBook.bars, () => hud.top, keptOffsetOf('items'));
  new OverlayPlacement(settingsPanel.root, [settingsPanel.bar], () => hud.top, keptOffsetOf('settings'));
  if (worldMapPanel !== undefined) {
    new OverlayPlacement(worldMapPanel.root, [worldMapPanel.bar], () => hud.top, keptOffsetOf('world-map'));
  }
  // panelsWereOpen is whether the panels of the items, of the settings and of the world map were open
  // the last frame, for the sound of one that opens or closes
  let panelsWereOpen = [false, false, false];
  let bookWasDissolving = false;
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
  const toggleSeclusion = () => {
    const secluded = activityTagged(session.world.selfEntity()?.activities, 'seclusion') !== undefined;
    sender.send(setSeclusion(!secluded));
  };
  const worldMapButtons: MenuButton[] = worldMapPanel === undefined ? [] : [{
    picture: 'ui/menu/world-map', name: 'ui.world_map', key: keyLabel(WORLD_MAP_KEY),
    press: () => overlays.toggle(worldMapPanel),
  }];
  const menuButtons = new MenuButtons(document.body.appendChild(document.createElement('nav')), catalog, words, tooltip, [
    {
      picture: 'ui/menu/inventory', name: 'ui.inventory', key: keyLabel(PANELS_KEY),
      press: () => overlays.toggle(hud.itemBook),
    },
    ...worldMapButtons,
    {
      picture: 'ui/menu/meditate', name: 'ui.seclusion', key: keyLabel(MEDITATE_KEY),
      press: toggleSeclusion,
    },
    {
      picture: 'ui/menu/settings', name: 'ui.settings', key: keyLabel(SETTINGS_KEY),
      press: () => overlays.toggle(settingsPanel),
    },
  ]);
  // the right button on the minimap sends the character there, the left one takes the camera there
  minimap.onPress((button, ground) => {
    if (button === 'right') intent.goToOnMap(ground, performance.now());
    else scene.jumpCameraTo(ground);
  });
  const autoButton = new AutoButton(document.body.appendChild(document.createElement('div')), catalog, words, tooltip);
  autoButton.onClick(() => playerAuto.toggle());
  playerAuto.onChange((on) => autoButton.show(on));
  // describedEntity is the character of the scene that the tooltip describes, while the pointer
  // rests on it
  let describedEntity: bigint | undefined;
  watchPointer(app.canvas, window, {
    hover: (x, y) => {
      mouse = x === undefined || y === undefined ? undefined : { x, y };
      scene.focus.pointerAt(mouse);
      const entity = mouse === undefined ? undefined : scene.characterAt(session.world, mouse.x, mouse.y);
      if (mouse !== undefined && entity !== undefined) {
        const entityId = entity.id;
        if (describedEntity === entityId) {
          tooltip.move(mouse.x, mouse.y);
          return;
        }
        describedEntity = entityId;
        tooltip.show(() => {
          const described = session.world.zoneLayerOfSelf()?.entities.get(entityId);
          return described?.character === undefined || described.dead
            ? undefined : { of: 'character', detail: described.character };
        }, mouse.x, mouse.y);
      } else if (describedEntity !== undefined) {
        describedEntity = undefined;
        tooltip.hide();
      }
    },
    rightClick: (x, y) => intent.rightClick(x, y, performance.now()),
    leftClick: (x, y) => intent.leftClick(x, y, performance.now()),
    key: (key) => {
      if (key === CAMERA_KEY) scene.focus.space(performance.now());
      else if (key === PANELS_KEY) overlays.toggle(hud.itemBook);
      else if (key === MEDITATE_KEY) toggleSeclusion();
      else if (key === WORLD_MAP_KEY) {
        if (worldMapPanel !== undefined) overlays.toggle(worldMapPanel);
      }
      // Esc closes the overlay that is open, and opens the settings when none is
      else if (key === SETTINGS_KEY && !overlays.closeOpen()) overlays.toggle(settingsPanel);
      else intent.key(key, performance.now());
    },
    keyUp: (key) => intent.keyUp(key, performance.now()),
    shift: (held) => {
      const seq = sender.send(setRun(held));
      predictor.sentGait(held, seq, performance.now());
    },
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
  const ownSpeech = new OwnSpeech(Math.random);
  const ownSpeechReader = new OwnSpeechReader();
  const zoneReady = new ZoneReady();
  const exitTaker = new ExitTaker(sender);
  app.ticker.add(() => {
    const now = performance.now();
    zoneReady.prepare(session.world);
    predictor.update(now);
    intent.update(now);
    // the player's own things that fly are drawn once the clock of the server is known
    const drawnTick = predictor.drawnTick(now);
    if (drawnTick !== undefined) ownFlights.update(session.world.zoneLayerOfSelf(), now, drawnTick);
    const pointedGround = mouse === undefined ? undefined : scene.groundAt(mouse.x, mouse.y);
    const caster = casterOf(session.world, settings.configNumbers);
    scene.coveredBottom = hud.coveredBottom(app.screen.height);
    scene.draw(session.world, now, shownAim(intent.aiming, pointedActive(hud.pointedSkill, intent, now), pointedGround, caster, session.world, now), {
      own: drawnTick === undefined ? [] : ownFlights.drawnAt(drawnTick).map(
        ({ flying, distance }) => ({ key: flying.key, skillId: flying.skillId, flight: flying.flight, distance }),
      ),
      takenOver: ownFlights.takenOver(),
    });
    scene.highlight(session.world, mouse);
    const layerOfSelf = session.world.zoneLayerOfSelf();
    const speechInput = ownSpeechReader.read(layerOfSelf, now);
    if (speechInput !== undefined) {
      for (const line of ownSpeech.update(speechInput, now)) sender.send(sayLine(line.kind, line.variant));
    }
    const shownEffects = scene.showCharacterEffects(session.world, now);
    for (const cue of shownEffects.cues) soundMixer.play(cue, now);
    for (const kind of shownEffects.own) hud.itemBook.playEffect(kind, now);
    for (const cue of scene.showBubbles(session.world, now, {
      enabled: preferences.showBubbles, write: (speech) => bubbleTextOfSpeech(speech, words),
    })) soundMixer.play(cue, now);
    if (layerOfSelf !== undefined) musicPlayer.playZone(zoneNumberOf(layerOfSelf.zoneId), now);
    musicPlayer.update(now);
    soundMixer.hearFrom(session.world.selfEntity());
    for (const cue of soundCues?.cuesOf(layerOfSelf, now) ?? []) soundMixer.play(cue, now);
    const panelsOpen = [hud.itemBook.isOpen, settingsPanel.isOpen, worldMapPanel?.isOpen ?? false];
    panelsOpen.forEach((open, index) => {
      if (open === panelsWereOpen[index]) return;
      soundMixer.play({ soundId: open ? AUDIO_SOUNDS.panelOpen : AUDIO_SOUNDS.panelClose, own: true }, now);
    });
    panelsWereOpen = panelsOpen;
    // the shut book wears away like a used talisman
    if (hud.itemBook.isDissolving && !bookWasDissolving) {
      soundMixer.play({ soundId: AUDIO_SOUNDS.talismanUse, own: true }, now);
    }
    bookWasDissolving = hud.itemBook.isDissolving;
    if (layerOfSelf !== undefined) layerOfSelf.swingsOfOwnFromServer = playerAuto.isOn;
    enemies.update(layerOfSelf);
    const selfZone = session.world.zoneOfSelf();
    const selfEntity = session.world.selfEntity();
    exitTaker.update(selfEntity, selfZone?.exits ?? [], now);
    // the ground under the character as it is drawn, so that the speed changes the moment it steps on
    const selfAt = predictor.presented() ?? selfEntity;
    const groundSpeed = selfZone === undefined || selfAt === undefined
      ? 0 : new Collision(selfZone).speedDeltaAt(selfAt);
    const speedPercent = moveSpeedPercentOf(selfEntity?.activities, settings.configNumbers);
    const full = layerOfSelf?.inventoryFull;
    if (full !== undefined && full.count !== inventoryFullSeen) {
      inventoryFullSeen = full.count;
      tellForAWhile(() => words.t('ui.status.inventory_full'));
      menuButtons.warn('ui.inventory');
    }
    const respawnLeft = cooldownLeft(layerOfSelf?.own.respawnCooldown, now);
    ui.showRespawn(respawnLeft > 0 ? String(Math.ceil(respawnLeft / 1000)) : undefined);
    hud.show(selfEntity?.character, selfZone?.cellUnit ?? 0, groundSpeed, speedPercent, layerOfSelf?.own,
      session.world.itemKinds, now);
    const drawnAt = predictor.presented() ?? undefined;
    minimap.draw(
      session.world, enemies, drawnAt, scene.groundViewport(),
      selfEntity === undefined ? [] : mover.routeAhead(drawnAt ?? selfEntity),
    );
    worldMapPanel?.show(layerOfSelf === undefined ? undefined : zoneNumberOf(layerOfSelf.zoneId));
    talkPanel.keepOpen((townsfolkId) => nearTownsfolk(selfEntity, layerOfSelf?.entities.get(townsfolkId)));
    // a character that walks out from under a pointer that stays, or leaves the zonelayer, is not
    // described any more
    if (describedEntity !== undefined &&
      (mouse === undefined || scene.characterAt(session.world, mouse.x, mouse.y)?.id !== describedEntity)) {
      describedEntity = undefined;
      tooltip.hide();
    }
    ui.showChat(session.world.chat);
  });
}

// shownAim is the skill whose range the scene draws: the one that is aimed or held, with the area
// that it hits at the ground under the mouse, or else the one whose slot the mouse is on, each as its
// formulas give it now.
function shownAim(
  aimed: Skill | undefined, pointed: SkillDetail | undefined, pointedGround: Point | undefined,
  caster: SkillCaster, world: WorldModel, now: number,
): ShownAim | undefined {
  const activities = world.selfEntity()?.activities;
  if (aimed !== undefined) {
    const area = aimed.client.area;
    return {
      rangeUnits: aimed.client.rangeUnits(aimed.caster, activities, now),
      area: area === undefined || pointedGround === undefined
        ? undefined
        : (from) => area(aimed.caster, from, pointedGround, activities, now),
    };
  }
  const client = pointed === undefined ? undefined : clientSkillOf(pointed.skillId);
  return client === undefined ? undefined : { rangeUnits: client.rangeUnits(caster, activities, now) };
}

// pointedActive is the skill under the mouse when it can be used now: an inactive one shows no range.
function pointedActive(pointed: SkillDetail | undefined, intent: Intent, now: number): SkillDetail | undefined {
  return pointed === undefined || intent.skillInactive(pointed.skillId, now) ? undefined : pointed;
}

// openTransport opens the socket to the server. In a build for development (never in the one that
// is shipped) the `lag` of the address, a round trip in milliseconds, holds every message for half
// of it each way, to try the game with a slow connection.
function openTransport(url: string): Transport {
  const socket = openWebSocket(url);
  const lag = import.meta.env.DEV ? Number(new URLSearchParams(window.location.search).get('lag')) : 0;
  return Number.isFinite(lag) && lag > 0 ? delayedTransport(socket, lag / 2) : socket;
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


// AUTO_CHOICES_KEY is where the browser keeps what the player chose for the auto.
const AUTO_CHOICES_KEY = 'auto-choices';

// browserChoiceMemory keeps the choices of the auto in the storage of the browser; a browser that
// keeps nothing (a private window, blocked storage) forgets them, and the defaults are used.
const browserChoiceMemory: ChoiceMemory = {
  load: () => {
    try {
      const kept = window.localStorage.getItem(AUTO_CHOICES_KEY);
      return kept === null ? undefined : JSON.parse(kept);
    } catch {
      return undefined;
    }
  },
  save: (choices) => {
    try {
      window.localStorage.setItem(AUTO_CHOICES_KEY, JSON.stringify(choices));
    } catch {
      // the browser keeps nothing: the choices are forgotten when the page closes
    }
  },
};

// PREFERENCES_KEY is where the browser keeps the preferences of the player: the language, the speed
// of the camera, the keys of the slots and the sound.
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

void main();

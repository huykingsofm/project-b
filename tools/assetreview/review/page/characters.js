'use strict';

// The Characters tab shows each look that a player chooses from: every action, frame by frame, in
// each of the 16 headings, at any speed; and the look moving over the ground at the speed of the game
// (walk or run, or any speed), with the frame that the client draws for the distance gone, so that the
// distance of a cycle of steps (distancePerCycle) can be set by eye. The page only reads the catalog:
// the numbers that are set here are told to whoever edits the manifest of the look.

// the headings, in the order of the rows of an atlas: the first is east and they go clockwise on the
// screen, as the server numbers them
const HEADINGS = [
  'east', 'east-southeast', 'southeast', 'south-southeast', 'south', 'south-southwest', 'southwest',
  'west-southwest', 'west', 'west-northwest', 'northwest', 'north-northwest', 'north',
  'north-northeast', 'northeast', 'east-northeast',
];
// short names of the headings, for the labels under the small pictures
const SHORT = ['e', 'ese', 'se', 'sse', 's', 'ssw', 'sw', 'wsw', 'w', 'wnw', 'nw', 'nnw', 'n', 'nne', 'ne', 'ene'];
const STRIP_SCALE = 2;
const TRACK_WIDTH = 720;
const TRACK_HEIGHT = 240;
// a mark on the ground at each cell, and a stronger one at each block of cells
const GROUND_CELL = 16;
const GROUND_BLOCK = 64;

const atlasImages = new Map();

function atlasImage(url) {
  if (!atlasImages.has(url)) {
    const image = new Image();
    image.src = url;
    atlasImages.set(url, image);
  }
  return atlasImages.get(url);
}

function showCharacters(sections) {
  const looks = Object.entries(media.art.looks).sort((a, b) => Number(a[0]) - Number(b[0]));
  const grid = section(sections, 'Characters', looks.length);
  for (const [number, look] of looks) grid.append(characterCard(number, look));
}

// characterCard is the card of a look: the controls, the frames of an action, the 16 headings of
// the frame that shows, and the look moving over the ground.
function characterCard(number, look) {
  const actionNames = Object.keys(look.actions);
  const state = {
    action: actionNames.includes('stand') ? 'stand' : actionNames[0],
    heading: 4,
    equipped: false,
    rate: 1,
    playing: true,
    frame: 0,
    startedAt: undefined,
    // the movement
    gait: actionNames.includes('run') ? 'run' : actionNames[0],
    heading2: 0,
    speed: 0,
    cycle: 0,
    cycleTouched: false,
    zoom: 1,
    following: true,
    travel: 0,
    last: undefined,
    moving: true,
  };
  const card = element('article', { className: 'card wide' });
  card.dataset.search = `${look.name} character`;
  card.append(element('h3', { textContent: `${look.name}` }));

  const facts = element('p', { className: 'facts' });
  const controls = element('div', { className: 'controls' });
  const actionSelect = selectOf(actionNames);
  actionSelect.value = state.action;
  const headingSelect = selectOf(HEADINGS.map((name, index) => `${index} ${name}`));
  headingSelect.selectedIndex = state.heading;
  const equippedBox = element('input', { type: 'checkbox' });
  const rateInput = element('input', { type: 'range', min: '0.1', max: '3', step: '0.1', value: '1' });
  const rateText = element('span', { textContent: '1.0x' });
  const play = element('button', { type: 'button', textContent: 'Pause' });
  const previous = element('button', { type: 'button', textContent: '◀ frame' });
  const next = element('button', { type: 'button', textContent: 'frame ▶' });
  controls.append(
    labelled('action', actionSelect), labelled('heading', headingSelect),
    labelled('with the sword', equippedBox), labelled('speed', rateInput, rateText), play, previous,
    next,
  );

  const strip = canvasOf(8, 8);
  const stripBox = element('div', { className: 'preview open' });
  stripBox.append(strip);
  const wheel = canvasOf(8, 8);
  const wheelBox = element('div', { className: 'preview open' });
  wheelBox.append(wheel);

  const setAction = () => {
    state.action = actionSelect.value;
    state.frame = 0;
    state.startedAt = undefined;
    describe();
  };
  const describe = () => {
    const action = look.actions[state.action];
    const total = action.durationsMs.reduce((sum, ms) => sum + ms, 0);
    facts.textContent = [
      `cell ${look.cell}`, `anchor ${look.anchor.join(',')}`, `height ${look.restHeight}`,
      `scale ${look.scale}`, `${action.frames} frames`, `durations ${action.durationsMs.join(' ')} ms`,
      `total ${total} ms`, action.loop ? 'loops' : 'plays once',
      action.holdLastFrame ? 'holds the last frame' : '',
      action.impactMs ? `impact at ${action.impactMs} ms` : '',
      action.distancePerCycle ? `distancePerCycle ${action.distancePerCycle}` : '',
    ].filter(Boolean).join(' · ');
  };
  actionSelect.addEventListener('change', setAction);
  headingSelect.addEventListener('change', () => { state.heading = headingSelect.selectedIndex; });
  equippedBox.addEventListener('change', () => { state.equipped = equippedBox.checked; });
  rateInput.addEventListener('input', () => {
    state.rate = Number(rateInput.value);
    rateText.textContent = `${state.rate.toFixed(1)}x`;
  });
  play.addEventListener('click', () => {
    state.playing = !state.playing;
    play.textContent = state.playing ? 'Pause' : 'Play';
    state.startedAt = undefined;
  });
  const step = (by) => {
    const frames = look.actions[state.action].frames;
    state.playing = false;
    play.textContent = 'Play';
    state.frame = (state.frame + by + frames) % frames;
  };
  previous.addEventListener('click', () => step(-1));
  next.addEventListener('click', () => step(1));
  describe();

  animations.add({ canvas: strip, draw: (now) => drawStrip(strip, look, state, now) });
  animations.add({ canvas: wheel, draw: () => drawWheel(wheel, look, state) });

  card.append(facts, controls, stripBox, wheelBox, movementOf(look, state));
  return card;
}

// atlasOf is the picture of the atlas of an action, with the sword or without.
function atlasOf(look, name, equipped) {
  const action = look.actions[name];
  const key = equipped ? action.equippedPicture : action.picture;
  return atlasImage(media.art.pictures[key].url);
}

// frameOfTime is the frame that an action shows at a time since it began, and whether it is over.
function frameOfTime(action, elapsed) {
  const total = action.durationsMs.reduce((sum, ms) => sum + ms, 0);
  if (total <= 0) return { frame: 0, over: true };
  let left = action.loop ? elapsed % total : Math.min(elapsed, total);
  for (let frame = 0; frame < action.frames; frame++) {
    const duration = action.durationsMs[frame] ?? 0;
    if (left < duration) return { frame, over: false };
    left -= duration;
  }
  return { frame: action.frames - 1, over: !action.loop };
}

// frameOfTravel is what the client draws for a gait at the distance gone: one turn of the frames is
// the distance of a cycle, each frame for as long as its time says (actorClip.ts, frameAtTravel).
function frameOfTravel(action, cycle, travel) {
  if (cycle <= 0) return 0;
  const turn = ((travel / cycle) % 1 + 1) % 1;
  const total = action.durationsMs.reduce((sum, ms) => sum + ms, 0);
  return frameOfTime({ ...action, loop: true }, turn * total).frame;
}

function drawFrame(context, look, name, equipped, heading, frame, x, y, scale) {
  const image = atlasOf(look, name, equipped);
  if (!image.complete || image.naturalWidth === 0) return;
  const cell = look.cell;
  context.imageSmoothingEnabled = false;
  context.drawImage(
    image, frame * cell, heading * cell, cell, cell,
    x - look.anchor[0] * scale, y - look.anchor[1] * scale, cell * scale, cell * scale,
  );
}

// drawStrip draws the frames of the action in the heading, the one that shows marked, and moves
// the one that shows on by the times of the frames, at the speed that is set.
function drawStrip(canvas, look, state, now) {
  const action = look.actions[state.action];
  const cell = look.cell * STRIP_SCALE;
  const width = cell * action.frames;
  if (canvas.width !== width || canvas.height !== cell + 22) {
    canvas.width = width;
    canvas.height = cell + 22;
  }
  if (state.playing) {
    if (state.startedAt === undefined) state.startedAt = now - elapsedBefore(action, state.frame) / state.rate;
    const shown = frameOfTime(action, (now - state.startedAt) * state.rate);
    state.frame = shown.frame;
  }
  const context = canvas.getContext('2d');
  context.clearRect(0, 0, canvas.width, canvas.height);
  context.font = '12px ui-monospace, monospace';
  for (let frame = 0; frame < action.frames; frame++) {
    if (frame === state.frame) {
      context.fillStyle = 'rgba(80,160,255,0.25)';
      context.fillRect(frame * cell, 0, cell, canvas.height);
    }
    drawFrame(
      context, look, state.action, state.equipped, state.heading, frame,
      frame * cell + look.anchor[0] * STRIP_SCALE, look.anchor[1] * STRIP_SCALE, STRIP_SCALE,
    );
    context.fillStyle = '#888';
    context.fillText(`${frame}  ${action.durationsMs[frame]} ms`, frame * cell + 4, cell + 16);
  }
}

// elapsedBefore is the time at which the frame begins.
function elapsedBefore(action, frame) {
  return action.durationsMs.slice(0, frame).reduce((sum, ms) => sum + ms, 0);
}

// drawWheel draws the frame that shows in each of the 16 headings.
function drawWheel(canvas, look, state) {
  const cell = look.cell;
  const columns = 8;
  const width = cell * columns;
  const height = (cell + 14) * 2;
  if (canvas.width !== width || canvas.height !== height) {
    canvas.width = width;
    canvas.height = height;
  }
  const context = canvas.getContext('2d');
  context.clearRect(0, 0, width, height);
  context.font = '11px ui-monospace, monospace';
  for (let heading = 0; heading < 16; heading++) {
    const x = (heading % columns) * cell;
    const y = Math.floor(heading / columns) * (cell + 14);
    if (heading === state.heading) {
      context.fillStyle = 'rgba(80,160,255,0.25)';
      context.fillRect(x, y, cell, cell + 14);
    }
    drawFrame(
      context, look, state.action, state.equipped, heading, state.frame,
      x + look.anchor[0], y + look.anchor[1], 1,
    );
    context.fillStyle = '#888';
    context.fillText(`${heading} ${SHORT[heading]}`, x + 2, y + cell + 10);
  }
}

// movementOf is the look moving over the ground: it goes at a speed in units a second, as the game
// moves it, and the frame is the one that the client draws for the distance gone. The speed and the
// distance of a cycle can be set, to see them and to tell them.
function movementOf(look, state) {
  const box = element('div', { className: 'movement' });
  box.append(element('h4', { textContent: 'Moving over the ground' }));
  const walkSpeed = media.player.walkPerSecond;
  const runSpeed = walkSpeed + media.player.runBonusPerSecond;
  const gaits = ['walk', 'run'].filter((name) => look.actions[name] !== undefined);
  if (gaits.length === 0) return box;
  state.gait = gaits.includes('run') ? 'run' : gaits[0];
  const speedOfGait = (name) => (name === 'run' ? runSpeed : walkSpeed);
  state.speed = speedOfGait(state.gait);
  state.cycle = look.actions[state.gait].distancePerCycle ?? 0;

  const gaitSelect = selectOf(gaits);
  gaitSelect.value = state.gait;
  const headingSelect = selectOf(HEADINGS.map((name, index) => `${index} ${name}`));
  const speedInput = element('input', { type: 'number', min: '0', step: '10', value: String(state.speed) });
  const cycleInput = element('input', { type: 'number', min: '1', step: '1', value: String(state.cycle) });
  const zoomInput = element('input', { type: 'range', min: '0.5', max: '4', step: '0.5', value: '1' });
  const zoomText = element('span', { textContent: '1x' });
  const followBox = element('input', { type: 'checkbox', checked: true });
  const movingBox = element('input', { type: 'checkbox', checked: true });
  const reset = element('button', { type: 'button', textContent: 'Manifest value' });
  const readout = element('p', { className: 'facts' });
  const controls = element('div', { className: 'controls' });
  controls.append(
    labelled('gait', gaitSelect), labelled('heading', headingSelect),
    labelled('speed (units/s)', speedInput), labelled('distancePerCycle (units)', cycleInput), reset,
    labelled('zoom', zoomInput, zoomText), labelled('ground moves (camera follows)', followBox),
    labelled('moving', movingBox),
  );
  const track = canvasOf(TRACK_WIDTH, TRACK_HEIGHT);
  const trackBox = element('div', { className: 'preview open' });
  trackBox.append(track);
  box.append(controls, readout, trackBox);

  gaitSelect.addEventListener('change', () => {
    state.gait = gaitSelect.value;
    speedInput.value = String(speedOfGait(state.gait));
    state.speed = speedOfGait(state.gait);
    state.cycle = look.actions[state.gait].distancePerCycle ?? 0;
    cycleInput.value = String(state.cycle);
  });
  headingSelect.addEventListener('change', () => { state.heading2 = headingSelect.selectedIndex; });
  speedInput.addEventListener('input', () => { state.speed = Math.max(0, Number(speedInput.value)); });
  cycleInput.addEventListener('input', () => { state.cycle = Math.max(1, Number(cycleInput.value)); });
  reset.addEventListener('click', () => {
    state.cycle = look.actions[state.gait].distancePerCycle ?? 0;
    cycleInput.value = String(state.cycle);
  });
  zoomInput.addEventListener('input', () => {
    state.zoom = Number(zoomInput.value);
    zoomText.textContent = `${state.zoom}x`;
  });
  followBox.addEventListener('change', () => { state.following = followBox.checked; });
  movingBox.addEventListener('change', () => { state.moving = movingBox.checked; });
  animations.add({ canvas: track, draw: (now) => drawTrack(track, look, state, now, readout) });
  return box;
}

// drawTrack moves the look by the distance that its speed goes in the time since the last frame, and
// draws the ground with marks at each cell and each block, and the frame for the distance gone. With
// the camera following, the look stays in the middle and the ground moves under it, as in the game;
// otherwise the look goes across the ground and comes back to the start of it.
function drawTrack(canvas, look, state, now, readout) {
  const action = look.actions[state.gait];
  const elapsed = state.last === undefined ? 0 : Math.min(100, now - state.last);
  state.last = now;
  const angle = (state.heading2 * Math.PI * 2) / HEADINGS.length;
  const dx = Math.cos(angle);
  const dy = Math.sin(angle);
  if (state.moving) state.travel += (state.speed * elapsed) / 1000;
  const frame = frameOfTravel(action, state.cycle, state.travel);
  const zoom = state.zoom;
  const context = canvas.getContext('2d');
  context.clearRect(0, 0, canvas.width, canvas.height);
  const centerX = canvas.width / 2;
  const centerY = canvas.height * 0.62;
  // where the look is on the ground, and where the ground is in the middle of the screen
  let lookX = centerX;
  let lookY = centerY;
  let groundX = state.travel * dx;
  let groundY = state.travel * dy;
  if (!state.following) {
    const range = canvas.width / zoom - 160;
    const along = state.travel % range;
    groundX = 0;
    groundY = 0;
    lookX = 80 * zoom + along * zoom * Math.abs(dx);
    lookY = centerY + along * zoom * dy * 0.4;
    if (dx < 0) lookX = canvas.width - lookX;
  }
  drawGround(context, canvas, groundX, groundY, centerX, centerY, zoom);
  drawFrame(context, look, state.gait, false, state.heading2, frame, lookX, lookY, look.scale * zoom);
  const framesPerSecond = state.cycle > 0 ? (state.speed / state.cycle) * action.frames : 0;
  readout.textContent = [
    `speed ${state.speed} units/s`, `distance gone ${state.travel.toFixed(0)}`,
    `frame ${frame} of ${action.frames}`, `cycles ${state.cycle > 0 ? (state.speed / state.cycle).toFixed(2) : 0}/s`,
    `frames ${framesPerSecond.toFixed(1)}/s`,
    `a cycle is ${state.cycle} units = ${(state.cycle / GROUND_CELL).toFixed(1)} cells`,
    `manifest ${action.distancePerCycle ?? 'none'} · designer's times ${
      action.durationsMs.reduce((sum, ms) => sum + ms, 0)} ms a cycle = ${
      ((state.speed * action.durationsMs.reduce((sum, ms) => sum + ms, 0)) / 1000).toFixed(0)} units at this speed`,
  ].join(' · ');
}

// drawGround draws the ground seen from the camera at (groundX, groundY), with a mark at each cell
// of it and a stronger one at each block, so that the eye can follow how it moves under the feet.
function drawGround(context, canvas, groundX, groundY, centerX, centerY, zoom) {
  context.fillStyle = 'rgba(120,160,90,0.18)';
  context.fillRect(0, 0, canvas.width, canvas.height);
  const first = (value, size) => Math.floor(value / size) * size;
  const left = groundX - centerX / zoom;
  const right = groundX + (canvas.width - centerX) / zoom;
  const top = groundY - centerY / zoom;
  const bottom = groundY + (canvas.height - centerY) / zoom;
  for (let x = first(left, GROUND_CELL); x <= right; x += GROUND_CELL) {
    context.fillStyle = x % GROUND_BLOCK === 0 ? 'rgba(0,0,0,0.5)' : 'rgba(0,0,0,0.18)';
    context.fillRect(centerX + (x - groundX) * zoom, 0, x % GROUND_BLOCK === 0 ? 2 : 1, canvas.height);
  }
  for (let y = first(top, GROUND_CELL); y <= bottom; y += GROUND_CELL) {
    context.fillStyle = y % GROUND_BLOCK === 0 ? 'rgba(0,0,0,0.5)' : 'rgba(0,0,0,0.18)';
    context.fillRect(0, centerY + (y - groundY) * zoom, canvas.width, y % GROUND_BLOCK === 0 ? 2 : 1);
  }
}

function labelled(text, ...inputs) {
  const label = element('label', { className: 'labelled' });
  label.append(`${text} `, ...inputs);
  return label;
}

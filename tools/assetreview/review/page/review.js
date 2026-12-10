'use strict';

// The page reads /media.json (the catalogs of the art and the audio of the world, as the client
// is given them, and the names of the numbers they are told by) and shows each picture, song and
// sound with its key and what in the game uses it. It reads /skills.json and shows each skill with
// its words, its numbers and owners, its activity and the rules that its tags make, its pictures
// and the items that teach it. A new medium is a row of MEDIA.

const FRAME_MS = 125;
const SHEET_FRAME_MS = 50;
const CELL_SCALE = 2;
// a picture this small, in pixels, or smaller is shown SMALL_SCALE times as large
const SMALL_PICTURE = 48;
const SMALL_SCALE = 3;

const MEDIA = [
  { id: 'pictures', label: 'Pictures', show: showPictures },
  { id: 'songs', label: 'Songs', show: showSongs },
  { id: 'sounds', label: 'Sounds', show: showSounds },
  { id: 'skills', label: 'Skills', show: showSkills },
  { id: 'characters', label: 'Characters', show: showCharacters },
];

// TAG_RULES are what each tag of an activity means to the activities that come while it runs, and
// to the ones that run when it comes (R0: a new tag is a row).
const TAG_RULES = {
  move: 'is a walk: it ends every running activity tagged broken_by_move',
  skill: 'is a skill: it ends every running activity tagged broken_by_skill',
  rooted: 'refuses a walk while it runs (the client is told why)',
  busy: 'refuses a skill and an attack while it runs (the client is told why)',
  broken_by_move: 'ends when a walk starts',
  broken_by_skill: 'ends when a skill or an attack starts',
  dragon_flight: 'names the charge of dragon flight: its key lets the dragons go',
};

const animations = new Set();
let current = MEDIA.find((medium) => medium.id === location.hash.slice(1))?.id ?? MEDIA[0].id;
let media;
let skills;

document.getElementById('reload').addEventListener('click', () => load());
document.getElementById('search').addEventListener('input', filter);
for (const medium of MEDIA) {
  const button = element('button', { type: 'button', textContent: medium.label });
  button.dataset.medium = medium.id;
  button.addEventListener('click', () => { current = medium.id; render(); });
  document.getElementById('tabs').append(button);
}
requestAnimationFrame(animate);
load();

async function load() {
  const problem = document.getElementById('problem');
  try {
    const response = await fetch('media.json', { cache: 'no-store' });
    if (!response.ok) throw new Error(await response.text());
    media = await response.json();
    const skillsResponse = await fetch('skills.json', { cache: 'no-store' });
    if (!skillsResponse.ok) throw new Error(await skillsResponse.text());
    skills = await skillsResponse.json();
    problem.hidden = true;
  } catch (error) {
    problem.textContent = `The world cannot be read: ${error.message}`;
    problem.hidden = false;
    media = undefined;
  }
  render();
}

function render() {
  for (const button of document.querySelectorAll('#tabs button')) {
    button.setAttribute('aria-pressed', String(button.dataset.medium === current));
  }
  animations.clear();
  const sections = document.getElementById('sections');
  sections.replaceChildren();
  if (media === undefined) return;
  MEDIA.find((medium) => medium.id === current).show(sections);
  filter();
}

// --- pictures ---

function showPictures(sections) {
  const uses = pictureUses();
  const byBranch = new Map();
  for (const key of Object.keys(media.art.pictures).sort()) {
    const branch = key.includes('/') ? key.slice(0, key.lastIndexOf('/')) : '';
    if (!byBranch.has(branch)) byBranch.set(branch, []);
    byBranch.get(branch).push(key);
  }
  for (const [branch, keys] of byBranch) {
    const grid = section(sections, branch + '/', keys.length);
    for (const key of keys) grid.append(pictureCard(key, media.art.pictures[key], uses.get(key) ?? []));
  }
}

// pictureUses is, for each key of a picture, what the tables of the catalog use it for.
function pictureUses() {
  const uses = new Map();
  const use = (key, text) => {
    if (!uses.has(key)) uses.set(key, []);
    uses.get(key).push(text);
  };
  const art = media.art;
  for (const [number, key] of Object.entries(art.forms)) {
    use(key, `form ${media.names.forms[number] ?? number}`);
  }
  for (const type of Object.values(art.types)) {
    if (type.sprite) use(type.sprite, `static entity ${type.name}`);
  }
  for (const [number, zone] of Object.entries(art.zones)) {
    for (const layer of zone.layers) use(layer.tileset, `zone ${number}, layer ${layer.name}`);
    if (zone.minimap) use(zone.minimap, `zone ${number}, minimap`);
  }
  for (const item of Object.values(art.items)) {
    use(item.icon, `item ${item.name}, icon`);
    use(item.ground, `item ${item.name}, on the ground`);
  }
  for (const skill of Object.values(art.skills)) use(skill.icon, `skill ${skill.name}, icon`);
  return uses;
}

function pictureCard(key, picture, uses) {
  const facts = [];
  const preview = element('div', { className: 'preview' });
  const controls = element('div', { className: 'controls' });
  const card = cardOf(key, uses, preview, controls, facts);
  const image = new Image();
  image.src = picture.url;
  image.addEventListener('error', () => { preview.textContent = `no file at ${picture.url}`; });
  image.addEventListener('load', () => {
    facts.push(`${image.naturalWidth} × ${image.naturalHeight} px`);
    if (picture.atlas) showAtlas(image, picture.atlas, preview, controls, facts);
    else if (picture.frames) showFrames(image, picture.frames, preview, facts);
    else showWhole(image, picture, preview, facts);
    card.querySelector('.facts').replaceChildren(...facts.map((fact) => element('li', { textContent: fact })));
  });
  facts.push(picture.url.replace(/^\/files\//, ''));
  return card;
}

function showWhole(image, picture, preview, facts) {
  if (picture.tileSize) facts.push(`tileset: tiles of ${picture.tileSize}, ${picture.columns} to a row, padding ${picture.padding}`);
  if (picture.anchorX !== undefined || picture.anchorY !== undefined) {
    facts.push(`stands at ${picture.anchorX ?? 0}, ${picture.anchorY ?? 0} (the red dot)`);
    const canvas = canvasOf(image.naturalWidth, image.naturalHeight);
    const context = canvas.getContext('2d');
    context.drawImage(image, 0, 0);
    context.fillStyle = '#e53935';
    context.beginPath();
    context.arc(picture.anchorX ?? 0, picture.anchorY ?? 0, 3, 0, Math.PI * 2);
    context.fill();
    preview.append(canvas);
    return;
  }
  if (image.naturalWidth <= SMALL_PICTURE && image.naturalHeight <= SMALL_PICTURE) {
    facts.push(`shown ${SMALL_SCALE} times as large`);
    image.style.width = `${image.naturalWidth * SMALL_SCALE}px`;
    image.style.imageRendering = 'pixelated';
  }
  preview.append(image);
}

// showAtlas plays a clip of a row of the atlas, or a whole row when it names no clip, and can show
// the whole sheet with its cells numbered.
function showAtlas(image, atlas, preview, controls, facts) {
  const rowCount = Math.ceil(image.naturalHeight / atlas.cell);
  facts.push(`atlas: cells of ${atlas.cell}, ${atlas.columns} to a row, ${rowCount} rows`);
  if (atlas.baseline) facts.push(`feet on the line ${atlas.baseline} of a cell`);
  const rows = atlas.rows ? Object.entries(atlas.rows) : [...Array(rowCount).keys()].map((row) => [`row ${row}`, row]);
  const clips = atlas.clips ? Object.entries(atlas.clips) : [['whole row', { column: 0, frames: atlas.columns }]];
  const rowSelect = selectOf(rows.map(([name]) => name));
  const clipSelect = selectOf(clips.map(([name]) => name));
  const sheetButton = element('button', { type: 'button', textContent: 'Sheet' });
  controls.append(rowSelect, clipSelect, sheetButton);
  const canvas = canvasOf(atlas.cell * CELL_SCALE, atlas.cell * CELL_SCALE);
  const context = canvas.getContext('2d');
  const sheet = sheetOf(image, atlas, rowCount);
  preview.append(canvas);
  const animation = {
    canvas,
    draw(now) {
      const row = rows[rowSelect.selectedIndex][1];
      const clip = clips[clipSelect.selectedIndex][1];
      const frame = clip.column + Math.floor(now / FRAME_MS) % clip.frames;
      const cell = row * atlas.columns + frame;
      context.clearRect(0, 0, canvas.width, canvas.height);
      context.imageSmoothingEnabled = false;
      context.drawImage(image, (cell % atlas.columns) * atlas.cell, Math.floor(cell / atlas.columns) * atlas.cell,
        atlas.cell, atlas.cell, 0, 0, canvas.width, canvas.height);
      if (atlas.baseline) {
        context.strokeStyle = 'rgba(229, 57, 53, 0.6)';
        context.beginPath();
        context.moveTo(0, atlas.baseline * CELL_SCALE + 0.5);
        context.lineTo(canvas.width, atlas.baseline * CELL_SCALE + 0.5);
        context.stroke();
      }
    },
  };
  animations.add(animation);
  sheetButton.addEventListener('click', () => {
    const showingSheet = sheetButton.getAttribute('aria-pressed') === 'true';
    sheetButton.setAttribute('aria-pressed', String(!showingSheet));
    preview.replaceChildren(showingSheet ? canvas : sheet);
    rowSelect.disabled = clipSelect.disabled = !showingSheet;
  });
}

// sheetOf is the whole atlas with the line of each cell and its number.
function sheetOf(image, atlas, rowCount) {
  const canvas = canvasOf(image.naturalWidth, image.naturalHeight);
  const context = canvas.getContext('2d');
  context.drawImage(image, 0, 0);
  context.strokeStyle = 'rgba(47, 111, 94, 0.7)';
  context.fillStyle = 'rgba(47, 111, 94, 0.9)';
  context.font = '11px ui-monospace, monospace';
  for (let row = 0; row < rowCount; row += 1) {
    for (let column = 0; column < atlas.columns; column += 1) {
      const x = column * atlas.cell;
      const y = row * atlas.cell;
      context.strokeRect(x + 0.5, y + 0.5, atlas.cell - 1, atlas.cell - 1);
      context.fillText(String(row * atlas.columns + column), x + 3, y + 12);
    }
  }
  return canvas;
}

// showFrames plays the frames of a sheet in their order, each drawn at its offset.
function showFrames(image, frames, preview, facts) {
  facts.push(`sheet of ${frames.length} frames`);
  const left = Math.min(...frames.map((f) => f[4]));
  const top = Math.min(...frames.map((f) => f[5]));
  const right = Math.max(...frames.map((f) => f[4] + f[2]));
  const bottom = Math.max(...frames.map((f) => f[5] + f[3]));
  const canvas = canvasOf(right - left, bottom - top);
  const context = canvas.getContext('2d');
  preview.append(canvas);
  animations.add({
    canvas,
    draw(now) {
      const [x, y, width, height, offsetX, offsetY] = frames[Math.floor(now / SHEET_FRAME_MS) % frames.length];
      context.clearRect(0, 0, canvas.width, canvas.height);
      context.drawImage(image, x, y, width, height, offsetX - left, offsetY - top, width, height);
    },
  });
}

// --- songs and sounds ---

function showSongs(sections) {
  const uses = new Map();
  for (const [zone, playlist] of Object.entries(media.audio.zones ?? {})) {
    playlist.forEach((key, index) => {
      if (!uses.has(key)) uses.set(key, []);
      uses.get(key).push(`zone ${zone}, song ${index + 1} of ${playlist.length}`);
    });
  }
  const keys = Object.keys(media.audio.songs ?? {}).sort();
  const grid = section(sections, 'music/', keys.length);
  for (const key of keys) grid.append(audioCard(key, media.audio.songs[key].url, uses.get(key) ?? [], true));
}

function showSounds(sections) {
  const uses = new Map();
  const use = (key, text) => {
    if (!key) return;
    if (!uses.has(key)) uses.set(key, []);
    uses.get(key).push(text);
  };
  for (const [number, sounds] of Object.entries(media.audio.skills ?? {})) {
    const name = media.names.skills[number] ?? number;
    use(sounds.cast, `skill ${name}, cast`);
    use(sounds.hit, `skill ${name}, hit`);
  }
  for (const [number, sounds] of Object.entries(media.audio.items ?? {})) {
    use(sounds.use, `item ${media.names.items[number] ?? number}, use`);
  }
  const keys = Object.keys(media.audio.sounds ?? {}).sort();
  const grid = section(sections, 'sfx/', keys.length);
  for (const key of keys) grid.append(audioCard(key, media.audio.sounds[key].url, uses.get(key) ?? [], false));
}

function audioCard(key, url, uses, wide) {
  const facts = [url.replace(/^\/files\//, '')];
  const player = element('audio', { controls: true, preload: 'metadata', src: url });
  player.addEventListener('loadedmetadata', () => {
    facts.unshift(`${player.duration.toFixed(2)} s`);
    card.querySelector('.facts').replaceChildren(...facts.map((fact) => element('li', { textContent: fact })));
  });
  const card = cardOf(key, uses, player, null, facts);
  if (wide) card.classList.add('wide');
  return card;
}

// --- skills ---

// showSkills shows each skill as a section of tables: what the player reads of it in each language,
// its numbers, which every owner reads from the configuration, its activity with the rules
// of its tags, the pictures of its effects, and the items that teach it.
function showSkills(sections) {
  if (skills === undefined) return;
  const part = element('section');
  const heading = element('h2', { textContent: 'skills ' });
  heading.append(element('small', { textContent: String(skills.skills.length) }));
  part.append(heading);
  for (const skill of skills.skills) part.append(skillArticle(skill));
  sections.append(part);
}

function skillArticle(skill) {
  const article = element('article', { className: 'card skill' });
  const languages = Object.keys(skills.languages).sort();
  const nameIn = (code, key) => skills.languages[code]?.[key] ?? `(no ${key})`;
  article.dataset.search = [
    skill.name, ...languages.map((code) => nameIn(code, skill.nameKey)),
    skill.activity?.name ?? 'instant', ...(skill.activity?.tags ?? []),
  ].join(' ').toLowerCase();

  const title = element('div', { className: 'skill-title' });
  if (skill.icon) title.append(pictureImage(skill.icon, 'skill-icon'));
  const names = element('div');
  names.append(element('h3', { textContent: `${skill.id}. ${skill.name}` }));
  names.append(element('div', { className: 'muted', textContent: languages.map((code) => nameIn(code, skill.nameKey)).join(' · ') }));
  title.append(names);
  const badges = element('div', { className: 'badges' });
  badges.append(badge(skill.castable ? 'cast' : 'passive'));
  badges.append(badge(skill.activity ? `activity: ${skill.activity.name}` : 'instant'));
  title.append(badges);
  article.append(title);

  article.append(subheading('Words'), table(['language', 'name', 'description'],
    languages.map((code) => [code, nameIn(code, skill.nameKey), nameIn(code, skill.descriptionKey)])));

  article.append(subheading(`Numbers, owned by ${skill.owners.join(', ')}`), table(['field', 'value', 'from', 'key'],
    skill.numbers.map((number) => [number.field, number.value,
      number.configured ? 'world' : 'missing', number.key])));

  if (skill.properties.length > 0) {
    article.append(subheading('Properties of the description'), table(['property', 'value', 'shown as a line'],
      skill.properties.map((property) => [property.name, property.value, property.shown ? 'yes' : 'no'])));
  }

  article.append(subheading('Activity and rules'));
  if (skill.activity) {
    const activity = skill.activity;
    article.append(table(['kind', 'name', 'settles when broken'],
      [[activity.id, activity.name, activity.settlesWhenBroken ? 'yes' : 'no']]));
    article.append(table(['tag', 'rule'], activity.tags.map((tag) => [tag, TAG_RULES[tag] ?? '(no rule written)'])));
  } else {
    article.append(element('p', { className: 'muted', textContent:
      'Instant: it starts no activity. A running activity tagged busy refuses it; it ends every running activity tagged broken_by_skill.' }));
  }

  article.append(subheading('Pictures'));
  const pictures = element('div', { className: 'grid' });
  const pictureKeys = [skill.icon, ...skill.effects].filter(Boolean);
  for (const key of pictureKeys) {
    const picture = media.art.pictures[key];
    if (picture !== undefined) pictures.append(pictureCard(key, picture, [`skill ${skill.name}`]));
  }
  if (pictureKeys.length === 0) pictures.append(element('p', { className: 'muted', textContent: 'none' }));
  article.append(pictures);

  article.append(subheading('Taught by'));
  if (skill.taughtBy.length === 0) {
    article.append(element('p', { className: 'muted', textContent: 'no item' }));
  } else {
    const items = element('div', { className: 'items' });
    for (const item of skill.taughtBy) {
      const row = element('div', { className: 'item' });
      if (item.icon) row.append(pictureImage(item.icon, 'item-icon'));
      row.append(element('span', { textContent: `${item.name} · ${languages.map((code) => nameIn(code, item.nameKey)).join(' · ')}` }));
      items.append(row);
    }
    article.append(items);
  }
  return article;
}

function pictureImage(key, className) {
  const picture = media.art.pictures[key];
  const image = element('img', { className, alt: key, title: key });
  if (picture !== undefined) image.src = picture.url;
  return image;
}

function badge(text) {
  return element('span', { className: 'badge', textContent: text });
}

function subheading(text) {
  return element('h4', { textContent: text });
}

function table(headings, rows) {
  const result = element('table');
  const head = element('tr');
  for (const heading of headings) head.append(element('th', { textContent: heading }));
  result.append(head);
  for (const cells of rows) {
    const row = element('tr');
    for (const cell of cells) row.append(element('td', { textContent: String(cell) }));
    result.append(row);
  }
  return result;
}

// --- parts of the page ---

function section(sections, title, count) {
  const heading = element('h2', { textContent: title });
  heading.append(' ', element('small', { textContent: `${count}` }));
  const grid = element('div', { className: 'grid' });
  const part = element('section');
  part.append(heading, grid);
  sections.append(part);
  return grid;
}

// cardOf is the card of an asset: its preview, its key with a button that copies it, its facts and
// its uses (or that no table of the catalog names it, so the code of the client does).
function cardOf(key, uses, preview, controls, facts) {
  const card = element('article', { className: 'card' });
  card.dataset.search = `${key} ${uses.join(' ')}`.toLowerCase();
  const keyLine = element('div', { className: 'key' });
  const copy = element('button', { type: 'button', textContent: 'Copy' });
  copy.addEventListener('click', () => copyText(key));
  keyLine.append(element('span', { textContent: key }), copy);
  const useList = element('ul', { className: 'uses' });
  for (const text of uses) useList.append(element('li', { textContent: text }));
  if (uses.length === 0) useList.append(element('li', { className: 'unnamed', textContent: 'named by the code of the client' }));
  const factList = element('ul', { className: 'facts' });
  for (const fact of facts) factList.append(element('li', { textContent: fact }));
  if (preview.classList.contains('preview')) {
    preview.addEventListener('click', () => preview.classList.toggle('open'));
  }
  card.append(preview);
  if (controls) card.append(controls);
  card.append(keyLine, useList, factList);
  return card;
}

function filter() {
  const words = document.getElementById('search').value.toLowerCase().split(/\s+/).filter(Boolean);
  for (const part of document.querySelectorAll('#sections section')) {
    let shown = 0;
    for (const card of part.querySelectorAll(':scope > .grid > .card, :scope > .card')) {
      const match = words.every((word) => card.dataset.search.includes(word));
      card.hidden = !match;
      if (match) shown += 1;
    }
    part.hidden = shown === 0;
  }
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    const area = element('textarea', { value: text });
    document.body.append(area);
    area.select();
    document.execCommand('copy');
    area.remove();
  }
  const toast = document.getElementById('toast');
  toast.textContent = `Copied ${text}`;
  toast.hidden = false;
  clearTimeout(copyText.timer);
  copyText.timer = setTimeout(() => { toast.hidden = true; }, 1200);
}

// animate draws the frame of the time of each animation that is on the screen: the ones that are
// scrolled away are not drawn, so a long page of them stays quick.
function animate(now) {
  for (const animation of animations) {
    if (animation.canvas.isConnected && !animation.canvas.closest('[hidden]') && onScreen(animation.canvas)) {
      animation.draw(now);
    }
  }
  requestAnimationFrame(animate);
}

function onScreen(canvas) {
  const box = canvas.getBoundingClientRect();
  return box.bottom > 0 && box.top < window.innerHeight && box.width > 0;
}

function selectOf(names) {
  const select = element('select');
  for (const name of names) select.append(element('option', { textContent: name }));
  return select;
}

function canvasOf(width, height) {
  return element('canvas', { width, height });
}

function element(tag, properties = {}) {
  return Object.assign(document.createElement(tag), properties);
}

import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  configFile: false,
  server: { middlewareMode: true, watch: null, hmr: false, ws: false },
  optimizeDeps: { noDiscovery: true },
});
const { ArenaControls } = await vite.ssrLoadModule('/src/game/arenaControls.ts');
const net = await vite.ssrLoadModule('/src/game/net.ts');
const { clubActionReadout, treeActionReadout } = await vite.ssrLoadModule('/src/game/fieldActions.ts');
const { FieldLabels } = await vite.ssrLoadModule('/src/game/renderer/fieldLabels.ts');
const { drawActorAuraLayer } = await vite.ssrLoadModule('/src/game/renderer/actorAuraDraw.ts');
const { setUiTheme, initUiTheme, isNeoUi } = await vite.ssrLoadModule('/src/game/uiTheme.ts');
const { fieldKeys, bindFieldKey, actionCode, resetFieldKeys, parseLayout, normalizeFieldHint } = await vite.ssrLoadModule('/src/game/fieldKeys.ts');
const { chestPrompt } = await vite.ssrLoadModule('/src/game/nearbyChests.ts');
const { resolveItemIconKey } = await vite.ssrLoadModule('/src/game/assets.ts');
await vite.close();

const { clubs } = JSON.parse(await readFile(new URL('../../server/data/clubs_base6.json', import.meta.url), 'utf8'));
const club = (id) => clubs.find((c) => c.id === id);

function stubBrowser(t) {
  const data = new Map();
  const window = { localStorage: { getItem: (k) => data.get(k), setItem: (k, v) => data.set(k, v) } };
  const document = { documentElement: { dataset: {} } };
  for (const [key, value] of Object.entries({ window, document })) {
    const previous = Object.getOwnPropertyDescriptor(globalThis, key);
    Object.defineProperty(globalThis, key, { configurable: true, value });
    t.after(() => {
      if (previous) Object.defineProperty(globalThis, key, previous);
      else delete globalThis[key];
    });
  }
  t.after(() => { resetFieldKeys(); setUiTheme('neo'); });
  return { data, window, document };
}

test('Neo is the default on a fresh profile, when settings are invalid and when storage is denied', (t) => {
  const { data, window, document } = stubBrowser(t);
  assert.equal(initUiTheme(), 'neo');
  assert.equal(data.size, 0);
  setUiTheme('classic');
  assert.equal(data.get('dts2d_ui_theme'), 'classic');
  assert.equal(initUiTheme(), 'classic');
  assert.equal(document.documentElement.dataset.uiTheme, 'classic');
  assert.equal(isNeoUi.value, false);
  data.set('dts2d_ui_theme', 'unknown');
  assert.equal(initUiTheme(), 'neo');
  Object.defineProperty(window, 'localStorage', { get() { throw new Error('unavailable'); } });
  setUiTheme('classic');
  assert.equal(initUiTheme(), 'neo');
  assert.equal(document.documentElement.dataset.uiTheme, 'neo');
  assert.equal(bindFieldKey('E', 'T'), false);
  assert.equal(actionCode('KeyT'), 'KeyE');
});

test('remapping swaps collisions and keeps the original club slots, interaction prompts and Classic controls coherent', (t) => {
  const { data } = stubBrowser(t);
  initUiTheme();
  const original = { ...fieldKeys.value };
  assert.equal(bindFieldKey('F', 'Q'), true);
  assert.equal(actionCode('KeyF'), 'KeyQ');
  assert.equal(actionCode('KeyQ'), 'KeyF');
  assert.equal(chestPrompt({}), '按[Q]打开');
  assert.equal(chestPrompt({ locked: true }), '按[Q]解锁');
  assert.equal(bindFieldKey('C', 'T'), true);
  assert.equal(actionCode('KeyT'), 'KeyC');
  assert.equal(actionCode('KeyC'), '');
  for (const key of 'WASDML') {
    assert.equal(bindFieldKey('F', key), false);
    assert.equal(actionCode('Key' + key), 'Key' + key);
  }
  assert.equal(actionCode('Space'), 'Space');
  assert.deepEqual(parseLayout(data.get('dts2d_neo_keys')), fieldKeys.value);
  for (const bad of [null, '{', 'null', '{}', JSON.stringify({ ...original, R: 'Z' }), JSON.stringify({ ...original, J: 'A' })]) {
    assert.deepEqual(parseLayout(bad), original);
  }
  setUiTheme('classic');
  assert.equal(actionCode('KeyQ'), 'KeyQ');
  assert.equal(chestPrompt({}), '按[F]打开');
  setUiTheme('neo');
  assert.equal(actionCode('KeyQ'), 'KeyF');
  resetFieldKeys();
  assert.deepEqual(fieldKeys.value, original);
});

test('previous match hints agree with the map and key bindings without editing chat or new instructions', () => {
  for (const [channel, text, expected] of [
    ['system', '欢迎。 当前暂未挂载社团，可在 [M] 技能页下拉选择社团。', '欢迎。 可在「技能」页选择社团。'],
    ['system', '进入练习训练房。 当前无社团，可在 [M] 技能页下拉挂载社团。', '进入练习训练房。 可在「技能」页选择社团。'],
    ['system', '尚未加入社团，请按 [M] 打开「技能」页下拉选择社团！', '尚未加入社团，请打开「技能」页选择社团。'],
    ['loot', '已装备「长刀」，可在 [M] 技能页下拉选择并挂载契合社团。', '已装备「长刀」，可在「技能」页选择契合当前武器的社团。'],
    ['loot', '「木箱」尚未开启，请先按 [F] 打开。', '「木箱」尚未开启，请先按交互键打开。'],
    ['combat', '已耗能预备「高能」：下次部署或按 E 引爆。', '已耗能预备「高能」：下次部署或右键引爆。'],
  ]) {
    const entry = { channel, text, ts: '09:18:20' };
    const corrected = normalizeFieldHint(entry);
    assert.deepEqual(corrected, { ...entry, text: expected });
    assert.equal(normalizeFieldHint(corrected), corrected);
    const chat = { ...entry, channel: 'chat_public' };
    assert.equal(normalizeFieldHint(chat), chat);
  }
});

test('holding a key and the mouse together never double fires, even across a quick tap', () => {
  const input = new ArenaControls();
  const blade = { weaponKey: 'WK', weaponClass: 'wk_rapier' };
  input.pressAttack('mouse', blade);
  input.releaseAttack('mouse', blade);
  assert.equal(input.consumeActions(), net.ACTION_ATTACK);
  assert.equal(input.consumeActions(), 0);
  input.pressAttack('keyboard', blade);
  input.pressAttack('mouse', blade);
  assert.equal(input.consumeActions(), net.ACTION_ATTACK | net.ACTION_HOLD_ATTACK);
  input.releaseAttack('keyboard', blade);
  assert.equal(input.consumeActions(), net.ACTION_HOLD_ATTACK);
  input.releaseAttack('mouse', blade);
  assert.equal(input.consumeActions(), 0);
});

test('charged attacks release once and reverse throws keep the correct aim on the release frame', () => {
  const input = new ArenaControls();
  const thrown = { weaponKey: 'WC', weaponClass: 'wc_lob' };
  const heavy = { weaponKey: 'WP', weaponClass: 'wp_heavy_club' };
  const bow = { weaponKey: 'WC', weaponClass: 'wb_default' };
  input.pressAttack('keyboard', thrown);
  assert.equal(input.aimYaw(1, thrown), 1 - Math.PI);
  assert.equal(input.consumeActions(), net.ACTION_HOLD_ATTACK);
  input.releaseAttack('keyboard', thrown);
  assert.equal(input.aimYaw(-1, thrown), Math.PI - 1);
  assert.equal(input.consumeActions(), 0);
  assert.equal(input.aimYaw(-1, thrown), -1);
  input.pressAttack('mouse', heavy);
  input.releaseAttack('mouse', heavy);
  assert.equal(input.consumeActions(), net.ACTION_ATTACK);
  input.pressAttack('mouse', bow);
  assert.equal(input.aimYaw(0.5, bow), 0.5);
  assert.equal(input.consumeActions(), net.ACTION_ATTACK | net.ACTION_HOLD_ATTACK);
});

test('HUD mobility and keyboard hold share a release and reset clears all pending commands', () => {
  const input = new ArenaControls();
  input.setHudMobility(true);
  input.setHudMobility(true);
  assert.equal(input.consumeActions(), net.ACTION_MOBILITY_TAP | net.ACTION_HOLD_MOBILITY);
  input.keys.add('Space');
  input.setHudMobility(false);
  assert.equal(input.consumeActions(), net.ACTION_HOLD_MOBILITY);
  input.keys.delete('Space');
  input.setHudMobility(true);
  input.setHudMobility(false);
  input.active();
  assert.equal(input.consumeActions(), net.ACTION_MOBILITY_TAP | net.ACTION_ACTIVE);
  input.keys.add('ArrowLeft');
  input.keys.add('KeyW');
  assert.deepEqual([input.moveX, input.moveY], [-1, -1]);
  input.keys.add('KeyD');
  assert.equal(input.moveX, 0);
  input.active();
  input.ctrlTapPending = true;
  input.setHudMobility(true);
  input.pressAttack('mouse', { weaponKey: 'WC' });
  input.reset();
  input.releaseAttack('mouse', { weaponKey: 'WC' });
  assert.equal(input.ctrlTapPending, false);
  assert.deepEqual([input.moveX, input.moveY, input.aimYaw(0, { weaponKey: 'WC' }), input.consumeActions()], [0, 0, 0, 0]);
});

test('dash aura starts a fresh graphics path before drawing its arc', () => {
  const calls = [];
  const gfx = new Proxy({}, {
    get(_target, method) {
      return (...args) => { calls.push([method, ...args]); return gfx; };
    },
  });
  drawActorAuraLayer(gfx, {
    actor: { clubId: 1, aimYaw: 0, dashing: true },
    sx: 100, sy: 100, radiusPx: 12, isSelf: false, isMate: false,
    phaseLeft: 0, windupPct: 0, moveYaw: 0.5, moveIdleSec: 0,
    alpha: 1, nowMs: 0, ppm: 20,
  });
  const arcIndex = calls.findIndex(([method]) => method === 'arc');
  assert.ok(arcIndex > 0);
  assert.equal(calls[arcIndex - 1][0], 'beginPath');
  assert.equal(calls[arcIndex + 1][0], 'stroke');
});

test('six clubs use catalog cooldowns, hold status, charging brake and stamina feedback', () => {
  const ready = { weaponMatched: true, sp: 200, mobilityCd: 0, activeCd: 0 };
  for (const { mobility, active } of clubs) {
    assert.equal(clubActionReadout(ready, mobility, true).state, 'ready');
    assert.equal(clubActionReadout({ ...ready, sp: 0 }, mobility, true).label, '体力不足');
    assert.equal(clubActionReadout({ ...ready, mobilityCd: mobility.cooldownSec / 2 }, mobility, true).sweep, 0.5);
    if (active?.id) assert.equal(clubActionReadout({ ...ready, activeCd: active.cooldownSec / 2 }, active).sweep, 0.5);
  }
  assert.equal(clubActionReadout({ ...ready, sprinting: true }, club(3).mobility, true).state, 'active');
  assert.equal(clubActionReadout({ ...ready, charging: true, mobilityCd: 2 }, club(1).mobility, true).label, '再按刹停');
  assert.equal(clubActionReadout({ ...ready, weaponMatched: false }, club(5).mobility, true).label, '非本系');
});

test('readouts respect levels, rage refunds, existing arms, choices and the 255 rage cap', () => {
  const self = { level: 30, rage: 68, weaponMatched: true };
  const tree = club(2).skillTree;
  const slot = (id, from = tree) => ({ key: 'X', skill: from.find((x) => x.id === id) });
  const target = slot('c2_raiding');
  const armed = { ...self, armedSkillId: 'c2_butcher' };
  assert.equal(treeActionReadout(self, target, tree).label, '差 2 怒');
  assert.equal(treeActionReadout(armed, target, tree).state, 'ready');
  assert.equal(treeActionReadout(armed, slot('c2_butcher'), tree).label, '已预备');
  assert.equal(treeActionReadout(self, { ...target, needsBranchChoice: true }).state, 'choice');
  assert.equal(treeActionReadout({ ...self, level: 0 }, target).state, 'locked');
  const charge = slot('c9_charge', club(9).skillTree);
  assert.equal(treeActionReadout({ ...self, weaponMatched: false, rage: 254 }, charge).state, 'ready');
  assert.equal(treeActionReadout({ ...self, rage: 255 }, charge).state, 'locked');
  const twice = slot('c5_double', club(5).skillTree);
  assert.equal(treeActionReadout({ ...self, skillUses: { c5_double: twice.skill.maxUses } }, twice).label, '已耗尽');
});

test('the label grid reserves portraits and bars before loot, clears every frame and survives resize', () => {
  const labels = new FieldLabels();
  labels.begin(320, 180);
  assert.deepEqual(labels.reserveActor(160, 90, 14), { x: 160, y: 67 });
  assert.equal(labels.reserveLoot(164, 86), true);
  assert.equal(labels.claim(160, 92, 4, 11, true), false);
  assert.equal(labels.claim(160, 64, 3, 11), true);
  assert.equal(labels.claim(160, 64, 3, 11, true), false);
  assert.equal(labels.reserveLoot(258, 90), false);
  assert.equal(labels.claim(258, 98, 2, 11), false);
  assert.notEqual(labels.reserveActor(134, 112, 14).x, 134);
  assert.ok(labels.reserveActor(160, 120, 14).y > 134);
  labels.begin(90, 60);
  assert.equal(labels.claim(0, 10, 9, 11), true);
  assert.equal(labels.claim(0, 10, 9, 11), false);
  labels.begin(810, 560);
  assert.equal(labels.claim(160, 92, 4, 11, true), true);
  labels.begin(810, 560);
  assert.equal(labels.claim(160, 92, 4, 11, true), true);
});

test('visible food artwork does not disclose disguised supplies', () => {
  for (const [name, key, family] of [
    ['面包', 'item_bread', 'H'], ['饮用水', 'item_water', 'S'], ['牛肉罐头', 'item_can', 'B'],
    ['治疗针', 'item_syringe', 'H'], ['七彩潘趣酒', 'item_cordial', 'S'],
  ]) {
    for (const prefix of ['H', 'P']) assert.equal(resolveItemIconKey({ name, kind: prefix + family }), key);
  }
});

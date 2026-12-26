import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  configFile: false,
  server: { middlewareMode: true, watch: null, hmr: false, ws: false },
  optimizeDeps: { noDiscovery: true },
});
const layout = await vite.ssrLoadModule('/src/game/fieldLayout.ts');
const { pickupPlan, lootRows, lootCommand } = await vite.ssrLoadModule('/src/game/fieldLoot.ts');
const { GameAudioManager } = await vite.ssrLoadModule('/src/game/audio.ts');
await vite.close();

function overlaps(a, b) {
  return Math.min(a.x + a.width, b.x + b.width) > Math.max(a.x, b.x) &&
    Math.min(a.y + a.height, b.y + b.height) > Math.max(a.y, b.y);
}

test('presets and the nearby list leave the aim point, clock, and bottom controls clear', () => {
  for (const [w, h] of [[1280, 720], [1366, 768], [1440, 900], [1920, 1080], [1024, 768], [3440, 1440], [960, 540]]) {
    const m = layout.fieldMetrics(w, h);
    for (const id of Object.keys(layout.presetNames)) {
      const b = layout.panelBoxes(m, layout.presetLayout(id), id === 'south');
      assert.ok(layout.fits(m, b), [id, w, h].join(' '));
      assert.deepEqual(layout.panelBoxes(m, layout.relativePositions(m, b)), b);
      const nearby = layout.nearbyPosition(m, b, 4);
      assert.equal(nearby.rows, 4);
      const occupied = [m.aim, m.time];
      for (const box of [...Object.values(b), nearby.box]) {
        assert.ok(!occupied.some(other => overlaps(box, other)));
        assert.ok(box.x >= m.margin && box.x + box.width <= w - m.margin);
        assert.ok(box.y >= m.margin && box.y + box.height <= m.margin + m.height);
        occupied.push(box);
      }
    }
  }
});

test('custom layouts protect the crosshair and clock and ignore bad local preferences', () => {
  const m = layout.fieldMetrics(1440, 900);
  const custom = layout.presetLayout('standard');
  custom.pack = [0.01, 0.17];
  assert.ok(layout.fits(m, layout.panelBoxes(m, custom)));
  const saved = { layout: custom, preset: 'custom', merge: false, ask: false, rows: 1 };
  const restored = layout.parseFieldPreferences(JSON.stringify(saved));
  assert.deepEqual(restored.layout, custom);
  assert.equal(restored.rows, 1);
  assert.equal(restored.merge, false);
  for (const bad of [[0.5, 0], [0.5, 0.5], [0, 1]]) {
    assert.ok(!layout.fits(m, layout.panelBoxes(m, { ...custom, pack: bad })));
  }
  custom.radar = [1.5, 1];
  for (const raw of ['{', JSON.stringify(saved), '{"preset":"__proto__"}']) {
    assert.equal(layout.parseFieldPreferences(raw).preset, 'standard');
  }
});

const bread = { name: '面包', kind: 'HH', stack: 2, effect: 120, slot: 2, templateId: 'bread' };
const weapon = { name: '长刀', kind: 'WK', stack: 20, effect: 85, slot: 3 };
function snapshot() {
  const self = { x: 5, y: 5, alive: true, equipment: [] };
  const inventory = [bread, weapon, ...[4, 5, 6, 7].map(slot => ({ ...weapon, slot }))];
  return { self, inventory, chests: [
    { id: 8, x: 9, y: 5, opened: true, items: [{ ...bread, slot: 0 }] },
    { id: 7, x: 5, y: 5, opened: true, dormant: true, items: [weapon] },
  ], items: [
    { ...weapon, id: 9, x: 5, y: 8 }, { ...weapon, id: 10, x: 5, y: 7.5 },
  ], corpses: [{ id: 11, name: '甲', x: 6, y: 5, money: 30, items: [{ ...weapon, slot: 0 }] }] };
}

test('large furniture uses server reach, money ignores capacity, and changing list indices carry item checks', () => {
  const snap = snapshot();
  const rows = lootRows(snap);
  assert.deepEqual(rows.map(r => r.key), ['c8/0', 'g10', 'm11', 'r11/0']);
  assert.equal(pickupPlan(snap, rows[2], true), 0);
  const money = lootCommand(rows[2], 0);
  assert.deepEqual(money, { type: 'loot_corpse', data: { targetSlot: 0, corpseId: 11, itemIdx: -1 } });
  const exchange = lootCommand(rows[3], 2, bread);
  assert.equal(exchange.data.destination.name, '面包');
  assert.equal(exchange.data.source.name, '长刀');
  assert.equal(exchange.data.itemIdx, 0);
  assert.equal(lootCommand(rows[0], 2, bread).data.requireMerge, true);
  assert.equal(lootCommand(rows[1], 5).data.requireEmpty, true);
  assert.equal(lootCommand(rows[1], 0).data.source, undefined);
});

test('full bags merge only compatible items, and disabling automatic stacking targets an empty slot', () => {
  const snap = snapshot();
  const [food, knife] = lootRows(snap);
  assert.equal(pickupPlan(snap, food, true), 0);
  assert.equal(pickupPlan(snap, food, false), -1);
  assert.equal(pickupPlan(snap, knife, true), -1);
  food.item.kind = 'PH';
  assert.equal(pickupPlan(snap, food, true), -1);
  assert.equal(lootCommand(food, 2, bread).data.requireMerge, undefined);
  food.item.kind = 'HH';
  snap.inventory.splice(2, 1);
  assert.equal(pickupPlan(snap, food, false), 4);
  assert.equal(pickupPlan(snap, food, true), 0);
  snap.self.equipment = [{ ...weapon, kind: 'WC', slot: 'weapon' }];
  knife.item.kind = 'WC';
  snap.inventory.push({ ...weapon, slot: 4 });
  assert.equal(pickupPlan(snap, knife, true), 0);
});

test('old volume, explicit zero, channel mix and mute survive reopening the game', t => {
  const data = new Map([['dts2d_bgm_volume', '40']]);
  const previous = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: {
    getItem: k => data.get(k) ?? null, setItem: (k, v) => data.set(k, v),
  } });
  t.after(() => previous ? Object.defineProperty(globalThis, 'localStorage', previous) : delete globalThis.localStorage);
  const audio = new GameAudioManager();
  assert.equal(audio.effectiveVolume('fx'), 0.4);
  audio.setLevel('fx', 25);
  audio.setLevel('amb', 0);
  audio.setLevel('bgm', 75);
  assert.equal(audio.effectiveVolume('fx'), 0.1);
  assert.equal(audio.effectiveVolume('amb'), 0);
  assert.equal(audio.effectiveVolume('bgm'), 0.3);
  audio.toggleMute();
  const restored = new GameAudioManager();
  assert.equal(restored.effectiveVolume('bgm'), 0);
  restored.toggleMute();
  assert.equal(restored.effectiveVolume('bgm'), 0.3);
  assert.equal(restored.effectiveVolume('amb'), 0);
  restored.setLevel('master', 0);
  assert.equal(new GameAudioManager().effectiveVolume('master'), 0);
});

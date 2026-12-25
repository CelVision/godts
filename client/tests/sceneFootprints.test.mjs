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
const { bushContains, bushSpans } = await vite.ssrLoadModule('/src/game/renderer/bushMask.ts');
const { FogWalls } = await vite.ssrLoadModule('/src/game/renderer/fogShadows.ts');
const { clientSegmentBlockedByWall } = await vite.ssrLoadModule('/src/game/renderer/math.ts');
const { ClientPredictor } = await vite.ssrLoadModule('/src/game/predictor.ts');
const { GameNetClient } = await vite.ssrLoadModule('/src/game/net.ts');
const { doorOutline } = await vite.ssrLoadModule('/src/game/renderer/doorOutline.ts');
const { nearbyChests, nearbyChestItems, chestTargetId, chestPrompt } = await vite.ssrLoadModule('/src/game/nearbyChests.ts');
await vite.close();

test('M05 voids survive delta snapshots, stop movement at the rim and clear on map change', async (t) => {
  const { spatial } = JSON.parse(await readFile(new URL('../../server/data/map_templates/m05_command.json', import.meta.url), 'utf8'));
  let socket;
  const stubs = {
    location: { protocol: 'http:', host: 'localhost' },
    sessionStorage: { getItem: () => null },
    WebSocket: class { constructor() { socket = this; } },
  };
  for (const [key, value] of Object.entries(stubs)) {
    const prev = Object.getOwnPropertyDescriptor(globalThis, key);
    Object.defineProperty(globalThis, key, { configurable: true, value });
    t.after(() => {
      if (prev) Object.defineProperty(globalThis, key, prev);
      else delete globalThis[key];
    });
  }
  const frames = [];
  const net = new GameNetClient();
  net.connect({ name: 'probe', club: 1, avatar: '' }, { onSnapshot: snap => frames.push(snap) });
  function frame(mapId, fields = {}) {
    const payload = { mapId, self: { x: 45, y: 14, alive: true }, lastInputSeq: 0, ...fields };
    socket.onmessage({ data: JSON.stringify({ type: 'snapshot', payload }) });
    return frames.at(-1);
  }
  const full = frame(5, { staticIncluded: true, terrainZones: spatial.terrainZones });
  const delta = frame(5);
  assert.equal(delta.terrainZones, full.terrainZones);
  function walk(snap, x, y, dx, dy, steps) {
    const predictor = new ClientPredictor();
    predictor.reconcile({ ...snap, self: { ...snap.self, x, y } });
    for (let i = 1; i <= steps; i++) predictor.predictStep(i, dx, dy, snap);
    return predictor.sampleVisualPos(1 / 30);
  }
  const rim = walk(delta, 45, 14, 0, 1, 40);
  assert.ok(Math.abs(rim.y - 15.3) < 0.01);
  assert.ok(Math.abs(walk(delta, 45, 1, 0, -1, 20).y - 89) < 0.01);
  assert.ok(walk(delta, 32, 4, 0, -1, 40).y >= 3.44);
  assert.ok(walk(delta, 19, 45, 1, 0, 50).x > 23.9);
  const diagonal = walk(delta, 23, 23, 1, 1, 80);
  assert.ok(diagonal.x > 28.6 && diagonal.y > 28.6);
  frame(6, { staticIncluded: true });
  const nextMap = frame(6);
  assert.deepEqual(nextMap.terrainZones, []);
  assert.ok(walk(nextMap, 45, 14, 0, 1, 40).y > 17.9);
});

test('bush fade, inspector and radar agree with server bit order across the map seam', () => {
  const bushMask = { cols: 4, rows: 2, bits: btoa(String.fromCharCode(0b10010110)) };
  const b = { id: 'fern', x: 88, y: 2, w: 4, h: 2, bushMask };
  for (const [x, y, expected] of [
    [88.5, 2.5, false], [89.5, 2.5, true], [0.5, 2.5, true], [1.5, 2.5, false],
    [0.5, 3.5, false], [1.5, 3.5, true], [2.1, 3.5, false],
  ]) assert.equal(bushContains(b, x, y), expected);
  assert.deepEqual(bushSpans(bushMask), [1, 0, 2, 0, 1, 1, 3, 1, 1]);
  assert.equal(bushContains({ ...b, bushMask: undefined }, 88.5, 2.5), true);
});

test('diagonal door casts only its leaf and stops casting when opened', () => {
  const fog = new FogWalls();
  const points = [{ x: 6, y: 5 }, { x: 9, y: 8 }, { x: 8, y: 9 }, { x: 5, y: 6 }];
  const door = { id: 'blast', x: 5, y: 5, w: 4, h: 4, points, open: false };
  const snap = { mapId: 5, doors: [door] };
  fog.sync(snap);
  assert.equal(clientSegmentBlockedByWall(fog.list, 8, 4, 8, 6), false);
  assert.equal(clientSegmentBlockedByWall(fog.list, 8, 4, 8, 10), true);
  door.open = true;
  assert.equal(fog.sync(snap), true);
  assert.equal(fog.list.length, 0);
});

test('edge unlock and completed search show loot on the first stationary frame', () => {
  const counter = { id: 1, x: 45, y: 45, colliderW: 6, colliderH: 2, reachDistanceM: 1.5, opened: false, locked: true };
  const box = { id: 2, x: 49.5, y: 45, opened: false, reachDistanceM: 0 };
  const far = { id: 3, x: 45, y: 24, opened: false };
  const snap = { self: { x: 49.5, y: 45 }, chests: [counter, far, box] };
  assert.deepEqual(nearbyChests(snap, false).map(row => row.chest.id), [2, 1]);
  assert.deepEqual(nearbyChestItems(snap), []);
  const item = { name: '伤药', slot: 3 };
  snap.chests = [{ ...counter, opened: true, locked: false, items: [item] }, { ...box, opened: true, items: [{ slot: 0 }] }];
  assert.deepEqual(nearbyChestItems(snap), [{ chestId: 2, item: { slot: 0 } }, { chestId: 1, item }]);
  assert.equal(nearbyChests(snap, true)[1].dist, 1.5);
  snap.chests = [{ ...counter, opened: true, itemCount: 1, reachDistanceM: undefined }];
  assert.deepEqual(nearbyChestItems(snap), []);
});

test('snapshots without distances keep the server-selected container and authorized loot', () => {
  const closed = { id: 7, opened: false };
  const item = { slot: 1 };
  const snap = { nearChestId: 7, chests: [closed, { id: 8, opened: false }, { id: 9, opened: true, items: [item] }] };
  assert.deepEqual(nearbyChests(snap, false), [{ chest: closed, dist: undefined }]);
  assert.deepEqual(nearbyChestItems(snap), [{ chestId: 9, item }]);
});

test('only the F target prompts, without the object name', () => {
  const snap = { nearChestId: 12 };
  assert.equal(chestTargetId(snap), 12);
  assert.equal(chestTargetId({ ...snap, nearDoorId: 'door' }), undefined);
  assert.equal(chestTargetId({ ...snap, nearDeviceId: 'device' }), undefined);
  const ch = { label: '收容舱异常封装锁柜', verb: '搜索' };
  assert.equal(chestPrompt(ch), '按[F]打开');
  assert.equal(chestPrompt({ ...ch, locked: true }), '按[F]解锁');
  assert.equal(chestPrompt({ ...ch, searchProgress: 0.35 }), '搜索 35%');
  assert.equal(chestPrompt({ ...ch, dormant: true, unlockStage: 2 }), '2禁解锁');
});

test('door highlight follows rotated corners relative to the wrapped center', () => {
  const path = [];
  const g = {
    moveTo(x, y) { path.push([x, y]); return this; },
    lineTo(x, y) { path.push([x, y]); return this; },
    closePath() { path.push('closed'); return this; },
    rect(...bounds) { path.push(bounds); return this; },
  };
  const points = [{ x: 88, y: 5 }, { x: 91, y: 8 }, { x: 90, y: 9 }, { x: 87, y: 6 }];
  doorOutline(g, { x: 87, y: 5, w: 4, h: 4, points }, 50, 60, 10);
  assert.deepEqual(path, [[40, 40], [70, 70], [60, 80], [30, 50], 'closed']);
  path.length = 0;
  doorOutline(g, { x: 10, y: 5, w: 6, h: 1 }, 50, 60, 10);
  assert.deepEqual(path, [[20, 55, 60, 10]]);
});

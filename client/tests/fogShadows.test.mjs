import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

// Load the same TS modules as the browser, without a listening port or Pixi.
const vite = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  configFile: false,
  server: { middlewareMode: true, watch: null, hmr: false },
  optimizeDeps: { noDiscovery: true },
});
const { FogWalls, drawWallShadows } = await vite.ssrLoadModule('/src/game/renderer/fogShadows.ts');
const { clientSegmentBlockedByWall } = await vite.ssrLoadModule('/src/game/renderer/math.ts');
await vite.close();

const piece = { id: 'post', kind: 'wall', x: 10, y: 5, w: 1, h: 1 };
const span = [{ x: 10, y: 5 }, { x: 30, y: 5 }, { x: 30, y: 6 }, { x: 10, y: 6 }];

test('scope and fog use the full shadow beyond its owner and invalidate on same-count replacement', () => {
  const walls = new FogWalls();
  const snap = { mapId: 1, obstacles: [{ ...piece, visionPoints: span }, { ...piece, visionPoints: [] }] };
  assert.equal(walls.sync(snap), true);
  assert.equal(walls.list.length, 1);
  assert.equal(walls.list[0].w, 20);
  assert.equal(clientSegmentBlockedByWall(snap.obstacles, 29, 3, 29, 9), true);
  assert.equal(clientSegmentBlockedByWall(walls.list, 29, 3, 29, 9), true);
  assert.equal(walls.sync(snap), false);
  snap.obstacles = [piece, { ...piece, x: 28, visionPoints: [] }];
  assert.equal(walls.sync(snap), true);
  assert.equal(clientSegmentBlockedByWall(walls.list, 28.5, 3, 28.5, 9), false);
});

test('stationary viewer sees opaque door updates and transparent gates remain clear', () => {
  const walls = new FogWalls();
  const door = { ...piece, deviceKind: 'door_blast', open: false };
  const snap = { mapId: 1, doors: [door] };
  assert.equal(walls.sync(snap), true);
  assert.equal(clientSegmentBlockedByWall(walls.list, 10.5, 3, 10.5, 9), true);
  assert.equal(walls.sync({ ...snap, doors: [{ ...door }] }), false);
  door.open = true;
  assert.equal(walls.sync(snap), true);
  assert.equal(walls.list.length, 0);
  for (const deviceKind of ['door_glass', 'door_iron']) {
    walls.sync({ ...snap, doors: [{ ...door, deviceKind, open: false }] });
    assert.equal(walls.list.length, 0);
  }
});

test('cross-seam rock pieces erase only their own shadows and reuse one buffer', () => {
  const calls = [];
  const makeContext = name => ({
    canvas: { width: 1, height: 1 },
    save() {}, restore() {}, translate() {}, closePath() {}, stroke() {},
    beginPath() { this.rects = []; }, moveTo() {}, lineTo() {},
    rect(x, y) { this.rects.push([x, y]); },
    clearRect() { calls.push('clear'); },
    drawImage() { calls.push('composite'); },
    fill() { calls.push([name, this.globalCompositeOperation, this.rects]); },
  });
  const ctx = makeContext('fog');
  const layer = makeContext('rock');
  const original = globalThis.document;
  let created = 0;
  globalThis.document = {
    createElement() { created++; return { getContext: () => layer }; },
  };
  try {
    const a = { ...piece, shadowGroup: 'west', x: 40, y: 0, w: 4, h: 3 };
    const walls = [a, { ...a, y: 87 }, { ...a, x: 49, shadowGroup: 'east' },
      { ...piece, x: 42, kind: 'door_closed' }];
    drawWallShadows(ctx, walls, 45, 7, 384, 10);
    assert.deepEqual(calls, [
      ['fog', 'source-over', []],
      'clear', ['rock', 'source-over', []],
      ['rock', 'destination-out', [[-50, -70], [-50, -100]]], 'composite',
      'clear', ['rock', 'source-over', []],
      ['rock', 'destination-out', [[40, -70]]], 'composite',
    ]);
    calls.length = 0;
    drawWallShadows(ctx, [a], 45, 7, 256, 12);
    assert.equal(created, 1);
    assert.equal(layer.canvas.width, 256);
    assert.equal(calls.filter(c => c === 'composite').length, 1);
  } finally {
    if (original === undefined) delete globalThis.document;
    else globalThis.document = original;
  }
});

test('one nonzero fill, with every outer shadow chord outside the mask even at close range', () => {
  const paths = [];
  let fills = 0;
  const ctx = {
    save() {}, restore() {}, translate() {}, closePath() {},
    beginPath() { paths.length = 0; },
    moveTo(x, y) { paths.push([[x, y]]); },
    lineTo(x, y) { paths.at(-1).push([x, y]); },
    fill(rule) { assert.equal(rule, 'nonzero'); fills++; },
  };
  drawWallShadows(ctx, [{ ...piece, w: 20, points: span }, { ...piece, x: 30 }], 20, 4.5, 384, 12);
  assert.equal(fills, 1);
  assert.ok(paths.length >= 4);
  for (const path of paths) {
    const [[ax, ay], [bx, by]] = path;
    assert.ok(ax * by - ay * bx > 0);
    for (let i = 3; i < path.length; i++) {
      const [x, y] = path[i - 1], [u, v] = path[i];
      const dx = u - x, dy = v - y;
      const t = Math.max(0, Math.min(1, -(x * dx + y * dy) / (dx * dx + dy * dy)));
      assert.ok(Math.hypot(x + t * dx, y + t * dy) > 192 * Math.SQRT2);
    }
  }
});

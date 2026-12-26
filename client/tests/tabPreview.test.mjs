import assert from 'node:assert/strict';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  configFile: false,
  server: { middlewareMode: true, watch: null, hmr: false, ws: false },
  optimizeDeps: { noDiscovery: true },
});
const { useInventory } = await vite.ssrLoadModule('/src/tab-preview/inventory.ts');
await vite.close();

function inventory(t) {
  t.mock.method(globalThis, 'setTimeout', () => 0);
  return useInventory();
}

test('preview merges compatible stacks in a full pack and asks before replacing a different item', t => {
  const kit = inventory(t);
  kit.confirm();
  assert.equal(kit.bag[5].name, '急救箱');
  kit.confirm();
  assert.equal(kit.count('手枪子弹'), 36);
  kit.confirm();
  assert.equal(kit.replacing, -1);
  kit.pickSlot(0);
  assert.equal(kit.bag[0].name, '面包');
  kit.cancelExchange();
  assert.equal(kit.ground[0].name, '战术匕首');
  kit.confirm();
  kit.pickSlot(1);
  kit.confirm();
  assert.equal(kit.bag[1].name, '战术匕首');
  assert.equal(kit.ground[0].name, '矿泉水');
});

test('items sharing artwork stay distinct after crafting, dropping and picking up', t => {
  const kit = inventory(t);
  kit.buy(1);
  assert.equal(kit.craftHint, '');
  kit.craft();
  kit.drop(5);
  kit.pickup(0);
  assert.equal(kit.count('面包'), 2);
  assert.equal(kit.count('咖喱面包'), 1);
  assert.equal(kit.count('咖喱'), 0);
  kit.reset();
  assert.equal(kit.vitals.cash, 320);
  assert.equal(kit.bag[5], null);
});

test('unavailable actions cannot spend resources or discard equipment', t => {
  const kit = inventory(t);
  kit.pickup(0);
  kit.buy(1);
  kit.unequip('身体');
  assert.equal(kit.vitals.cash, 320);
  assert.equal(kit.gear.身体.name, '防弹背心');
  kit.use(0);
  kit.use(0);
  assert.equal(kit.vitals.hp, 400);
  assert.equal(kit.count('面包'), 2);
  assert.equal(kit.spendPoint(), true);
  assert.equal(kit.spendPoint(), true);
  assert.equal(kit.spendPoint(), false);
});

test('the preview supplies more than twelve nearby drops and pages over them', t => {
  const kit = inventory(t);
  assert.equal(kit.ground.length, 15);
  kit.pickup(12);
  assert.equal(kit.ground.length, 14);
  assert.equal(kit.bag[5].name, '左轮手枪');
  assert.equal(kit.ground[11].name, '武士刀');
});

test('click-use consumes supplies, loads ammunition and equips weapons', t => {
  const kit = inventory(t);
  kit.use(0);
  assert.equal(kit.vitals.hp, 400);
  assert.equal(kit.count('面包'), 2);
  const ammoBefore = kit.vitals.ammo;
  kit.use(4);
  assert.equal(kit.vitals.ammo, ammoBefore + 24);
  assert.equal(kit.bag[4], null);
  kit.pickup(2);
  kit.equipFromBag(4, '主手');
  assert.equal(kit.gear.主手.name, '战术匕首');
  assert.equal(kit.bag[4].name, '武士刀');
});

test('craft cells accept individual items, quick recipes fill the pool and crafted output consumes materials', t => {
  const kit = inventory(t);
  assert.equal(kit.addToCraft(0, 0), true);
  assert.equal(kit.count('面包'), 2);
  assert.match(kit.recipeHint, /咖喱 ×1/);
  kit.buy(1);
  assert.equal(kit.addToCraft(5, 1), true);
  assert.equal(kit.recipeHint, '');
  assert.equal(kit.craftFromPool(), true);
  assert.equal(kit.count('咖喱面包'), 1);
  assert.equal(kit.poolCount('面包'), 0);
  assert.equal(kit.poolCount('咖喱'), 0);
  assert.equal(kit.craftFromPool(), false);
  kit.reset();
  kit.buy(1);
  assert.equal(kit.quickRecipe(), true);
  assert.equal(kit.poolCount('面包'), 1);
  assert.equal(kit.poolCount('咖喱'), 1);
  assert.equal(kit.craftFromPool(), true);
  assert.equal(kit.count('咖喱面包'), 1);
});

test('craft ingredients can return to the bag or be dropped onto the field', t => {
  const kit = inventory(t);
  kit.addToCraft(0, 3);
  assert.equal(kit.returnCraftToBag(3), true);
  assert.equal(kit.count('面包'), 3);
  kit.addToCraft(0, 4);
  const groundBefore = kit.ground.length;
  kit.dropCraft(4);
  assert.equal(kit.ground.length, groundBefore + 1);
  assert.equal(kit.ground[0].name, '面包');
  assert.equal(kit.poolCount('面包'), 0);
});

test('extra craft materials keep the output disabled until the grid matches the recipe', t => {
  const kit = inventory(t);
  kit.buy(1);
  kit.addToCraft(0, 0);
  kit.addToCraft(5, 1);
  kit.addToCraft(3, 2);
  assert.match(kit.recipeHint, /配方不匹配/);
  assert.equal(kit.craftFromPool(), false);
  assert.equal(kit.poolCount('手榴弹'), 1);
  assert.equal(kit.returnCraftToBag(2), true);
  assert.match(kit.recipeHint, /背包已满/);
  kit.drop(5);
  assert.equal(kit.recipeHint, '');
  assert.equal(kit.craftFromPool(), true);
});

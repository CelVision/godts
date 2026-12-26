import { computed, reactive, ref } from 'vue';

// The preview intentionally has no game client, socket or persistent player state.
export const tabs = [
  { name: '整备', icon: 'bag' }, { name: '合成', icon: 'link' }, { name: '技能', icon: 'star' },
  { name: '商店', icon: 'store' }, { name: '队伍', icon: 'team' }, { name: '地图', icon: 'map' },
] as const;
export type Tab = typeof tabs[number]['name'];
export const slots = ['头部', '身体', '腕部', '饰品', '足部', '主手', '副手'] as const;
export type Slot = typeof slots[number];
export type Item = {
  name: string;
  art: string;
  stat: string;
  count: number;
  kind: '补给' | '弹药' | '武器' | '防具' | '饰品' | '投掷';
  slot?: Slot;
  hp?: number;
  sp?: number;
  distance?: number;
};
export const art = (item: Item) => '/assets/items/' + item.art + '.png';
export const player = { name: '常磐参战者', avatar: '/img/m_5.gif' };
export const maps = [
  { name: '守矢神社', cell: 'G-1', weather: '晴朗', description: '神社与林地相连，通道开阔，适合快速转移。' },
  { name: 'SCP研究设施', cell: 'J-2', weather: '暴雨', description: '封闭研究区内道路狭窄，注意室内交战和视野遮挡。' },
];
export const supplies: Item[] = [
  { name: '急救箱', art: 'item_heal', stat: '生命 +200', kind: '补给', hp: 200, count: 1, distance: 0.8 },
  { name: '手枪子弹', art: 'item_ammo', stat: '手枪用弹药', kind: '弹药', count: 12, distance: 1.4 },
  { name: '战术匕首', art: 'wep_wc_flat', stat: '攻击 +32', kind: '武器', slot: '主手', count: 1, distance: 2.1 },
  { name: '矿泉水', art: 'item_water', stat: '体力 +140', kind: '补给', sp: 140, count: 2, distance: 2.5 },
  { name: '面包', art: 'item_bread', stat: '生命 +120', kind: '补给', hp: 120, count: 1, distance: 2.9 },
  { name: '咖喱', art: 'item_can', stat: '生命 +20', kind: '补给', hp: 20, count: 1, distance: 3.2 },
  { name: '桃子果酒', art: 'item_cordial', stat: '体力 +100', kind: '补给', sp: 100, count: 2, distance: 3.7 },
  { name: '手榴弹', art: 'wep_wc_lob', stat: '投掷武器', kind: '投掷', slot: '主手', count: 1, distance: 4.1 },
  { name: '防弹背心', art: 'item_armor', stat: '防御 +45', kind: '防具', slot: '身体', count: 1, distance: 4.6 },
  { name: '战术护腕', art: 'wep_wp_gauntlet', stat: '防御 +12', kind: '防具', slot: '腕部', count: 1, distance: 5.2 },
  { name: '水晶吊坠', art: 'item_accessory', stat: '防御 +8', kind: '饰品', slot: '饰品', count: 1, distance: 5.8 },
  { name: '武士刀', art: 'wep_wk_blade', stat: '攻击 +68', kind: '武器', slot: '主手', count: 1, distance: 6.3 },
  { name: '左轮手枪', art: 'wep_wg_semi', stat: '攻击 +42', kind: '武器', slot: '主手', count: 1, distance: 7.1 },
  { name: '桃子果酒', art: 'item_cordial', stat: '体力 +100', kind: '补给', sp: 100, count: 1, distance: 7.8 },
  { name: '手枪子弹', art: 'item_ammo', stat: '手枪用弹药', kind: '弹药', count: 18, distance: 8.4 },
];
export const ingredients: Item[] = [
  { name: '面包', art: 'item_bread', stat: '生命 +120', count: 1, kind: '补给', hp: 120 },
  { name: '咖喱', art: 'item_can', stat: '生命 +20', count: 1, kind: '补给', hp: 20 },
];
export const stock = [...ingredients, supplies[0], supplies[1]];
export const prices = [20, 10, 60, 30];
const carried: Item[] = [
  { ...ingredients[0], count: 3 },
  { name: '矿泉水', art: 'item_water', stat: '体力 +140', kind: '补给', sp: 140, count: 5 },
  { name: '桃子果酒', art: 'item_cordial', stat: '体力 +100', kind: '补给', sp: 100, count: 2 },
  { name: '手榴弹', art: 'wep_wc_lob', stat: '攻击 +65', kind: '投掷', slot: '主手', count: 2 },
  { ...supplies[1], count: 24 },
];
const worn: Record<Slot, Item | null> = {
  头部: null,
  身体: { name: '防弹背心', art: 'item_armor', stat: '防御 +45', kind: '防具', slot: '身体', count: 1 },
  腕部: { name: '战术护腕', art: 'wep_wp_gauntlet', stat: '防御 +12', kind: '防具', slot: '腕部', count: 1 },
  饰品: { name: '水晶吊坠', art: 'item_accessory', stat: '防御 +8', kind: '饰品', slot: '饰品', count: 1 },
  足部: null,
  主手: { name: '武士刀', art: 'wep_wk_blade', stat: '攻击 +68', kind: '武器', slot: '主手', count: 1 },
  副手: { name: '左轮手枪', art: 'wep_wg_semi', stat: '攻击 +42', kind: '武器', slot: '主手', count: 1 },
};
type Choice = { zone: '附近' | '背包'; index: number };
export function useInventory() {
  const ground = ref(structuredClone(supplies));
  const bag = ref<(Item | null)[]>([...structuredClone(carried), null]);
  const gear = reactive(structuredClone(worn));
  const vitals = reactive({ hp: 342, sp: 276, cash: 320, points: 2, ammo: 8 });
  const choice = ref<Choice>({ zone: '附近', index: 0 });
  const selected = computed(() => (choice.value.zone === '附近' ? ground.value : bag.value)[choice.value.index]);
  const replacing = ref<number | null>(null);
  const notice = ref('');
  const craftPool = reactive<(Item | null)[]>(Array.from({ length: 9 }, () => null));
  const dragging = ref<{ from: 'bag' | 'craft' | 'ground'; index: number } | null>(null);
  let timeout: number | undefined;
  function say(message: string) {
    notice.value = message;
    clearTimeout(timeout);
    timeout = setTimeout(() => { notice.value = ''; }, 2100);
  }
  function cancelExchange() {
    replacing.value = null;
  }
  function select(zone: Choice['zone'], index: number) {
    cancelExchange();
    choice.value = { zone, index };
  }
  function afterPickup(index: number, dest: number) {
    if (ground.value.length) select('附近', Math.min(index, ground.value.length - 1));
    else select('背包', dest);
  }
  function pickup(index: number, target?: number) {
    const incoming = ground.value[index];
    if (!incoming) return;
    const match = bag.value.findIndex(i => i?.name === incoming.name && !i.slot);
    const dest = target ?? (match >= 0 ? match : bag.value.indexOf(null));
    if (dest === -1) {
      select('附近', index);
      replacing.value = -1;
      say('背包已满，选一个格子替换');
      return;
    }
    const old = bag.value[dest];
    if (old && (old.name !== incoming.name || old.slot)) {
      if (replacing.value !== dest || choice.value.index !== index) {
        select('附近', index);
        replacing.value = dest;
        return;
      }
      ground.value[index] = { ...old, distance: 0.3 };
      bag.value[dest] = incoming;
      say('已替换，' + old.name + ' 留在地上');
    } else {
      bag.value[dest] = { ...incoming, count: incoming.count + (old?.count ?? 0) };
      ground.value.splice(index, 1);
      say('已拾取 ' + incoming.name + ' ×' + incoming.count);
    }
    afterPickup(index, dest);
  }
  function swap(from: number, to: number) {
    if (!bag.value[from] || from === to) return;
    [bag.value[from], bag.value[to]] = [bag.value[to], bag.value[from]];
    select('背包', to);
  }
  function drop(index: number) {
    const item = bag.value[index];
    if (!item) return;
    bag.value[index] = null;
    ground.value.unshift({ ...item, distance: 0.3 });
    select('附近', 0);
    say('已放下 ' + item.name);
  }
  function use(index: number) {
    const item = bag.value[index];
    if (!item) return;
    if (item.slot) {
      bag.value[index] = gear[item.slot];
      gear[item.slot] = item;
      say('已装备 ' + item.name);
    } else if (item.hp || item.sp) {
      const key = item.hp ? 'hp' : 'sp';
      const amount = Math.min(400 - vitals[key], item.hp ?? item.sp ?? 0);
      if (!amount) return say((item.hp ? '生命' : '体力') + '已满');
      vitals[key] += amount;
      if (--item.count === 0) bag.value[index] = null;
      say(item.name + ' · ' + (item.hp ? '生命' : '体力') + ' +' + amount);
    } else if (item.kind === '弹药') {
      vitals.ammo += item.count;
      say('已装填手枪弹药 +' + item.count);
      bag.value[index] = null;
    } else {
      return say('当前物品无法直接使用');
    }
    select('背包', index);
  }
  function unequip(slot: Slot) {
    const item = gear[slot];
    if (!item) return;
    const dest = bag.value.indexOf(null);
    if (dest < 0) return say('请先腾出一个背包格');
    bag.value[dest] = item;
    gear[slot] = null;
    select('背包', dest);
    say('已卸下 ' + item.name);
  }
  function switchHands() {
    [gear.主手, gear.副手] = [gear.副手, gear.主手];
  }
  function pickSlot(index: number) {
    if (replacing.value !== null) pickup(choice.value.index, index);
    else select('背包', index);
  }
  function confirm() {
    const { index, zone } = choice.value;
    if (zone === '背包') use(index);
    else if (replacing.value !== -1) pickup(index, replacing.value ?? undefined);
  }
  function spendPoint() {
    if (!vitals.points) return false;
    vitals.points--;
    return true;
  }
  function destination(name: string) {
    const idx = bag.value.findIndex(item => item?.name === name);
    return idx >= 0 ? idx : bag.value.indexOf(null);
  }
  function buy(i: number) {
    const item = stock[i];
    const dest = destination(item.name);
    if (dest < 0) return say('背包已满，请先腾出一个格子');
    if (vitals.cash < prices[i]) return;
    vitals.cash -= prices[i];
    bag.value[dest] = { ...item, count: (bag.value[dest]?.count ?? 0) + item.count };
    select('背包', dest);
    say('已购入 ' + item.name);
  }
  function count(name: string) { return bag.value.find(it => it?.name === name)?.count ?? 0; }
  function poolCount(name: string) { return craftPool.reduce((sum, it) => sum + (it?.name === name ? it.count : 0), 0); }
  function setDragging(from: 'bag' | 'craft' | 'ground', index: number) {
    dragging.value = { from, index };
  }
  function clearDragging() { dragging.value = null; }
  function addToCraft(index: number, target: number) {
    const item = bag.value[index];
    if (!item) return false;
    if (craftPool[target]) {
      say('合成格已占用，请先移动格内物品');
      return false;
    }
    craftPool[target] = { ...item, count: 1 };
    if (--item.count <= 0) bag.value[index] = null;
    say('已放入合成格 · ' + item.name);
    return true;
  }
  function moveCraft(from: number, to: number) {
    if (from === to || !craftPool[from]) return;
    [craftPool[from], craftPool[to]] = [craftPool[to], craftPool[from]];
  }
  function returnCraftToBag(slot: number, target?: number) {
    const item = craftPool[slot];
    if (!item) return false;
    const stack = target === undefined
      ? bag.value.findIndex(it => it?.name === item.name && !it.slot)
      : (bag.value[target]?.name === item.name && !bag.value[target]?.slot ? target : -1);
    const dest = stack >= 0 ? stack : target ?? bag.value.indexOf(null);
    if (dest < 0) {
      say('背包已满，无法取出合成材料');
      return false;
    }
    if (bag.value[dest] && bag.value[dest]?.name !== item.name) {
      say('目标背包格已占用');
      return false;
    }
    const existing = bag.value[dest];
    bag.value[dest] = existing ? { ...existing, count: existing.count + item.count } : { ...item };
    craftPool[slot] = null;
    say('已放回背包 · ' + item.name);
    return true;
  }
  function dropCraft(slot: number) {
    const item = craftPool[slot];
    if (!item) return;
    ground.value.unshift({ ...item, distance: 0.3 });
    craftPool[slot] = null;
    say('已丢弃 ' + item.name);
  }
  function equipFromBag(index: number, slot: Slot) {
    const item = bag.value[index];
    if (!item?.slot || (item.slot !== slot && !(item.slot === '主手' && (slot === '副手' || slot === '主手')))) {
      say('这个物品不适合该装备部位');
      return false;
    }
    const old = gear[slot];
    gear[slot] = item;
    bag.value[index] = old;
    select('背包', index);
    say('已装备 ' + item.name);
    return true;
  }
  function quickRecipe() {
    const needed = ingredients.map(it => ({ name: it.name, missing: Math.max(0, 1 - poolCount(it.name)) }))
      .filter(it => it.missing > 0);
    for (const it of needed) {
      if (count(it.name) < it.missing) {
        say('背包缺少 ' + it.name);
        return false;
      }
    }
    const empty = craftPool.map((it, i) => it ? -1 : i).filter(i => i >= 0);
    if (empty.length < needed.reduce((sum, it) => sum + it.missing, 0)) {
      say('合成格没有空位');
      return false;
    }
    for (const it of needed) {
      const source = bag.value.findIndex(entry => entry?.name === it.name && !entry.slot);
      const target = empty.shift();
      if (source >= 0 && target !== undefined) addToCraft(source, target);
    }
    say('配方材料已放入合成格');
    return true;
  }
  const recipeHint = computed(() => {
    const unexpected = craftPool.find(item => item && !ingredients.some(recipeItem => recipeItem.name === item.name));
    if (unexpected) return '配方不匹配，请移走 ' + unexpected.name;
    const excess = ingredients.find(it => poolCount(it.name) > 1);
    if (excess) return '配方只需要 ' + excess.name + ' ×1';
    const missing = ingredients.find(it => poolCount(it.name) < 1);
    if (missing) return '还需要 ' + missing.name + ' ×1';
    const outputReady = bag.value.some(it => it?.name === '咖喱面包');
    return !outputReady && !bag.value.some(it => !it) ? '背包已满，请先整理物品' : '';
  });
  function craftFromPool() {
    if (recipeHint.value) {
      say(recipeHint.value);
      return false;
    }
    const existingOutput = bag.value.findIndex(it => it?.name === '咖喱面包');
    const dest = existingOutput >= 0 ? existingOutput : bag.value.indexOf(null);
    if (dest < 0) {
      say('背包已满，请先整理物品');
      return false;
    }
    for (const recipeItem of ingredients) {
      let remaining = 1;
      for (let i = 0; i < craftPool.length && remaining > 0; i++) {
        const item = craftPool[i];
        if (item?.name !== recipeItem.name) continue;
        const used = Math.min(item.count, remaining);
        item.count -= used;
        remaining -= used;
        if (item.count <= 0) craftPool[i] = null;
      }
    }
    const output = bag.value[dest];
    bag.value[dest] = {
      name: '咖喱面包', art: 'item_bread', stat: '生命 +140', hp: 140, kind: '补给',
      count: (output?.count ?? 0) + 1,
    };
    select('背包', dest);
    say('合成成功 · 咖喱面包');
    return true;
  }
  const craftHint = computed(() => {
    const missing = ingredients.find(it => !count(it.name));
    if (missing) return '缺少' + missing.name + '，可在商店购买。';
    if (destination('咖喱面包') < 0 && !ingredients.some(it => count(it.name) === 1)) return '背包已满，请先腾出一个格子。';
    return '';
  });
  function craft() {
    if (craftHint.value) return;
    for (const it of ingredients) {
      const i = destination(it.name);
      if (--bag.value[i]!.count === 0) bag.value[i] = null;
    }
    const dest = destination('咖喱面包');
    bag.value[dest] = { name: '咖喱面包', art: 'item_bread', stat: '生命 +140', hp: 140,
      kind: '补给', count: count('咖喱面包') + 1 };
    select('背包', dest);
    say('合成成功 · 咖喱面包');
  }
  function reset() {
    ground.value = structuredClone(supplies);
    bag.value = [...structuredClone(carried), null];
    Object.assign(gear, structuredClone(worn));
    Object.assign(vitals, { hp: 342, sp: 276, cash: 320, points: 2, ammo: 8 });
    craftPool.fill(null);
    dragging.value = null;
    select('附近', 0);
    say('已恢复示例物资和属性');
  }
  return reactive({ ground, bag, gear, vitals, selected, choice, replacing, notice, craftPool, dragging, recipeHint,
    say, select, pickup, swap, drop, use, unequip, switchHands, pickSlot, confirm, cancelExchange, spendPoint, buy, count,
    poolCount, setDragging, clearDragging, addToCraft, moveCraft, returnCraftToBag, dropCraft, equipFromBag,
    quickRecipe, craftFromPool, craftHint, craft, reset });
}
export type Inventory = ReturnType<typeof useInventory>;

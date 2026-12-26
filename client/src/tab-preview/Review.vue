<template>
  <div v-if="mode==='layout'" class="tools popup" role="dialog" aria-label="预览设置">
    <header><Icon name="frame"/>调整预览<button aria-label="关闭调整" @click="close"><Icon name="cross"/></button></header>
    <label>单侧宽度 <b>{{ layout.width }}%</b>
      <input v-model.number="layout.width" type="range" min="22" max="32" step="1" aria-label="单侧宽度">
    </label>
    <label>面板不透明度 <b>{{ layout.opacity }}%</b>
      <input v-model.number="layout.opacity" type="range" min="42" max="96" step="1" aria-label="面板不透明度">
    </label>
    <div class="scenes">
      <button v-for="(m,i) in maps" :key="i" :aria-pressed="layout.scene===i" @click="layout.scene=i">{{ m.name }}</button>
    </div>
    <small>此页使用示例数据。按 Tab 对比两种界面，WASD 移动，按 B 点选批注。</small>
    <div class="buttons"><button class="ghost" @click="restore">重置演示</button><button class="primary" @click="close">完成</button></div>
  </div>
  <template v-if="mode==='mark'">
    <div class="veil" @click="mark" @contextmenu.prevent></div>
    <button v-for="entry in visible" :key="entry.id" class="pin" :style="position(entry)"
      :title="entry.text" @click="edit(entry)">{{ ordinal(entry) }}</button>
    <div class="toolbar tools">
      <span><Icon name="pin" :size="16"/>点选位置批注</span>
      <button v-if="count" @click="mode='list'">全部 {{ count }}</button>
      <button @click="close">完成</button>
    </div>
  </template>
  <template v-if="mode==='write' && draft">
    <div class="veil pen" @click="cancel"></div>
    <span class="pin" :style="position(draft)">{{ draft.id ? ordinal(draft) : count+1 }}</span>
    <form class="tools popup editor" :class="{ lower:point(draft).y<innerH/2 }" @submit.prevent="save">
      <header><Icon name="pin"/> {{ draft.area }} <button type="button" aria-label="取消批注" @click="cancel"><Icon name="cross"/></button></header>
      <textarea ref="textarea" v-model="draft.text" placeholder="写下这里想改的地方…" aria-label="批注内容" maxlength="800"
        @keydown.ctrl.enter.prevent="save"></textarea>
      <small>{{ draft.tab }} · {{ maps[draft.scene].name }} · 仅保存在此浏览器</small>
      <div class="buttons">
        <button v-if="draft.id" type="button" class="ghost" @click="remove(draft)">删除</button>
        <button type="button" class="ghost" @click="cancel">取消</button>
        <button class="primary" :disabled="!draft.text.trim()">保存批注</button>
      </div>
    </form>
  </template>
  <div v-if="mode==='list'" class="tools popup collection" role="dialog" aria-label="全部批注">
    <header><Icon name="pin"/>全部批注 · {{ count }}<button aria-label="退出批注" @click="close"><Icon name="cross"/></button></header>
    <div class="entries">
      <button v-for="entry in notes" :key="entry.id" @click="edit(entry)">
        <small>{{ ordinal(entry) }} · {{ entry.tab }} / {{ entry.area }} · {{ maps[entry.scene].name }}</small>
        <span>{{ entry.text }}</span>
      </button>
    </div>
    <small>{{ feedback || '点一条批注定位或编辑。复制后可粘贴到对话中。' }}</small>
    <textarea v-if="manual" :value="report" aria-label="批注汇总" readonly @focus="($event.target as HTMLTextAreaElement).select()"></textarea>
    <div class="buttons">
      <button class="ghost" @click="mode='mark'">继续标注</button>
      <button class="primary" @click="copy">复制全部</button>
    </div>
  </div>
  <output v-if="storageError" class="storage-error">浏览器未能保存批注，请在离开前复制。</output>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from 'vue';
import Icon from '../components/neo/FieldIcon.vue';
import { maps, type Tab } from './inventory';
type Layout = { width: number; opacity: number; scene: number };
type Page = Tab | '人物属性';
type Note = Layout & { id: number; area: string; tab: Page; text: string; x: number; y: number; size: string;
  localX?:number; localY?:number };
const props = defineProps<{ tab: Page }>();
const layout = defineModel<Layout>({ required:true });
const emit = defineEmits<{ reset: []; visit: [page: Page] }>();
const storageKey = 'neo.tab-preview.notes.v1';
const mode = ref<'layout'|'mark'|'write'|'list'|null>(null);
const active = computed(() => mode.value!==null);
const blocking = computed(() => active.value && mode.value!=='mark');
const notes = ref<Note[]>([]);
const draft = ref<Note | null>(null);
const textarea = ref<HTMLTextAreaElement>();
const manual = ref(false), storageError = ref(false), feedback = ref('');
try {
  const data: Note[] = JSON.parse(localStorage.getItem(storageKey) || '[]');
  if (Array.isArray(data)) notes.value=data.filter(n=>n && typeof n.text==='string' && maps[n.scene] && Number.isFinite(n.x) && Number.isFinite(n.y));
} catch { storageError.value=true; }
const count = computed(() => notes.value.length);
const visible = computed(() => notes.value.filter(it => it.tab === props.tab && it.scene===layout.value.scene));
function ordinal(note: Note) { return notes.value.findIndex(n => n.id===note.id)+1; }
const innerH = ref(innerHeight), innerW = ref(innerWidth);
function resize() { innerH.value=innerHeight; innerW.value=innerWidth; }
function region(n: Note) {
  return Array.from(document.querySelectorAll<HTMLElement>('[data-note]'))
    .find(el => el.dataset.note===n.area && el.offsetWidth > 0);
}
// Use a point inside the original section when the viewport or the panel width changes.
function point(n: Note) {
  const w=innerW.value, h=innerH.value;
  const rect = region(n)?.getBoundingClientRect();
  if (rect && n.localX!==undefined && n.localY!==undefined) {
    return { x:rect.left+rect.width*n.localX, y:rect.top+rect.height*n.localY };
  }
  return { x:n.x*w, y:n.y*h };
}
function position(n: Note) {
  const { x,y }=point(n);
  return { left: 'clamp(1rem,'+x+'px,100% - 1rem)', top: 'clamp(1.8rem,'+y+'px,100% - .3rem)' };
}
function adjust() { mode.value='layout'; }
function annotate() { feedback.value=''; manual.value=false; mode.value='mark'; }
function close() { mode.value=null; draft.value=null; }
function restore() {
  layout.value = { width:26, opacity:66, scene:0 };
  emit('reset');
  close();
}
function mark(e: MouseEvent) {
  if (e.button!==0) return;
  const { clientX:x, clientY:y } = e;
  const target = document.elementsFromPoint(x,y).find(n => n.hasAttribute('data-note'));
  const area = target?.getAttribute('data-note') ?? '中央战场';
  const rect = target?.getBoundingClientRect();
  edit({ ...layout.value, area, id:0, text:'', tab:props.tab,
    localX:rect ? (x-rect.left)/rect.width : undefined, localY:rect ? (y-rect.top)/rect.height : undefined,
    x:x/innerWidth, y:y/innerHeight, size:innerWidth+'×'+innerHeight });
}
async function edit(note: Note) {
  if (note.id) {
    layout.value={ width:note.width, opacity:note.opacity, scene:note.scene };
    emit('visit', note.tab);
    await nextTick();
    region(note)?.scrollIntoView({ block:'nearest', behavior:'instant' });
  }
  draft.value={...note};
  mode.value='write';
  await nextTick();
  textarea.value?.focus();
}
function persist() {
  try { localStorage.setItem(storageKey, JSON.stringify(notes.value)); storageError.value=false; }
  catch { storageError.value=true; }
  cancel();
}
function save() {
  const note = draft.value;
  if (!note?.text.trim()) return;
  note.text=note.text.trim();
  if (note.id) notes.value[ordinal(note)-1]=note;
  else notes.value.push({ ...note, id:Date.now() });
  persist();
}
function remove(note: Note) { notes.value=notes.value.filter(entry=>entry.id!==note.id); persist(); }
function cancel() { draft.value=null; annotate(); }
const report = computed(() => '战术整备 · Tab 预览批注\n' + notes.value.map((n,i) =>
  (i+1) + '. ' + [n.tab,n.area,maps[n.scene].name].join(' / ') + '（' + n.size + '，位置 ' + Math.round(n.x*100) +
  '% × ' + Math.round(n.y*100) + '%，侧栏 ' + n.width + '%，不透明度 ' + n.opacity + '%）\n' + n.text
).join('\n\n'));
async function copy() {
  try { await navigator.clipboard.writeText(report.value); feedback.value='已复制，可直接粘贴到对话中。'; }
  catch { manual.value=true; feedback.value='请选中下方文字复制。'; }
}
function escape(e: KeyboardEvent) {
  if (!active.value || e.key!=='Escape' || e.isComposing) return;
  e.stopImmediatePropagation();
  e.preventDefault();
  if (mode.value==='write' || mode.value==='list') cancel();
  else close();
}
window.addEventListener('keydown',escape,true);
window.addEventListener('resize',resize);
onBeforeUnmount(() => {
  window.removeEventListener('keydown',escape,true);
  window.removeEventListener('resize',resize);
});
defineExpose({ active, blocking, count, adjust, annotate });
</script>

<style scoped>
.tools { position:absolute; left:50%; top:1.5rem; transform:translateX(-50%); z-index:8; background:#0b1c20f7; border:1px solid #d3b77b89; box-shadow:0 .6rem 3rem #03101069; border-radius:4px; }
.popup { width:min(22rem,92vw); display:grid; gap:1.1rem; padding:1.1rem; max-height:90%; overflow:auto; }
.popup header, .toolbar, .toolbar span { display:flex; align-items:center; gap:.55rem; color:var(--gold); }
.popup header { font-size:1.1rem; font-weight:600; }
.popup header button { margin-left:auto; }
label { display:grid; grid-template-columns:1fr auto; align-items:center; gap:.4rem; font-size:.97rem; }
label b { font-family:var(--num); color:var(--gold); }
input { grid-column:1/-1; accent-color:var(--gold); width:100%; }
.scenes { display:flex; border:1px solid var(--line); }
.scenes button { flex:1; padding:.42rem .2rem; font-size:.93rem; }
.scenes button[aria-pressed=true] { background: #f3cc7a21; color:var(--gold); }
.veil { position:absolute; inset:0; z-index:5; cursor:crosshair; touch-action:none; }
.pen { cursor:default; }
.pin { position:absolute; transform:translate(-50%,-95%); border-radius:50% 50% 50% 0; display:grid; place-items:center; background:#fbd48e; color:#271a09; width:1.8rem; height:1.8rem; font: bold .9rem var(--num); border:2px solid #15211f; z-index:7; box-shadow:0 1px 8px #000a; }
.pin:hover { background-color:var(--paper); color:#221509; }
.toolbar { padding:.44rem .63rem; font-size:.89rem; white-space:nowrap; }
.toolbar button { padding:.28rem .48rem; border-left:1px solid var(--line); color:var(--paper); }
.lower { top:auto; bottom:1.5rem; }
textarea { resize:vertical; width:100%; min-height:6rem; padding:.7rem; background:#081115; border:1px solid var(--line); user-select:text; outline-color:var(--gold); }
.collection { max-height:85%; grid-template-rows:auto minmax(5rem,1fr) auto auto; }
.entries { overflow:auto; }
.entries button { display:grid; justify-content:stretch; padding:.7rem .2rem; border-top:1px solid var(--line); text-align:left; width:100%; }
.entries span { white-space:pre-line; overflow-wrap:anywhere; }
.storage-error { position:absolute; left:50%; bottom:0; z-index:9; background:#462324; padding:.5rem; transform:translateX(-50%); }
</style>

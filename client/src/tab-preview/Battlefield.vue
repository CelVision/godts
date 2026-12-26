<template>
  <section class="battlefield" data-note="中央战场" aria-label="模拟战场，可用 WASD 移动" :class="{ lab: scene }"
    @dragover.prevent @drop.prevent="emit('drop-item')">
    <div class="world" :style="{ transform: 'translate(' + -x + 'em,' + -y + 'em)' }">
      <div class="ground"></div>
      <template v-if="!scene">
        <img class="mosaic" src="/assets/tiles/scenery_m15_wind_swirl_mosaic.png" alt="">
        <template v-for="(p, i) in woods" :key="i">
          <img class="prop" :src="'/assets/props/prop_m15_' + p[3] + '.png'" alt=""
            :style="at(p[0], p[1], p[2], i * 121)">
        </template>
        <template v-for="(p,i) in corners" :key="i">
          <img class="prop" src="/assets/props/prop_m15_stone_lantern_cool.png" alt="" :style="at(...p, 2.6)">
          <i class="lantern" :style="at(...p, 4)"></i>
        </template>
      </template>
      <template v-else>
        <img class="mosaic" src="/assets/tiles/floor_m32_control_octagon.png" alt="">
        <img class="prop" src="/assets/props/prop_m32_hazard_ring_decal.png" alt="" :style="at(0,0,8)">
        <img class="prop" src="/assets/props/prop_m32_control_desk_console.png" alt="" :style="at(.8,6.6,6.8)">
        <img class="prop" src="/assets/props/prop_m32_lab_monitor_table.png" alt="" :style="at(-2,-7.2,4.5,180)">
        <template v-for="(p,i) in corners" :key="i">
          <img class="prop" src="/assets/props/prop_m32_cover_pillar.png" alt="" :style="at(...p, 3.6)">
          <img class="prop" src="/assets/props/wall_m32_scp_containment_wall.png" alt="" :style="at(p[0]*1.68,p[1],8)">
          <img class="prop" src="/assets/props/prop_m32_drain_grate_strip.png" alt="" :style="at(p[0]*.8,p[1]*.37,3,90)">
        </template>
      </template>
      <div class="patrol"><div class="actor foe"><img :src="'/img/m_19.gif'" alt="对手"><i></i></div></div>
      <div v-for="(item,i) of nearby.slice(0,6)" :key="item.art+i" class="pickup"
        :class="{ focus: active === i }" :style="at(...drops[i],1.04)">
        <img :src="art(item)" :alt="item.name">
      </div>
    </div>
    <div class="light"></div>
    <div class="actor self">
      <b :style="{ transform: 'rotate(' + heading + 'deg)' }"></b>
      <img :src="player.avatar" :alt="player.name">
      <i :style="{ '--hp': hp / 4 + '%' }"></i>
      <span>{{ player.name }}</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue';
import { art, player, type Item } from './inventory';
const props = defineProps<{ scene: number; hp: number; nearby: Item[]; active: number; paused: boolean }>();
const emit = defineEmits<{ 'drop-item': [] }>();
const corners: [number, number][] = [[-8.5,-8.5],[8.5,-8.5],[-8.5,8.5],[8.5,8.5]];
const drops: [number, number][] = [[-1.85,.9],[1.75,1.45],[2.25,-1.7],[-3.4,-1.2],[0,3.7],[-2,3.2]];
const woods: [number, number, number, string][] = [];
for (const [x, y] of corners) {
  const sx = Math.sign(x), sy = Math.sign(y);
  woods.push([x*1.5,y*1.5,12,'cedar_canopy_decor_v3'],[x*1.85,y*.68,8.6,'cedar_canopy_decor_v2'],
    [x*1.19,y*.68,4.6,'mountain_cedar_bush_v3'],[sx*5.6,sy*11.5,5.5,'mountain_cedar_bush_v2'],
    [sx*7.6,sy*5.6,3.3,'mountain_cedar_bush'],[sx*11.9,y*1.07,6.4,'cedar_canopy_decor'],
    [sx*8.3,sy*13.7,7.8,'cedar_canopy_decor_v4']);
}
function at(cx: number, cy: number, size: number, degrees = 0) {
  return { left: cx + 'em', top: cy + 'em', width: size + 'em', transform: 'translate(-50%, -50%) rotate(' + degrees + 'deg)' };
}
const x = ref(0), y = ref(0), heading = ref(35);
const held = new Set<string>();
let last = 0, frame = 0;
function step(time: number) {
  const dx = +held.has('KeyD') - +held.has('KeyA');
  const dy = +held.has('KeyS') - +held.has('KeyW');
  const distance = Math.hypot(dx, dy);
  if (!distance) { frame = 0; return; }
  const delta = Math.min(60, time - last) * .003 / distance;
  last = time;
  x.value = Math.max(-6, Math.min(6, x.value + dx * delta));
  y.value = Math.max(-5, Math.min(5, y.value + dy * delta));
  heading.value = Math.atan2(dx,-dy)*180/Math.PI;
  frame = requestAnimationFrame(step);
}
function move(event: KeyboardEvent) {
  if (!['KeyW','KeyA','KeyS','KeyD'].includes(event.code)) return;
  if (event.type === 'keyup') { held.delete(event.code); return; }
  if (props.paused || event.metaKey || event.ctrlKey || event.altKey || event.target instanceof HTMLTextAreaElement) return;
  held.add(event.code);
  if (!frame) { last = performance.now(); frame = requestAnimationFrame(step); }
}
function stop() { held.clear(); cancelAnimationFrame(frame); frame = 0; }
function recenter() { stop(); x.value = y.value = 0; heading.value = 35; }
watch(() => props.scene, recenter);
watch(() => props.paused, stop);
window.addEventListener('keydown', move);
window.addEventListener('keyup', move);
window.addEventListener('blur', stop);
onBeforeUnmount(() => {
  stop();
  window.removeEventListener('keydown', move);
  window.removeEventListener('keyup', move);
  window.removeEventListener('blur', stop);
});
defineExpose({ recenter });
</script>

<style scoped>
.battlefield { position: absolute; inset: 0; font-size: clamp(21px, 3.79vmin, 64px); overflow: hidden; background: #1a2627; }
.world, .world > *, .actor, .light { position: absolute; }
.world, .actor { left: 50%; top: 50%; }
.ground { inset: -50em; background: url(/assets/tiles/m15_ground_base.png) center / 90em repeat; }
.ground::after { content: ''; position: absolute; inset: 0; background: url(/assets/tiles/m15_mountain_cedar_moss.png) center / 13em; mix-blend-mode: overlay; opacity: .29; }
.mosaic { width: 14.8em; transform: translate(-50%,-50%); filter: drop-shadow(.06em .12em .09em #0d1919ac); }
.lab .ground { background: url(/assets/terrains/m32_scp_sterile_corridor.png) center / 11em; }
.lab .ground::after { display: none; }
.lab .mosaic { width: 18.6em; }
.prop { filter: drop-shadow(.22em .28em .17em #0a0e12ad); }
.lantern { aspect-ratio: 1; background: radial-gradient(circle,#ffebaa 0%,#ffc1568a 9%,#ffb43e30 30%,transparent 69%); mix-blend-mode: screen; }
.light { inset: 0; background: radial-gradient(circle at center,#fff1cc08 0%,#121e230e 22%,#07141f45 74%,#03131c91), linear-gradient(115deg,#071e1a24,transparent 46%,#101c252b); }
.lab .light { background: radial-gradient(circle at center,#e5f7ff18,#081e3650 31%,#040d1c75 78%); }
.actor { width: 1.45em; aspect-ratio: 1; transform: translate(-50%,-50%); border-radius: 50%; box-shadow: 0 .08em .15em #000b,0 0 0 2px #203438,0 0 0 .12em #68e6c9; }
.actor img { width: 100%; height: 100%; object-fit: cover; border-radius: inherit; display: block; }
.actor b { position: absolute; inset: -.39em; }
.actor b::before { content: ''; position: absolute; left: 50%; top: -.21em; width: .43em; height: .37em; transform: translateX(-50%); background: #83ffdf; clip-path: polygon(50% 0,100% 100%,50% 75%,0 100%); }
.actor i { position: absolute; bottom: calc(100% + .54em); left: -12%; width: 124%; height: max(4px,.14em); background: linear-gradient(to right, #75f6be var(--hp),#1f2225 var(--hp)); box-shadow: 0 0 0 1px #051114; }
.actor span { position: absolute; bottom: calc(100% + 2.05em); left: 50%; transform: translateX(-50%); font: 650 1rem/1.3 var(--text); color: white; white-space: nowrap; text-shadow: 0 1px 3px #020503,1px 0 3px #020503,-1px 0 3px #020503; }
.patrol { left: 4.7em; top: -5.2em; animation: walk 12s ease-in-out infinite alternate; }
.foe { width: 1.22em; box-shadow: 0 0 0 2px #391617,0 0 0 .1em #ff786d; }
.foe i { bottom: calc(100% + .3em); background: linear-gradient(to right,#f97664 68%,#1f2429 68%); }
.pickup { opacity: .98; filter: drop-shadow(1px 3px 3px #031413); }
.pickup img { display: block; width: 100%; }
.focus::before { content: ''; position: absolute; inset: -15%; border: 2px solid #ffe0a2; mask: linear-gradient(90deg, black 19%, transparent 19% 81%, black 81%),linear-gradient(black 19%, transparent 19% 81%, black 81%); mask-composite: intersect; }
@keyframes walk { 50% { transform: translate(-1.7em,-.6em); } 100% { transform: translate(-7.5em,-2.4em); } }
@media (prefers-reduced-motion: reduce) { .patrol { animation: none; } }
</style>

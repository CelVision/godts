<template>
  <div class="settings-mix">
    <div v-for="(info, channel) in channels" :key="channel" class="settings-line" :class="{ master: channel === 'master' }">
      <span>{{ info[0] }}<small>{{ info[1] }}</small></span>
      <input type="range" :aria-label="info[0]" min="0" max="100" :value="level(channel)"
        :style="{ '--pct': level(channel) + '%' }" @input="adjust(channel, $event)" />
      <strong>{{ level(channel) }}%</strong>
      <button class="field-control" :aria-label="'试听' + info[0]" :title="audio.effectiveVolume(channel) ? '试听提示音' : '静音中'"
        @click="preview(channel)">
        <FieldIcon :name="audio.effectiveVolume(channel) ? 'sound' : 'mute'" />
      </button>
    </div>
  </div>
  <small v-if="notice" role="status">{{ notice }}</small>
  <button class="settings-line" role="switch" :aria-checked="state.muted" @click="audio.toggleMute(); notice = ''">
    全部静音<i></i>
  </button>
  <button class="settings-line" role="switch" :aria-checked="state.autoEvent" @click="audio.setAutoEvent(!state.autoEvent)">
    自动切换事件音乐<i></i>
  </button>
  <button class="settings-line" role="switch" :aria-checked="state.weatherAmbience" @click="audio.setWeatherAmbience(!state.weatherAmbience)">
    风雨环境音<i></i>
  </button>
  <div class="settings-line">
    <span class="truncate">{{ state.currentTrackName }}
      <small>{{ state.loadError ? '音乐加载失败' : state.autoplayBlocked ? '点击播放开启音乐' : state.bookReason }}</small>
    </span>
    <div class="settings-transport">
      <button class="field-control" :disabled="state.playlistLength < 2" @click="audio.prevTrack()">上一首</button>
      <button class="field-control" :disabled="!state.playlistLength" @click="audio.togglePlay()">{{ state.playing ? '暂停' : '播放' }}</button>
      <button class="field-control" :disabled="state.playlistLength < 2" @click="audio.nextTrack()">下一首</button>
    </div>
  </div>
</template>
<script setup lang="ts">
import { ref } from 'vue';
import type { GameAudioManager, SoundChannel } from '../../game/audio';
import FieldIcon from './FieldIcon.vue';

const props = defineProps<{ audio: GameAudioManager }>();
const state = props.audio.state;
const notice = ref('');
const channels = {
  master: ['主音量', '所有声音'], fx: ['战斗音效', '武器与战斗'],
  amb: ['环境音', '风雨与场景'], bgm: ['背景音乐', '探索与事件'],
};
function level(id: SoundChannel) { return id === 'master' ? state.volumePct : state.levels[id]; }
function adjust(id: SoundChannel, ev: Event) {
  notice.value = '';
  props.audio.setLevel(id, (ev.target as HTMLInputElement).valueAsNumber);
}
function preview(id: SoundChannel) {
  notice.value = props.audio.preview(id) ? '' :
    state.muted ? '当前已全部静音' : !props.audio.effectiveVolume(id) ? '当前音量为零' : '此浏览器无法试听';
}
function restore() {
  notice.value = '';
  props.audio.setLevel('master', 20);
  for (const id of ['fx', 'amb', 'bgm'] as const) props.audio.setLevel(id, 100);
  if (state.muted) props.audio.toggleMute();
  props.audio.setAutoEvent(true);
  props.audio.setWeatherAmbience(true);
}
defineExpose({ restore });
</script>

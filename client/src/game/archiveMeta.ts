import type { MatchNewsEntry } from './types';

export function endingModeLabel(endingType?: string): string {
  switch (endingType) {
    case 'end1_all_restricted':
      return '全部禁死';
    case 'end1_all_dead':
      return '全部阵亡';
    case 'end2_last_survivor':
      return '最后幸存';
    case 'end3_key_unlock':
      return '锁定解除';
    case 'end4_no_participants':
      return '无人参战';
    case 'end5_nuke_detonate':
      return '核爆全灭';
    case 'end6_gm_abort':
      return 'GM 中止';
    case 'end7_chaos_dissolve':
      return '幻境解离';
    case 'end8_poem_destruction':
      return '破灭之诗';
    default:
      return endingType || '本局结束';
  }
}

export function roomModeChineseLabel(mode?: string): string {
  if (mode === 'standard') return '大房间';
  if (mode === 'demo') return '练习房';
  return '快速模式';
}

export function titleRarityCssClass(rawCss?: string): string {
  const c = (rawCss || '').trim();
  if (!c) return 'tgrey';
  if (c === 'tgrey' || c === 'tlime' || c === 'tclan' || c === 'tmagenta' || c === 'torange' || c === 'minirainbow') {
    return c;
  }
  if (c === 'rainbow') return 'minirainbow';
  if (c === 'crimson' || c === 'red') return 'tmagenta';
  if (c === 'gold' || c === 'yellow' || c === 'orange') return 'torange';
  if (c === 'evergreen' || c === 'lime') return 'tlime';
  if (c === 'clan' || c === 'cyan') return 'tclan';
  return 'tgrey';
}

export function formatHMSDuration(sec?: number): string {
  const s = Math.max(0, Math.floor(sec ?? 0));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const rem = s % 60;
  return `${h}:${String(m).padStart(2, '0')}:${String(rem).padStart(2, '0')}`;
}

export function formatDateTimeReadable(iso?: string): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) {
    return iso.replace('T', ' ').slice(0, 19);
  }
  const yyyy = d.getFullYear();
  const mm = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const mi = String(d.getMinutes()).padStart(2, '0');
  const ss = String(d.getSeconds()).padStart(2, '0');
  return `${yyyy}-${mm}-${dd} ${hh}:${mi}:${ss}`;
}

export interface NewsDateGroup {
  dayLabel: string;
  items: MatchNewsEntry[];
}

const CN_WEEKDAYS = ['日', '一', '二', '三', '四', '五', '六'];

export function groupNewsEventsByDay(events: MatchNewsEntry[]): NewsDateGroup[] {
  const groups: NewsDateGroup[] = [];
  for (const ev of events) {
    const d = new Date((ev.timestamp || 0) * 1000);
    const label = Number.isNaN(d.getTime()) || ev.timestamp <= 0
      ? '本局记录'
      : `${d.getMonth() + 1}月${d.getDate()}日(星期${CN_WEEKDAYS[d.getDay()]})`;
    const last = groups[groups.length - 1];
    if (last && last.dayLabel === label) {
      last.items.push(ev);
    } else {
      groups.push({ dayLabel: label, items: [ev] });
    }
  }
  return groups;
}

export function formatNewsTimeHMS(unixSec?: number, elapsedSec?: number): string {
  if (unixSec && unixSec > 0) {
    const d = new Date(unixSec * 1000);
    if (!Number.isNaN(d.getTime())) {
      const hh = String(d.getHours()).padStart(2, '0');
      const mi = String(d.getMinutes()).padStart(2, '0');
      const ss = String(d.getSeconds()).padStart(2, '0');
      return `${hh}时${mi}分${ss}秒`;
    }
  }
  return formatHMSDuration(elapsedSec ?? 0);
}

export function newsKindColorClass(ev: MatchNewsEntry): string {
  switch (ev.kind) {
    case 'kill':
    case 'ending':
      return 'red';
    case 'area':
    case 'notice':
    case 'combat':
      return 'yellow';
    case 'item':
    case 'team':
      return 'lime';
    case 'entry':
      return 'evergreen';
    case 'lastword':
      return 'text-rose-300';
    case 'story':
      return 'clan';
    case 'chat':
      return 'text-slate-100';
    default:
      return 'linen';
  }
}

export function newsKindBadgeLabel(ev: MatchNewsEntry): string {
  const nt = (ev.newsType || '').trim();
  if (nt) {
    if (nt === 'itemmix' || nt === 'syncmix' || nt === 'overmix' || nt === 'mixfail') return '合成';
    if (nt === 'newwep' || nt === 'newwep2') return '改造';
    if (nt === 'present') return '礼盒';
    if (nt === 'corpseclear') return '清尸';
    if (nt === 'poison') return '投毒';
    if (nt === 'trap' || nt === 'trapmiss' || nt === 'trapdef') return '陷阱';
    if (nt === 'song') return '歌声';
    if (nt === 'damage') return '高伤';
    if (nt === 'evonpc') return '异变';
    if (nt === 'hack' || nt === 'hack2' || nt === 'csl_hack') return '解禁';
    if (nt === 'duel' || nt === 'duelkey') return '死斗';
    if (nt === 'combo' || nt === 'comboupdate') return '连斗';
    if (nt === 'wthchange' || nt === 'wthfail' || nt === 'csl_wthchange') return '天气';
    if (nt === 'newgame' || nt === 'newroomgame') return '开局';
    if (nt.startsWith('end') || nt === 'gameover' || nt === 'roomgameover') return '终局';
  }
  switch (ev.kind) {
    case 'entry':
      return '入场';
    case 'area':
      return '禁区';
    case 'kill':
      return '阵亡';
    case 'combat':
      return '激战';
    case 'team':
      return '组队';
    case 'item':
      return '道具';
    case 'story':
      return '剧情';
    case 'lastword':
      return '遗言';
    case 'chat':
      return '公聊';
    case 'notice':
      return '公告';
    case 'ending':
      return '终局';
    default:
      return '系统';
  }
}

export function newsDossierToneClass(ev: MatchNewsEntry): string {
  switch (ev.kind) {
    case 'kill':
    case 'ending':
    case 'lastword':
      return 'is-kill';
    case 'area':
    case 'combat':
    case 'notice':
      return 'is-area';
    case 'item':
      return 'is-item';
    case 'entry':
    case 'team':
      return 'is-entry';
    case 'story':
      return 'is-story';
    case 'chat':
      return 'is-chat';
    default:
      return 'is-sys';
  }
}

import type { RoomExtraHeadline, RoomSummary } from './types';

export type DossierArtTone = '' | 'red' | 'amb' | 'mute';
export type DossierStampTone =
  | 'preview'
  | 'brief'
  | 'extra'
  | 'urgent'
  | 'shock'
  | 'bombshell'
  | 'ended';

export interface DossierArtCell {
  ch: string;
  tone: DossierArtTone;
  skip?: boolean;
}

export interface DossierExtraReport {
  seedCode: string;
  stamp: string;
  stampTone: DossierStampTone;
  headline: string;
  lead: string;
  caption: string;
  rows: DossierArtCell[][];
}

type MapArchetype =
  | 'citadel'
  | 'shrine'
  | 'school'
  | 'town'
  | 'forest'
  | 'facility'
  | 'hangar'
  | 'commerce'
  | 'mansion'
  | 'graveyard'
  | 'water'
  | 'cosmos';

interface WeatherSpec {
  id: number;
  name: string;
}

interface MapLandmarkSpec {
  mapId: number;
  name: string;
  archetype: MapArchetype;
  tag: string;
}

// Exact mirror of server/internal/engine/state.go weatherNames (0..18).
const WEATHER_SPECS: WeatherSpec[] = [
  { id: 0, name: '晴天' },
  { id: 1, name: '大晴' },
  { id: 2, name: '多云' },
  { id: 3, name: '小雨' },
  { id: 4, name: '暴雨' },
  { id: 5, name: '台风' },
  { id: 6, name: '雷雨' },
  { id: 7, name: '下雪' },
  { id: 8, name: '起雾' },
  { id: 9, name: '浓雾' },
  { id: 10, name: '瘴气' },
  { id: 11, name: '龙卷风' },
  { id: 12, name: '暴风雪' },
  { id: 13, name: '冰雹' },
  { id: 14, name: '离子暴' },
  { id: 15, name: '辐射尘' },
  { id: 16, name: '臭氧洞' },
  { id: 17, name: '极光' },
  { id: 18, name: '光玉雨' },
];

// Exact mirror of server/data/maps/map_0.json..map_34.json.
const MAP_LANDMARK_SPECS: MapLandmarkSpec[] = [
  { mapId: 0, name: '无月之影', archetype: 'citadel', tag: '无月' },
  { mapId: 1, name: '端点', archetype: 'citadel', tag: '端点' },
  { mapId: 2, name: 'RF高校', archetype: 'school', tag: 'RF校' },
  { mapId: 3, name: '雪之镇', archetype: 'town', tag: '雪镇' },
  { mapId: 4, name: '索拉利斯', archetype: 'cosmos', tag: '索拉' },
  { mapId: 5, name: '指挥中心', archetype: 'facility', tag: '指挥' },
  { mapId: 6, name: '梦幻馆', archetype: 'mansion', tag: '梦幻' },
  { mapId: 7, name: '清水池', archetype: 'water', tag: '清水' },
  { mapId: 8, name: '白穗神社', archetype: 'shrine', tag: '白穗' },
  { mapId: 9, name: '墓地', archetype: 'graveyard', tag: '墓地' },
  { mapId: 10, name: '麦斯克林', archetype: 'cosmos', tag: '麦斯' },
  { mapId: 11, name: '对天使用作战本部', archetype: 'facility', tag: '本部' },
  { mapId: 12, name: '夏之镇', archetype: 'town', tag: '夏镇' },
  { mapId: 13, name: '三体星', archetype: 'cosmos', tag: '三体' },
  { mapId: 14, name: '光坂高校', archetype: 'school', tag: '光坂' },
  { mapId: 15, name: '守矢神社', archetype: 'shrine', tag: '守矢' },
  { mapId: 16, name: '常磐森林', archetype: 'forest', tag: '森林' },
  { mapId: 17, name: '常磐台中学', archetype: 'school', tag: '常磐' },
  { mapId: 18, name: '秋之镇', archetype: 'town', tag: '秋镇' },
  { mapId: 19, name: '精灵中心', archetype: 'commerce', tag: '精灵' },
  { mapId: 20, name: '春之镇', archetype: 'town', tag: '春镇' },
  { mapId: 21, name: '圣Gradius学园', archetype: 'school', tag: '学园' },
  { mapId: 22, name: '初始之树', archetype: 'forest', tag: '古树' },
  { mapId: 23, name: '幻想世界', archetype: 'cosmos', tag: '幻想' },
  { mapId: 24, name: '永恒的世界', archetype: 'cosmos', tag: '永恒' },
  { mapId: 25, name: '妖精驿站', archetype: 'town', tag: '驿站' },
  { mapId: 26, name: '键刃墓场', archetype: 'graveyard', tag: '键刃' },
  { mapId: 27, name: '花菱商厦', archetype: 'commerce', tag: '花菱' },
  { mapId: 28, name: 'FARGO前基地', archetype: 'facility', tag: '基地' },
  { mapId: 29, name: '风祭森林', archetype: 'forest', tag: '风祭' },
  { mapId: 30, name: '天使队移动格纳库', archetype: 'hangar', tag: '格纳' },
  { mapId: 31, name: '和田町研究所', archetype: 'facility', tag: '研究' },
  { mapId: 32, name: 'SCP研究设施', archetype: 'facility', tag: 'SCP ' },
  { mapId: 33, name: '雏菊之丘', archetype: 'water', tag: '雏菊' },
  { mapId: 34, name: '英灵殿', archetype: 'mansion', tag: '英灵' },
];

const WEATHER_BY_ID = new Map<number, WeatherSpec>(WEATHER_SPECS.map((w) => [w.id, w]));
const WEATHER_BY_NAME = new Map<string, WeatherSpec>(WEATHER_SPECS.map((w) => [w.name, w]));
const MAP_BY_ID = new Map<number, MapLandmarkSpec>(MAP_LANDMARK_SPECS.map((m) => [m.mapId, m]));
const MAP_BY_NAME = new Map<string, MapLandmarkSpec>(MAP_LANDMARK_SPECS.map((m) => [m.name, m]));

function mulberry32(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export function charDisplayWidth(ch: string): 1 | 2 {
  if (!ch) return 1;
  const cp = ch.codePointAt(0) ?? 32;
  if (
    (cp >= 0x2e80 && cp <= 0x9fff) ||
    (cp >= 0xf900 && cp <= 0xfaff) ||
    (cp >= 0xff01 && cp <= 0xff60) ||
    (cp >= 0xffe0 && cp <= 0xffe6)
  ) {
    return 2;
  }
  return 1;
}

export function stringDisplayWidth(str: string): number {
  let w = 0;
  for (const ch of str) {
    w += charDisplayWidth(ch);
  }
  return w;
}

function resolveWeatherSpec(weatherId?: number, weatherName?: string): WeatherSpec {
  if (typeof weatherId === 'number' && WEATHER_BY_ID.has(weatherId)) {
    return WEATHER_BY_ID.get(weatherId)!;
  }
  const clean = (weatherName || '').trim();
  if (clean && WEATHER_BY_NAME.has(clean)) {
    return WEATHER_BY_NAME.get(clean)!;
  }
  for (const spec of WEATHER_SPECS) {
    if (clean && (clean.includes(spec.name) || spec.name.includes(clean))) {
      return spec;
    }
  }
  return WEATHER_SPECS[0];
}

function resolveLandmarkSpec(mapId?: number, mapName?: string, roundNum = 1): MapLandmarkSpec {
  if (typeof mapId === 'number' && MAP_BY_ID.has(mapId)) {
    return MAP_BY_ID.get(mapId)!;
  }
  const clean = (mapName || '').trim();
  if (clean && MAP_BY_NAME.has(clean)) {
    return MAP_BY_NAME.get(clean)!;
  }
  for (const spec of MAP_LANDMARK_SPECS) {
    if (clean && (clean.includes(spec.name) || spec.name.includes(clean))) {
      return spec;
    }
  }
  const fallbackIdx = Math.abs(roundNum || 1) % MAP_LANDMARK_SPECS.length;
  return MAP_LANDMARK_SPECS[fallbackIdx];
}

function normalizeStampTone(raw?: string): DossierStampTone {
  switch (raw) {
    case 'preview':
    case 'brief':
    case 'extra':
    case 'urgent':
    case 'shock':
    case 'bombshell':
    case 'ended':
      return raw;
    default:
      return 'brief';
  }
}

export function buildFallbackExtraFromRoom(room: RoomSummary | null): RoomExtraHeadline {
  const roundNum = room?.roundNum ?? 1;
  const phase = room?.phase || (room ? 'active' : 'waiting');
  const weather = resolveWeatherSpec(room?.weatherId, room?.weatherName);
  const nextWave0 = room?.upcomingRestrictNames?.[0] ?? [];
  const nextStr = nextWave0.slice(0, 3).join('、');
  const candidateMapName = room?.redDefeated
    ? (room.redDefeatedMap || '无月之影')
    : (nextWave0[0] || '');
  const landmark = resolveLandmarkSpec(undefined, candidateMapName || undefined, roundNum);

  const restrictStage = room?.restrictStage ?? 0;
  const restrictedCount = room?.restrictedCount ?? 0;
  const totalMaps = room?.totalMaps ?? 35;
  const kills = room?.deadPlayers ?? 0;
  const alivePlayers = room?.alivePlayers ?? 0;
  const validPlayers = room?.validPlayers ?? 0;
  const topPK = room?.topPlayerKills ?? 0;
  const topPKName = (room?.topPlayerKiller || '').trim();
  const redDefeated = Boolean(room?.redDefeated);
  const redBy = (room?.redDefeatedBy || '').trim();
  const redTarget = (room?.redDefeatedTarget || '红暮').trim();
  const redMap = (room?.redDefeatedMap || '无月之影').trim();
  const hacked = Boolean(room?.hacked);
  const comboStage = room?.comboStage ?? 0;

  const isPreview =
    !room ||
    phase === 'waiting' ||
    phase === 'preparing' ||
    (phase === 'ended' && (room.nextStartSec ?? 0) > 0);
  const isEnded = !isPreview && phase === 'ended';
  const isComboActive =
    !isPreview &&
    !isEnded &&
    (phase === 'combo' ||
      phase === 'duel' ||
      phase === 'stop_entry' ||
      (comboStage > 0 && restrictStage >= comboStage)) &&
    alivePlayers > 0;

  const roomLabel = room?.mode === 'quick'
    ? (room.name ? `快速房「${room.name}」` : '快速房间')
    : '大房间';

  let stamp: string;
  let stampTone: DossierStampTone;
  let headline: string;
  let lead: string;
  let caption: string;

  if (isPreview) {
    stamp = '预告';
    stampTone = 'preview';
    const nextRound = phase === 'ended' ? roundNum + 1 : roundNum;
    headline = `第 ${nextRound} 回虚拟幻境行动预告\n${landmark.name} 气象与外围通道校验中`;
    lead = `${roomLabel}正等待下一回开启，当前预报气象为「${weather.name}」。请各调查员提前整备资料并留意入场通道。`;
    caption = `${landmark.name} · ${weather.name} · 开局预告`;
  } else if (isEnded) {
    stamp = '终局';
    stampTone = 'ended';
    headline = `第 ${roundNum} 回调查行动已收束\n虚拟幻境封存本局卷宗`;
    lead = `${roomLabel}本回行动已结束，可查阅战况归档或整备等待下一回开启。`;
    caption = `${landmark.name} · ${weather.name} · 行动归档`;
  } else if (redDefeated) {
    stamp = '重磅';
    stampTone = 'bombshell';
    headline = `号外重磅！「${redTarget}」于 ${redMap} 击破\n「${redBy || '特派调查员'}」改写红杀防线态势`;
    lead = `${roomLabel}（${weather.name}）迎来决定性突破！调查员「${redBy || '特派调查员'}」正面推倒了「${redTarget}」，${redMap}周边时空波动剧烈震荡。`;
    caption = `${redMap} · ${weather.name} · 红暮击破`;
  } else if (topPK > 3) {
    stamp = '震惊';
    stampTone = 'shock';
    const killerLabel = topPKName || '匿名猎杀者';
    headline = `「${killerLabel}」单局连斩 ${topPK} 名参战者\n虚拟幻境发出高危交火通告`;
    lead = `在「${weather.name}」天气下的${roomLabel}中，「${killerLabel}」已连续击倒 ${topPK} 名参战者（当前场内存活 ${alivePlayers} 人）。`;
    caption = `${landmark.name} · ${weather.name} · 连斩 ${topPK} 人`;
  } else if (isComboActive) {
    stamp = '急报';
    stampTone = 'urgent';
    const stageLabel = phase === 'duel' ? '死斗阶段' : '连斗阶段';
    headline = `${roomLabel}进入${stageLabel}\n${landmark.name} 周边决战仍在持续`;
    lead = `在「${weather.name}」之下第 ${restrictStage} 禁外围通道逐步收紧，现存 ${alivePlayers} 名参战者仍在场内对抗。`;
    caption = `${landmark.name} · ${weather.name} · ${stageLabel}`;
  } else if (restrictStage >= 1) {
    stamp = '号外';
    stampTone = 'extra';
    headline = `第 ${restrictStage} 禁封锁线向前推进\n禁区正向 ${nextStr || landmark.name} 一带合拢`;
    lead = `${roomLabel}当前气象「${weather.name}」，已封锁 ${restrictedCount}/${totalMaps} 处区域，场上现存 ${alivePlayers} 人。`;
    caption = `${landmark.name} · ${weather.name} · 第 ${restrictStage} 禁`;
  } else {
    stamp = '简报';
    stampTone = 'brief';
    if (validPlayers === 0) {
      headline = `第 ${roundNum} 回行动窗口已开启\n${landmark.name} 外围暂呈静默态势`;
      lead = `${roomLabel}当前维持「${weather.name}」气象（${restrictStage} 禁，已开放 ${Math.max(0, totalMaps - restrictedCount)}/${totalMaps} 处安全区），随时可切入现场。`;
    } else {
      headline = `${landmark.name} 一带记录初期动向\n${nextStr || landmark.name} 列入下批禁区观察`;
      lead = `${roomLabel}当前为「${weather.name}」天气（${restrictStage} 禁），已有 ${validPlayers} 名参战者投入探索，其中 ${alivePlayers} 人仍在场内活动。`;
    }
    caption = `${landmark.name} · ${weather.name} · 初期简报`;
  }

  const seedInt =
    (roundNum * 977 +
      kills * 131 +
      topPK * 223 +
      restrictedCount * 37 +
      restrictStage * 53 +
      weather.id * 19 +
      landmark.mapId * 11 +
      (redDefeated ? 4099 : 0) +
      (hacked ? 2027 : 0)) >>>
    0;
  const suffix = redDefeated ? '-RD' : topPK > 3 ? `-PK${topPK}` : '';
  const pad2 = (n: number) => String(Math.max(0, n)).padStart(2, '0');
  const seedCode = `SEED #${roundNum}-Z${restrictStage}-W${pad2(weather.id)}-M${pad2(landmark.mapId)}${suffix}`;

  return {
    stamp,
    stampTone,
    headline,
    lead,
    caption,
    seedInt,
    seedCode,
    weatherId: weather.id,
    weatherName: weather.name,
    focusMapId: landmark.mapId,
    focusMapName: landmark.name,
    restrictStage,
    restrictedCount,
    totalMaps,
    hacked,
    phase,
    kills,
    alivePlayers,
    validPlayers,
    topPlayerKills: topPK,
    topPlayerKiller: topPKName,
    redDefeated,
    redDefeatedBy: redBy,
    redDefeatedTarget: redTarget,
    redDefeatedMap: redMap,
  };
}

function drawWeatherSky(
  weatherId: number,
  W: number,
  put: (x: number, y: number, ch: string, tone?: DossierArtTone) => void,
  writeStr: (x: number, y: number, str: string, tone?: DossierArtTone) => void,
  rng: () => number,
): void {
  switch (weatherId) {
    case 0: // 晴天
      writeStr(39, 1, '.-.', 'amb');
      writeStr(38, 2, '( O )', 'amb');
      writeStr(39, 3, "`-'", 'amb');
      writeStr(7, 2, '~~~', 'mute');
      writeStr(18, 1, '~~~~', 'mute');
      break;
    case 1: // 大晴
      writeStr(38, 0, '\\  |  /', 'amb');
      writeStr(37, 1, '-- (O) --', 'amb');
      writeStr(38, 2, '/  |  \\', 'amb');
      writeStr(7, 1, '===', 'amb');
      writeStr(20, 2, '~~~~', 'mute');
      break;
    case 2: // 多云
      writeStr(8, 1, '.---.', 'mute');
      writeStr(6, 2, '.(     ).', 'mute');
      writeStr(6, 3, '`-------\'', 'mute');
      writeStr(34, 1, '.----.', 'mute');
      writeStr(32, 2, '.(      ).', 'mute');
      writeStr(32, 3, '`--------\'', 'mute');
      break;
    case 3: // 小雨
      writeStr(9, 1, '.----.', 'mute');
      writeStr(33, 1, '.-----.', 'mute');
      for (let y = 2; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          if (rng() < 0.085) put(x, y, '/', 'mute');
        }
      }
      break;
    case 4: // 暴雨
      writeStr(7, 0, '.---------.', 'mute');
      writeStr(29, 0, '.------------.', 'mute');
      for (let y = 1; y < 10; y += 1) {
        for (let x = 1; x < W - 1; x += 1) {
          if (rng() < 0.21) put(x, y, '/', 'mute');
        }
      }
      break;
    case 5: // 台风
      writeStr(34, 1, '.-~~~-.', 'amb');
      writeStr(33, 2, '(( (O) ))', 'amb');
      writeStr(34, 3, "`-~~~-'", 'amb');
      for (let y = 1; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          const r = rng();
          if (r < 0.11) put(x, y, '~', 'mute');
          else if (r < 0.19) put(x, y, '/', 'mute');
        }
      }
      break;
    case 6: // 雷雨
      writeStr(8, 0, '.--------.', 'mute');
      writeStr(36, 1, '//', 'amb');
      writeStr(35, 2, '<\\', 'amb');
      writeStr(36, 3, '//', 'amb');
      writeStr(35, 4, 'v', 'red');
      for (let y = 1; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          if (rng() < 0.15) put(x, y, '/', 'mute');
        }
      }
      break;
    case 7: // 下雪
      writeStr(38, 1, '( * )', 'mute');
      for (let y = 0; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          if (rng() < 0.13) put(x, y, rng() < 0.45 ? '*' : '.', 'mute');
        }
      }
      break;
    case 8: // 起雾
      writeStr(39, 1, '( )', 'mute');
      for (let y = 1; y < 7; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          if (rng() < 0.15) put(x, y, rng() < 0.55 ? '~' : '.', 'mute');
        }
      }
      break;
    case 9: // 浓雾
      for (let y = 0; y < 9; y += 1) {
        for (let x = 1; x < W - 1; x += 1) {
          const r = rng();
          if (r < 0.14) put(x, y, '~', 'mute');
          else if (r < 0.25) put(x, y, ':', 'mute');
          else if (r < 0.31) put(x, y, '.', 'mute');
        }
      }
      break;
    case 10: // 瘴气
      writeStr(7, 2, '~( )~', 'red');
      writeStr(36, 2, '~( )~', 'amb');
      for (let y = 1; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          const r = rng();
          if (r < 0.08) put(x, y, '~', 'amb');
          else if (r < 0.14) put(x, y, '%', 'red');
          else if (r < 0.19) put(x, y, ':', 'mute');
        }
      }
      break;
    case 11: // 龙卷风
      writeStr(4, 1, '\\_______/', 'mute');
      writeStr(5, 2, '\\~~~~~/', 'amb');
      writeStr(6, 3, '\\~~~/', 'mute');
      writeStr(7, 4, '\\~/', 'amb');
      writeStr(8, 5, '|', 'amb');
      writeStr(7, 6, '/|', 'mute');
      writeStr(8, 7, '|', 'mute');
      writeStr(7, 8, '_v_', 'mute');
      for (let y = 1; y < 9; y += 1) {
        for (let x = 11; x < W - 2; x += 1) {
          if (rng() < 0.06) put(x, y, '-', 'mute');
        }
      }
      break;
    case 12: // 暴风雪
      for (let y = 0; y < 10; y += 1) {
        for (let x = 1; x < W - 1; x += 1) {
          const r = rng();
          if (r < 0.13) put(x, y, '*', 'mute');
          else if (r < 0.22) put(x, y, '/', 'mute');
          else if (r < 0.27) put(x, y, '-', 'mute');
        }
      }
      break;
    case 13: // 冰雹
      writeStr(10, 0, '.------.', 'mute');
      writeStr(32, 0, '.------.', 'mute');
      for (let y = 1; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          const r = rng();
          if (r < 0.09) put(x, y, 'o', 'amb');
          else if (r < 0.16) put(x, y, 'v', 'mute');
        }
      }
      break;
    case 14: // 离子暴
      writeStr(6, 1, '~^~^~', 'amb');
      writeStr(35, 1, '^~^~^', 'red');
      for (let y = 1; y < 9; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          const r = rng();
          if (r < 0.065) put(x, y, '+', 'amb');
          else if (r < 0.105) put(x, y, '*', 'red');
        }
      }
      break;
    case 15: // 辐射尘
      writeStr(37, 1, '.---.', 'red');
      writeStr(36, 2, '(!.!.!)', 'red');
      writeStr(37, 3, "`---'", 'red');
      for (let y = 1; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          const r = rng();
          if (r < 0.08) put(x, y, ':', 'amb');
          else if (r < 0.14) put(x, y, '.', 'red');
        }
      }
      break;
    case 16: // 臭氧洞
      writeStr(19, 0, '.-[   ]-.', 'red');
      writeStr(21, 1, '|  |  |', 'amb');
      writeStr(21, 2, '|  |  |', 'amb');
      writeStr(21, 3, '|  |  |', 'amb');
      for (let y = 1; y < 7; y += 1) {
        for (let x = 3; x < W - 3; x += 1) {
          if (x < 18 || x > 29) {
            if (rng() < 0.08) put(x, y, '~', 'mute');
          }
        }
      }
      break;
    case 17: // 极光
      writeStr(7, 1, '~=-=~=-=~=-=~', 'amb');
      writeStr(11, 2, '-=~=-=~=-=~=-=~=-', 'mute');
      writeStr(22, 3, '~=-=~=-=~=-=~', 'amb');
      for (let y = 0; y < 5; y += 1) {
        for (let x = 3; x < W - 3; x += 1) {
          if (rng() < 0.04) put(x, y, '.', 'amb');
        }
      }
      break;
    case 18: // 光玉雨
    default:
      writeStr(38, 1, '( o )', 'amb');
      for (let y = 0; y < 10; y += 1) {
        for (let x = 2; x < W - 2; x += 1) {
          const r = rng();
          if (r < 0.09) put(x, y, 'o', 'amb');
          else if (r < 0.15) put(x, y, '*', 'amb');
          else if (r < 0.20) put(x, y, '.', 'mute');
        }
      }
      break;
  }
}

function drawLandmarkSilhouette(
  spec: MapLandmarkSpec,
  writeStr: (x: number, y: number, str: string, tone?: DossierArtTone) => void,
): void {
  const plaque = `[ ${spec.tag} ]`; // exact 8 columns centered at x = 21..28
  const plaqueX = Math.floor((50 - stringDisplayWidth(plaque)) / 2);

  switch (spec.archetype) {
    case 'citadel':
      writeStr(23, 2, '/\\', 'red');
      writeStr(20, 3, '.-|==|-.', '');
      writeStr(15, 4, '.--|      |--.', '');
      writeStr(13, 5, '|  [==]  [==]  |', '');
      writeStr(11, 6, '.-|==============|-.', '');
      writeStr(11, 7, '|   ||        ||   |', '');
      writeStr(11, 8, '|                  |', '');
      writeStr(plaqueX, 8, plaque, 'red');
      writeStr(11, 9, '|   |   ____   |   |', '');
      writeStr(10, 10, '_|___|___|____|___|___|_', '');
      break;

    case 'shrine':
      writeStr(13, 4, '=======================', '');
      writeStr(14, 5, "`--||-------------||--'", '');
      writeStr(15, 6, '===||=============||===', '');
      for (let y = 7; y <= 10; y += 1) {
        writeStr(17, y, '||', '');
        writeStr(31, y, '||', '');
      }
      writeStr(plaqueX, 8, plaque, 'red');
      writeStr(16, 11, '___||_____________||___', '');
      break;

    case 'school':
      writeStr(22, 2, '_/\\_', '');
      writeStr(21, 3, '| () |', 'amb');
      writeStr(21, 4, '|____|', '');
      writeStr(9, 5, '+------------------------------+', '');
      writeStr(9, 6, '| []  []  []  [][]  []  []  [] |', '');
      writeStr(9, 7, '| []  []  []  ====  []  []  [] |', '');
      writeStr(9, 8, '|------------------------------|', '');
      writeStr(plaqueX, 7, plaque, 'red');
      writeStr(9, 9, '| []  []  []  |  |  []  []  [] |', '');
      writeStr(9, 10, '|_____________|__|_____________|', '');
      break;

    case 'town':
      writeStr(12, 5, '/\\', '');
      writeStr(10, 6, '/  \\    ____    /\\', '');
      writeStr(9, 7, '| [] |  |[][]|  /  \\', '');
      writeStr(9, 8, '|____|__|    |_| [] |', '');
      writeStr(32, 7, '|[][]|', '');
      writeStr(31, 8, '|______|', '');
      writeStr(9, 9, '|  []   |    |  []  |  []  |', '');
      writeStr(9, 10, '|_______|____|______|______|', '');
      writeStr(plaqueX, 8, plaque, 'red');
      break;

    case 'forest':
      if (spec.mapId === 22) {
        // 初始之树: Giant World Tree silhouette
        writeStr(16, 2, '.---^^^^^^---.', 'mute');
        writeStr(12, 3, '.--^(   ^^^^   )^--.', '');
        writeStr(10, 4, '(   ^^^^    ^^^^   )', '');
        writeStr(12, 5, '`--\\__  ||  __/--\'', '');
        writeStr(19, 6, '|  ||||  |', '');
        writeStr(20, 7, '| |||| |', '');
        writeStr(19, 8, '|        |', '');
        writeStr(plaqueX, 8, plaque, 'red');
        writeStr(18, 9, '/|  ||||  |\\', '');
        writeStr(14, 10, '___/  |_||||_|  \\___', '');
      } else {
        writeStr(12, 4, '/\\        /\\', '');
        writeStr(10, 5, '/  \\  /\\  /  \\  /\\', '');
        writeStr(9, 6, '/____\\/  \\/____\\/  \\', '');
        writeStr(12, 7, '||   /\\   ||   ||', '');
        writeStr(11, 8, '_||__|  |__||___||_', '');
        writeStr(plaqueX, 8, plaque, 'red');
        writeStr(12, 9, '||   ||   ||   ||', '');
        writeStr(10, 10, '__||___||___||___||__', '');
      }
      break;

    case 'facility':
      writeStr(23, 2, '|#|', 'red');
      writeStr(15, 3, '.-----|#|-----.', '');
      writeStr(13, 4, '.--|  [======]   |--.', '');
      writeStr(13, 5, '|  [##] [##] [##]   |', '');
      writeStr(11, 6, '.-|===================|-.', '');
      writeStr(11, 7, '| |  []   []   []   | | |', '');
      writeStr(11, 8, '| |                 | | |', '');
      writeStr(plaqueX, 8, plaque, 'red');
      writeStr(11, 9, '|_|_____[=====]_____|_|_|', '');
      writeStr(10, 10, '_|_______________________|_', '');
      break;

    case 'hangar':
      writeStr(10, 3, '.----------------------------.', '');
      writeStr(8, 4, './  ________________________  \\.', '');
      writeStr(7, 5, '/  /   \\\\              //   \\  \\', '');
      writeStr(7, 6, '|  |    \\\\   <<==>>   //    |  |', '');
      writeStr(7, 7, '|  |     \\\\__________//     |  |', '');
      writeStr(7, 8, '|  |                        |  |', '');
      writeStr(plaqueX, 8, plaque, 'red');
      writeStr(7, 9, '|  |                        |  |', '');
      writeStr(7, 10, '|__|________________________|__|', '');
      break;

    case 'commerce':
      writeStr(24, 1, '|', 'red');
      writeStr(23, 2, '/|\\', '');
      writeStr(14, 3, '+-------------------+', '');
      writeStr(14, 4, '| ## .. ## .. ##    |', '');
      writeStr(14, 5, '| .. ## .. ## ..    |', '');
      writeStr(14, 6, '| ## .. ## .. ##    |', '');
      writeStr(14, 7, '| ----------------- |', '');
      writeStr(14, 8, '|                   |', '');
      writeStr(plaqueX, 8, plaque, 'red');
      writeStr(14, 9, '|   ____    ____    |', '');
      writeStr(14, 10, '|__|____|__|____|___|', '');
      break;

    case 'mansion':
      writeStr(23, 2, '/\\', 'amb');
      writeStr(17, 3, '/\\   /  \\   /\\', '');
      writeStr(14, 4, '__/  \\_/____\\_/  \\__', '');
      writeStr(12, 5, '|  ||  ||  ||  ||  |', '');
      writeStr(12, 6, '|  ||  ||  ||  ||  |', '');
      writeStr(12, 7, '|==================|', '');
      writeStr(12, 8, '|                  |', '');
      writeStr(plaqueX, 8, plaque, 'red');
      writeStr(12, 9, '|  []  |    |  []  |', '');
      writeStr(11, 10, '_|______|____|______|_', '');
      break;

    case 'graveyard':
      if (spec.mapId === 26) {
        // 键刃墓场: Planted keyblades across ridge
        writeStr(13, 4, 'T     |     T     |', '');
        writeStr(13, 5, '|   \\ | /   |   T |', '');
        writeStr(13, 6, '|    \\|/    |   | |', '');
        writeStr(12, 7, '_|_____|_____|___|_|_', '');
        writeStr(12, 8, '                     ', '');
        writeStr(plaqueX, 8, plaque, 'red');
        writeStr(10, 9, '___/|_____|_____|\\_____', '');
        writeStr(10, 10, '___/____/____\\____\\____', '');
      } else {
        writeStr(15, 5, '+          +', '');
        writeStr(14, 6, '-+-   _    -+-    _', '');
        writeStr(15, 7, '|   / \\    |    / \\', '');
        writeStr(14, 8, '_|___|_|____|____|_|_', '');
        writeStr(plaqueX, 8, plaque, 'red');
        writeStr(12, 9, '_/___|____|____|____\\_', '');
        writeStr(11, 10, '___/____/____\\____\\___', '');
      }
      break;

    case 'water':
      if (spec.mapId === 33) {
        // 雏菊之丘: Hilltop monument over gentle slope
        writeStr(22, 3, '.-.', 'amb');
        writeStr(22, 4, '| |', '');
        writeStr(19, 5, '.-| |-.' , '');
        writeStr(15, 6, '___/       \\___', '');
        writeStr(11, 7, '___/               \\___', '');
        writeStr(plaqueX, 8, plaque, 'red');
        writeStr(9, 9, '.__/                     \\__.', '');
        writeStr(9, 10, '~~~   ~~~~    ~~~    ~~~~   ~~~', 'mute');
      } else {
        // 清水池: Lake dock & water reflections
        writeStr(14, 5, '/\\     .--.     /\\', '');
        writeStr(11, 6, '__/  \\___/    \\___/  \\__', '');
        writeStr(13, 7, '|____|____|____|____|', '');
        writeStr(12, 8, '                      ', '');
        writeStr(plaqueX, 8, plaque, 'red');
        writeStr(10, 9, '~~~~  ~~~   ~~~~   ~~~  ~~~~', 'mute');
        writeStr(12, 10, '~~    ~~~~    ~~    ~~~~', 'mute');
      }
      break;

    case 'cosmos':
    default:
      if (spec.mapId === 13) {
        // 三体星: Three suns over crystalline spire
        writeStr(13, 2, '(O)', 'amb');
        writeStr(23, 1, '(O)', 'red');
        writeStr(33, 2, '(O)', 'amb');
      } else {
        writeStr(18, 2, '.---.', 'amb');
        writeStr(15, 3, '---(  @  )---', 'amb');
      }
      writeStr(21, 4, '/\\', '');
      writeStr(19, 5, '/  \\    /\\', '');
      writeStr(15, 6, '__/    \\__/  \\__', '');
      writeStr(13, 7, '|  [--]    [--]  |', '');
      writeStr(13, 8, '|                |', '');
      writeStr(plaqueX, 8, plaque, 'red');
      writeStr(13, 9, '|________________|', '');
      writeStr(11, 10, '___/____/____\\____\\___', '');
      break;
  }
}

/**
 * Renders deterministic 50x13 ASCII art directly from the authoritative
 * `RoomExtraHeadline` returned by `/api/rooms/{id}/news` (or fallback).
 * Guarantee: every single row has exact visual half-width === 50.
 */
export function renderDossierExtraFromNews(extra: RoomExtraHeadline): DossierExtraReport {
  const W = 50;
  const H = 13;
  const grid: DossierArtCell[][] = Array.from({ length: H }, () =>
    Array.from({ length: W }, () => ({ ch: ' ', tone: '' as DossierArtTone })),
  );

  const weather = resolveWeatherSpec(extra.weatherId, extra.weatherName);
  const landmark = resolveLandmarkSpec(extra.focusMapId, extra.focusMapName, extra.validPlayers || 1);
  const stampTone = normalizeStampTone(extra.stampTone);
  const seedInt = (extra.seedInt || 1) >>> 0;
  const rng = mulberry32(seedInt);

  const clearCellAt = (x: number, y: number) => {
    if (x < 0 || x >= W || y < 0 || y >= H) return;
    const cur = grid[y][x];
    if (cur.skip) {
      if (x - 1 >= 0) {
        grid[y][x - 1] = { ch: ' ', tone: '' };
      }
    } else if (charDisplayWidth(cur.ch) === 2 && x + 1 < W) {
      grid[y][x + 1] = { ch: ' ', tone: '' };
    }
    grid[y][x] = { ch: ' ', tone: '' };
  };

  const put = (x: number, y: number, ch: string, tone: DossierArtTone = '') => {
    if (y < 0 || y >= H || !ch) return;
    const cw = charDisplayWidth(ch);
    if (cw === 2) {
      if (x < 0 || x + 1 >= W) return;
      clearCellAt(x, y);
      clearCellAt(x + 1, y);
      grid[y][x] = { ch, tone };
      grid[y][x + 1] = { ch: '', tone: '', skip: true };
    } else {
      if (x < 0 || x >= W) return;
      clearCellAt(x, y);
      grid[y][x] = { ch, tone };
    }
  };

  const writeStr = (x: number, y: number, str: string, tone: DossierArtTone = '') => {
    let cursor = x;
    for (const ch of str) {
      const cw = charDisplayWidth(ch);
      put(cursor, y, ch, tone);
      cursor += cw;
    }
  };

  // Layer 1: Authentic Sky & Weather
  drawWeatherSky(weather.id, W, put, writeStr, rng);

  // Horizon contour & ground strata
  for (let x = 0; x < W; x += 1) {
    const hillY = 9 + Math.round(Math.sin(x * 0.18 + seedInt) * 0.8);
    if (!grid[hillY]?.[x]?.skip && grid[hillY]?.[x]?.ch === ' ') {
      put(x, hillY, '_', 'mute');
    }
    put(x, 11, x % 3 === 0 ? ',' : '.', 'mute');
    put(x, 12, x % 2 === 0 ? '=' : '-', 'mute');
  }

  // Layer 2: Authentic Map Landmark Silhouette
  drawLandmarkSilhouette(landmark, writeStr);

  // Layer 3: Restriction Borders / Unlocked State / Preview Calm Frame
  if (stampTone === 'preview') {
    writeStr(0, 0, '[PREVIEW]', 'mute');
    writeStr(W - 9, 0, '[STANDBY]', 'mute');
  } else if (extra.hacked) {
    for (let y = 1; y < H - 1; y += 2) {
      put(0, y, ':', 'amb');
      put(W - 1, y, ':', 'amb');
    }
    writeStr(0, 0, '[UNLOCKED]', 'amb');
  } else {
    const ratio = extra.totalMaps > 0 ? extra.restrictedCount / extra.totalMaps : 0;
    const borderCols = Math.min(7, Math.max(1, Math.round(ratio * 6) + Math.min(2, extra.restrictStage)));
    for (let y = 0; y < H; y += 1) {
      for (let dx = 0; dx < borderCols; dx += 1) {
        const density = (borderCols - dx) / (borderCols + 1);
        if (rng() < density * 0.65) put(dx, y, rng() < 0.45 ? '░' : '▒', 'red');
        if (rng() < density * 0.65) put(W - 1 - dx, y, rng() < 0.45 ? '░' : '▒', 'red');
      }
    }
  }

  // Layer 4: Match Intensity & Milestone Combat Accents
  let sparkCount = 0;
  let forceCrest = false;
  if (stampTone === 'preview') {
    sparkCount = 0;
  } else if (stampTone === 'bombshell') {
    sparkCount = 16;
    forceCrest = true;
  } else if (stampTone === 'shock') {
    sparkCount = Math.min(15, 7 + (extra.topPlayerKills ?? 4));
  } else if (stampTone === 'urgent') {
    sparkCount = Math.min(14, Math.max(6, extra.kills || 0));
  } else if (extra.kills > 0) {
    sparkCount = Math.min(8, extra.kills);
  }

  if (forceCrest) {
    writeStr(22, 0, '<<!>>', 'red');
  }

  const glyphs = ['*', '+', 'x'];
  for (let i = 0; i < sparkCount; i += 1) {
    const sx = 9 + Math.floor(rng() * (W - 18));
    const sy = 1 + Math.floor(rng() * 8);
    const cell = grid[sy]?.[sx];
    if (cell && !cell.skip && (cell.ch === ' ' || cell.ch === '.' || cell.ch === '/' || cell.ch === ':')) {
      put(sx, sy, glyphs[i % glyphs.length], i % 3 === 0 ? 'amb' : 'red');
    }
  }

  return {
    seedCode: extra.seedCode,
    stamp: extra.stamp,
    stampTone,
    headline: extra.headline,
    lead: extra.lead,
    caption: extra.caption,
    rows: grid,
  };
}

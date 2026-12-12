export type DossierArtTone = '' | 'red' | 'amb' | 'mute';

export interface DossierArtCell {
  ch: string;
  tone: DossierArtTone;
}

export interface DossierArtInput {
  roundNum: number;
  roomKind?: 'big' | 'quick';
  roomName?: string;
  kills: number;
  restrictedCount: number;
  restrictStage: number;
  weatherName: string;
  hotMapName?: string;
  phase: string;
  alivePlayers: number;
  validPlayers: number;
  highPlayer?: string;
  highDamage?: number;
  upcomingZones?: string[];
}

export interface DossierExtraReport {
  seedCode: string;
  stamp: string;
  headline: string;
  lead: string;
  caption: string;
  rows: DossierArtCell[][];
}

type LandmarkKind = 'shrine' | 'school' | 'mall' | 'hangar' | 'ruins';
type WeatherKind = 'clear' | 'fog' | 'rain' | 'snow' | 'blood';

function mulberry32(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function classifyWeather(weatherName: string): { kind: WeatherKind; code: number } {
  const w = (weatherName || '').trim();
  if (/血月|红雾|极光|幻境|异变/.test(w)) return { kind: 'blood', code: 5 };
  if (/雪|冰|霜|寒/.test(w)) return { kind: 'snow', code: 4 };
  if (/雨|雷|台风|暴/.test(w)) return { kind: 'rain', code: 3 };
  if (/雾|阴|霾|夜|暗/.test(w)) return { kind: 'fog', code: 2 };
  return { kind: 'clear', code: 1 };
}

function classifyLandmark(mapName: string | undefined, roundNum: number): { kind: LandmarkKind; label: string; code: number } {
  const m = (mapName || '').trim();
  if (/神社/.test(m)) return { kind: 'shrine', label: m, code: 1 };
  if (/学园|高校|中学|学校/.test(m)) return { kind: 'school', label: m, code: 2 };
  if (/商厦|中心|研究所|设施/.test(m)) return { kind: 'mall', label: m, code: 3 };
  if (/格纳库|基地|指挥|作战本部/.test(m)) return { kind: 'hangar', label: m, code: 4 };
  if (m) return { kind: 'ruins', label: m, code: 5 };

  const defaults: Array<{ kind: LandmarkKind; label: string; code: number }> = [
    { kind: 'shrine', label: '守矢神社', code: 1 },
    { kind: 'school', label: '圣Gradius学园', code: 2 },
    { kind: 'mall', label: '花菱商厦', code: 3 },
    { kind: 'hangar', label: '天使队移动格纳库', code: 4 },
    { kind: 'ruins', label: '雏菊之丘', code: 5 },
  ];
  return defaults[Math.abs(roundNum) % defaults.length];
}

function buildStampAndCopy(
  input: DossierArtInput,
  landmarkLabel: string,
): { stamp: string; headline: string; lead: string; caption: string } {
  const weather = input.weatherName || '晴';
  const nextWave = (input.upcomingZones ?? []).slice(0, 3);
  const nextStr = nextWave.length ? nextWave.join('、') : landmarkLabel;
  const roomLabel = input.roomKind === 'quick'
    ? (input.roomName ? `快速房「${input.roomName}」` : '快速房间')
    : '大房间';

  if (input.phase === 'ended') {
    return {
      stamp: '终局',
      headline: `第 ${input.roundNum} 回调查行动归档\n常磐市区静候下轮时空波动`,
      lead: `${roomLabel}本回战局已完成收束，${input.highPlayer ? `${input.highPlayer} 记录最高输出，详情已归入历史优胜卷宗。` : '调查员可先阅览近期档案与公告，整备等待下一回开启。'}`,
      caption: `${landmarkLabel} · ${weather} · 行动归档`,
    };
  }

  if (input.phase === 'duel' || input.phase === 'combo' || input.restrictStage >= 3) {
    return {
      stamp: '急报',
      headline: `常磐全境进入连斗警戒\n${landmarkLabel}周边捕捉剧烈波动`,
      lead: `${weather}之下各外围撤离通道陆续关闭，${roomLabel}现存 ${input.alivePlayers} 名参战者仍在场内周旋，${input.highPlayer ? `当前最高伤害由「${input.highPlayer}」保持。` : '战况正在迅速收束。'}`,
      caption: `${landmarkLabel} · ${weather} · 连斗阶段`,
    };
  }

  if (input.kills >= 4 || input.restrictStage >= 2) {
    return {
      stamp: '号外',
      headline: `多处街区传出交火电讯\n禁区正向 ${nextStr} 合拢`,
      lead: `本社观测点自${roomLabel}截获连续交战脉冲，当前天气为「${weather}」。${input.highPlayer ? `「${input.highPlayer}」暂居本回伤害前列，` : ''}请各调查员留意下一批封锁通告。`,
      caption: `${landmarkLabel} · ${weather} · ${input.restrictStage} 禁态势`,
    };
  }

  if (input.validPlayers === 0) {
    return {
      stamp: '简报',
      headline: `第 ${input.roundNum} 回调查窗口已开启\n${landmarkLabel}外围暂呈静默态`,
      lead: `${roomLabel}当前维持「${weather}」气象读数，各主要街区尚无密集交火记录，调查员可随时通过下方入口切入现场。`,
      caption: `${landmarkLabel} · ${weather} · 待命观测`,
    };
  }

  return {
    stamp: '简报',
    headline: `${landmarkLabel}方向记录新动向\n${nextStr} 列入下批封锁观察`,
    lead: `当前${roomLabel}保持「${weather}」天气，已有 ${input.validPlayers} 名调查员投入现场搜寻补给，其中 ${input.alivePlayers} 名仍保持联络信号。`,
    caption: `${landmarkLabel} · ${weather} · 实时素描`,
  };
}

/**
 * Generates deterministic 50x13 character art and editorial copy seeded by match telemetry.
 */
export function generateDossierExtraReport(input: DossierArtInput): DossierExtraReport {
  const W = 50;
  const H = 13;
  const grid: DossierArtCell[][] = Array.from({ length: H }, () =>
    Array.from({ length: W }, () => ({ ch: ' ', tone: '' as DossierArtTone })),
  );

  const weatherInfo = classifyWeather(input.weatherName);
  const landmarkInfo = classifyLandmark(input.hotMapName, input.roundNum);
  const seedInt =
    ((input.roundNum || 1) * 977 +
      (input.kills || 0) * 131 +
      (input.restrictedCount || 0) * 37 +
      (input.restrictStage || 0) * 53 +
      weatherInfo.code * 17 +
      landmarkInfo.code * 7) >>>
    0;
  const rng = mulberry32(seedInt);

  const put = (x: number, y: number, ch: string, tone: DossierArtTone = '') => {
    if (x < 0 || x >= W || y < 0 || y >= H) return;
    grid[y][x] = { ch, tone };
  };
  const writeStr = (x: number, y: number, str: string, tone: DossierArtTone = '') => {
    for (let i = 0; i < str.length; i += 1) {
      put(x + i, y, str[i], tone);
    }
  };

  // Layer 1: Sky & Weather
  if (weatherInfo.kind === 'clear') {
    writeStr(38, 1, '.-.', 'amb');
    writeStr(37, 2, '( O )', 'amb');
    writeStr(38, 3, "`-'", 'amb');
    writeStr(6, 2, '~~~', 'mute');
    writeStr(18, 1, '~~~~', 'mute');
  } else if (weatherInfo.kind === 'fog') {
    for (let y = 0; y < 6; y += 1) {
      for (let x = 0; x < W; x += 1) {
        if (rng() < 0.16) put(x, y, rng() < 0.5 ? '.' : '~', 'mute');
      }
    }
    writeStr(39, 2, '( )', 'mute');
  } else if (weatherInfo.kind === 'rain') {
    for (let y = 0; y < 10; y += 1) {
      for (let x = 0; x < W; x += 1) {
        if (rng() < 0.17) put(x, y, '/', 'mute');
      }
    }
    writeStr(41, 1, '/', 'amb');
    writeStr(40, 2, '<', 'amb');
    writeStr(41, 3, '/', 'amb');
  } else if (weatherInfo.kind === 'snow') {
    for (let y = 0; y < 10; y += 1) {
      for (let x = 0; x < W; x += 1) {
        if (rng() < 0.14) put(x, y, rng() < 0.5 ? '*' : '.', 'mute');
      }
    }
    writeStr(39, 2, '(*)', 'mute');
  } else {
    writeStr(38, 1, '.-.', 'red');
    writeStr(37, 2, '(###)', 'red');
    writeStr(38, 3, "`-'", 'red');
    for (let y = 0; y < 9; y += 1) {
      for (let x = 0; x < W; x += 1) {
        if (rng() < 0.11) put(x, y, rng() < 0.5 ? ':' : '.', 'mute');
      }
    }
  }

  // Horizon contour & ground line
  for (let x = 0; x < W; x += 1) {
    const hillY = 9 + Math.round(Math.sin(x * 0.18 + seedInt) * 0.8);
    if (grid[hillY]?.[x]?.ch === ' ') put(x, hillY, '_', 'mute');
    put(x, 11, x % 3 === 0 ? ',' : '.', 'mute');
    put(x, 12, x % 2 === 0 ? '=' : '-', 'mute');
  }

  // Layer 2: Landmark Silhouette
  if (landmarkInfo.kind === 'shrine') {
    writeStr(13, 4, '=======================', '');
    writeStr(14, 5, "`--||-------------||--'", '');
    writeStr(15, 6, '===||=============||===', '');
    for (let y = 7; y <= 10; y += 1) {
      writeStr(17, y, '||', '');
      writeStr(31, y, '||', '');
    }
    writeStr(21, 8, '[ 守 矢 ]', 'red');
    writeStr(16, 11, '___||_____________||___', '');
  } else if (landmarkInfo.kind === 'school') {
    writeStr(22, 2, '_/\\_', '');
    writeStr(21, 3, '| () |', 'amb');
    writeStr(21, 4, '|____|', '');
    writeStr(9, 5, '+----------------------------+', '');
    writeStr(9, 6, '| []  []  []  []  []  []  [] |', '');
    writeStr(9, 7, '| []  []  [] [##] []  []  [] |', '');
    writeStr(9, 8, '|----------------------------|', '');
    writeStr(9, 9, '| []  []  [] |  | []  []  [] |', '');
    writeStr(9, 10, '|____________|__|____________|', '');
  } else if (landmarkInfo.kind === 'mall') {
    writeStr(24, 1, '|', 'red');
    writeStr(23, 2, '/|\\', '');
    writeStr(14, 3, '+-------------------+', '');
    for (let y = 4; y <= 9; y += 1) {
      const lit = y % 2 === 0 ? '## .. ## .. ##' : '.. ## .. ## ..';
      writeStr(14, y, `| ${lit}   |`, '');
    }
    writeStr(14, 10, '|______[ === ]______|', '');
  } else if (landmarkInfo.kind === 'hangar') {
    writeStr(10, 3, '.----------------------------.', '');
    writeStr(8, 4, './  ________________________  \\.', '');
    writeStr(7, 5, '/  /   \\\\              //   \\  \\', '');
    writeStr(7, 6, '|  |    \\\\   <<==>>   //    |  |', '');
    writeStr(7, 7, '|  |     \\\\__________//     |  |', '');
    writeStr(7, 8, '|  |      [  HANGAR  ]      |  |', 'red');
    writeStr(7, 9, '|  |                        |  |', '');
    writeStr(7, 10, '|__|________________________|__|', '');
  } else {
    writeStr(21, 4, '/\\', '');
    writeStr(19, 5, '/  \\    /\\', '');
    writeStr(15, 6, '__/    \\__/  \\__', '');
    writeStr(13, 7, '|  [--]    [--]  |', '');
    writeStr(13, 8, '|     [ 终 ]     |', 'red');
    writeStr(13, 9, '|________________|', '');
    writeStr(11, 10, '___/____/____\\____\\___', '');
  }

  // Layer 3: Restricted-zone encroachment borders
  const borderCols = Math.min(7, Math.max(1, input.restrictStage * 2 + (input.restrictedCount >= 6 ? 1 : 0)));
  for (let y = 0; y < H; y += 1) {
    for (let dx = 0; dx < borderCols; dx += 1) {
      const density = (borderCols - dx) / (borderCols + 1);
      if (rng() < density * 0.68) put(dx, y, rng() < 0.45 ? '░' : '▒', 'red');
      if (rng() < density * 0.68) put(W - 1 - dx, y, rng() < 0.45 ? '░' : '▒', 'red');
    }
  }

  // Layer 4: Combat flare sparks proportional to casualty / phase intensity
  const sparkCount = Math.min(16, Math.max(input.phase === 'combo' || input.phase === 'duel' ? 8 : 1, input.kills));
  const glyphs = ['*', '+', '×', '※'];
  for (let i = 0; i < sparkCount; i += 1) {
    const sx = 9 + Math.floor(rng() * (W - 18));
    const sy = 2 + Math.floor(rng() * 8);
    const existing = grid[sy]?.[sx]?.ch;
    if (existing === ' ' || existing === '.' || existing === '/') {
      put(sx, sy, glyphs[i % glyphs.length], i % 3 === 0 ? 'amb' : 'red');
    }
  }

  const copy = buildStampAndCopy(input, landmarkInfo.label);
  const seedCode = `SEED #${input.roundNum}-K${String(input.kills).padStart(2, '0')}-Z${input.restrictStage}-${weatherInfo.code}${landmarkInfo.code}`;

  return {
    seedCode,
    stamp: copy.stamp,
    headline: copy.headline,
    lead: copy.lead,
    caption: copy.caption,
    rows: grid,
  };
}

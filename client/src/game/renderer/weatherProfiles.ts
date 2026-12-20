import { wrapDelta } from './math';

export interface WeatherAmbientSpec {
  color: number;
  alpha: number;
}

export interface WeatherSunbeamSpec {
  color: number;
  alpha: number;
  count: number;
  angleDeg: number;
}

export interface WeatherMistSpec {
  color: number;
  alpha: number;
  count: number;
  speedX: number;
  speedY: number;
  scaleMin: number;
  scaleMax: number;
  innerLeakAlpha: number;
}

export interface WeatherEdgeCloudSpec {
  color: number;
  alpha: number;
  count: number;
  speedX: number;
  edgeInsetPct: number;
}

export interface WeatherStreakSpec {
  count: number;
  color: number;
  outerAlpha: number;
  innerAlphaMult: number;
  speedPx: number;
  angleDeg: number;
  lenMin: number;
  lenMax: number;
  widthPx: number;
}

export interface WeatherDriftSpec {
  count: number;
  spriteKind: 'snow' | 'orb';
  color: number;
  altColor?: number;
  outerAlpha: number;
  innerAlphaMult: number;
  vx: number;
  vy: number;
  swayAmp: number;
  swayFreq: number;
  sizeMin: number;
  sizeMax: number;
  additive?: boolean;
}

export interface WeatherLightningSpec {
  color: number;
  minIntervalSec: number;
  maxIntervalSec: number;
  edgeGlowAlpha: number;
  boltAlpha: number;
}

export interface WeatherAuroraSpec {
  colorA: number;
  colorB: number;
  alpha: number;
}

export interface WeatherProfile {
  id: number;
  fogTint: number;
  ambientTint?: WeatherAmbientSpec;
  sunbeams?: WeatherSunbeamSpec;
  outerMist?: WeatherMistSpec;
  edgeClouds?: WeatherEdgeCloudSpec;
  streaks?: WeatherStreakSpec;
  drifts?: WeatherDriftSpec;
  lightning?: WeatherLightningSpec;
  aurora?: WeatherAuroraSpec;
}

// Mirrors server/internal/engine/state.go weatherNames (0..18).
export const WEATHER_PROFILES: Record<number, WeatherProfile> = {
  0: {
    id: 0,
    fogTint: 0x020306,
    ambientTint: { color: 0xfff3c4, alpha: 0.035 },
    sunbeams: { color: 0xffe8a3, alpha: 0.18, count: 3, angleDeg: 32 },
  },
  1: {
    id: 1,
    fogTint: 0x03050a,
    ambientTint: { color: 0xffe89e, alpha: 0.055 },
    sunbeams: { color: 0xffde73, alpha: 0.26, count: 4, angleDeg: 32 },
  },
  2: {
    id: 2,
    fogTint: 0x06090f,
    ambientTint: { color: 0x94a3b8, alpha: 0.04 },
    edgeClouds: { color: 0xd8e2ee, alpha: 0.26, count: 7, speedX: 14, edgeInsetPct: 0.08 },
  },
  3: {
    id: 3,
    fogTint: 0x050912,
    ambientTint: { color: 0x64748b, alpha: 0.055 },
    edgeClouds: { color: 0x8ea0b5, alpha: 0.32, count: 8, speedX: 22, edgeInsetPct: 0.09 },
    streaks: { count: 95, color: 0xbad5f2, outerAlpha: 0.50, innerAlphaMult: 0.24, speedPx: 540, angleDeg: 104, lenMin: 18, lenMax: 30, widthPx: 2.2 },
  },
  4: {
    id: 4,
    fogTint: 0x050a14,
    ambientTint: { color: 0x334155, alpha: 0.095 },
    edgeClouds: { color: 0x3b4d63, alpha: 0.44, count: 10, speedX: 36, edgeInsetPct: 0.11 },
    streaks: { count: 195, color: 0xa5ccf5, outerAlpha: 0.66, innerAlphaMult: 0.22, speedPx: 820, angleDeg: 108, lenMin: 28, lenMax: 48, widthPx: 2.8 },
    lightning: { color: 0xcbe4ff, minIntervalSec: 7.5, maxIntervalSec: 13.0, edgeGlowAlpha: 0.10, boltAlpha: 0.74 },
  },
  5: {
    id: 5,
    fogTint: 0x060b14,
    ambientTint: { color: 0x334155, alpha: 0.09 },
    edgeClouds: { color: 0x334155, alpha: 0.46, count: 10, speedX: 62, edgeInsetPct: 0.12 },
    streaks: { count: 180, color: 0x9ec5eb, outerAlpha: 0.58, innerAlphaMult: 0.22, speedPx: 980, angleDeg: 128, lenMin: 34, lenMax: 58, widthPx: 2.6 },
  },
  6: {
    id: 6,
    fogTint: 0x040812,
    ambientTint: { color: 0x1e293b, alpha: 0.11 },
    edgeClouds: { color: 0x2c394d, alpha: 0.48, count: 10, speedX: 34, edgeInsetPct: 0.11 },
    streaks: { count: 205, color: 0x9ec4f0, outerAlpha: 0.68, innerAlphaMult: 0.22, speedPx: 860, angleDeg: 110, lenMin: 30, lenMax: 50, widthPx: 2.9 },
    lightning: { color: 0xdbeafe, minIntervalSec: 4.5, maxIntervalSec: 8.5, edgeGlowAlpha: 0.14, boltAlpha: 0.88 },
  },
  7: {
    id: 7,
    fogTint: 0x09111d,
    ambientTint: { color: 0xdbeafe, alpha: 0.045 },
    edgeClouds: { color: 0xcbd5e1, alpha: 0.24, count: 6, speedX: 12, edgeInsetPct: 0.08 },
    drifts: { count: 115, spriteKind: 'snow', color: 0xf1f5f9, outerAlpha: 0.82, innerAlphaMult: 0.26, vx: -22, vy: 58, swayAmp: 22, swayFreq: 1.4, sizeMin: 6, sizeMax: 15 },
  },
  8: {
    id: 8,
    fogTint: 0x1b2733,
    ambientTint: { color: 0xcbd5e1, alpha: 0.04 },
    outerMist: { color: 0xe6eff8, alpha: 0.26, count: 16, speedX: 14, speedY: 6, scaleMin: 0.95, scaleMax: 1.55, innerLeakAlpha: 0.02 },
  },
  9: {
    id: 9,
    fogTint: 0x2b3947,
    ambientTint: { color: 0xe2e8f0, alpha: 0.06 },
    outerMist: { color: 0xf8fafc, alpha: 0.50, count: 26, speedX: 20, speedY: 8, scaleMin: 1.15, scaleMax: 1.95, innerLeakAlpha: 0.04 },
  },
  10: {
    id: 10,
    fogTint: 0x0d1f15,
    ambientTint: { color: 0x10b981, alpha: 0.075 },
    outerMist: { color: 0x6ee7b7, alpha: 0.28, count: 16, speedX: 12, speedY: -8, scaleMin: 1.0, scaleMax: 1.6, innerLeakAlpha: 0.02 },
  },
  11: {
    id: 11,
    fogTint: 0x090f17,
    ambientTint: { color: 0x475569, alpha: 0.08 },
    edgeClouds: { color: 0x475569, alpha: 0.42, count: 9, speedX: 78, edgeInsetPct: 0.11 },
    streaks: { count: 135, color: 0xcbd5e1, outerAlpha: 0.45, innerAlphaMult: 0.22, speedPx: 920, angleDeg: 142, lenMin: 32, lenMax: 56, widthPx: 2.2 },
  },
  12: {
    id: 12,
    fogTint: 0x162230,
    ambientTint: { color: 0xbfdbfe, alpha: 0.07 },
    edgeClouds: { color: 0x94a3b8, alpha: 0.38, count: 9, speedX: 55, edgeInsetPct: 0.10 },
    outerMist: { color: 0xe2e8f0, alpha: 0.24, count: 14, speedX: -52, speedY: 22, scaleMin: 1.0, scaleMax: 1.6, innerLeakAlpha: 0.02 },
    streaks: { count: 95, color: 0xe2e8f0, outerAlpha: 0.40, innerAlphaMult: 0.20, speedPx: 640, angleDeg: 132, lenMin: 26, lenMax: 46, widthPx: 2.2 },
    drifts: { count: 145, spriteKind: 'snow', color: 0xf8fafc, outerAlpha: 0.85, innerAlphaMult: 0.24, vx: -185, vy: 115, swayAmp: 18, swayFreq: 2.2, sizeMin: 6, sizeMax: 15 },
  },
  13: {
    id: 13,
    fogTint: 0x09111e,
    ambientTint: { color: 0x93c5fd, alpha: 0.065 },
    edgeClouds: { color: 0x64748b, alpha: 0.38, count: 8, speedX: 34, edgeInsetPct: 0.10 },
    drifts: { count: 78, spriteKind: 'orb', color: 0xdbeafe, outerAlpha: 0.85, innerAlphaMult: 0.26, vx: -68, vy: 420, swayAmp: 4, swayFreq: 1.0, sizeMin: 5, sizeMax: 9, additive: false },
  },
  14: {
    id: 14,
    fogTint: 0x0b0a1c,
    ambientTint: { color: 0x7c3aed, alpha: 0.08 },
    edgeClouds: { color: 0x3b2d63, alpha: 0.36, count: 8, speedX: 40, edgeInsetPct: 0.10 },
    streaks: { count: 72, color: 0x67e8f9, outerAlpha: 0.52, innerAlphaMult: 0.24, speedPx: 760, angleDeg: 102, lenMin: 22, lenMax: 40, widthPx: 2.4 },
    lightning: { color: 0xa78bfa, minIntervalSec: 4.8, maxIntervalSec: 9.0, edgeGlowAlpha: 0.12, boltAlpha: 0.82 },
  },
  15: {
    id: 15,
    fogTint: 0x221910,
    ambientTint: { color: 0xd97706, alpha: 0.075 },
    outerMist: { color: 0xf59e0b, alpha: 0.22, count: 14, speedX: 24, speedY: 9, scaleMin: 0.9, scaleMax: 1.5, innerLeakAlpha: 0.02 },
    drifts: { count: 75, spriteKind: 'orb', color: 0xfbbf24, altColor: 0xfde68a, outerAlpha: 0.60, innerAlphaMult: 0.26, vx: 38, vy: 28, swayAmp: 14, swayFreq: 1.2, sizeMin: 4, sizeMax: 9, additive: true },
  },
  16: {
    id: 16,
    fogTint: 0x161029,
    ambientTint: { color: 0x9333ea, alpha: 0.07 },
    aurora: { colorA: 0xa855f7, colorB: 0x22d3ee, alpha: 0.18 },
  },
  17: {
    id: 17,
    fogTint: 0x081626,
    ambientTint: { color: 0x0ea5e9, alpha: 0.055 },
    aurora: { colorA: 0x34d399, colorB: 0x38bdf8, alpha: 0.30 },
  },
  18: {
    id: 18,
    fogTint: 0x101324,
    ambientTint: { color: 0xf472b6, alpha: 0.05 },
    drifts: { count: 60, spriteKind: 'orb', color: 0xf9a8d4, altColor: 0x93c5fd, outerAlpha: 0.84, innerAlphaMult: 0.34, vx: 12, vy: -32, swayAmp: 24, swayFreq: 1.1, sizeMin: 9, sizeMax: 19, additive: true },
  },
};

export function getWeatherProfile(weatherId: number): WeatherProfile {
  return WEATHER_PROFILES[weatherId] ?? WEATHER_PROFILES[0];
}

// Indoor facilities (0.22): enclosed buildings block direct rain/snow/lightning while keeping mild fog tone.
const INDOOR_MAP_IDS = new Set<number>([5, 6, 11, 19, 27, 28, 30, 31, 32, 34]);
// Semi-indoor campus/school areas (0.72): mixed courtyards and covered corridors soften outdoor precipitation.
const SEMI_INDOOR_MAP_IDS = new Set<number>([2, 14, 17, 21]);

export function getMapWeatherExposure(mapId: number): number {
  if (INDOOR_MAP_IDS.has(mapId)) return 0.22;
  if (SEMI_INDOOR_MAP_IDS.has(mapId)) return 0.72;
  return 1.0;
}

export function lerpHexColor(a: number, b: number, t: number): number {
  const k = Math.max(0, Math.min(1, t));
  const ar = (a >> 16) & 0xff;
  const ag = (a >> 8) & 0xff;
  const ab = a & 0xff;
  const br = (b >> 16) & 0xff;
  const bg = (b >> 8) & 0xff;
  const bb = b & 0xff;
  const rr = Math.round(ar + (br - ar) * k);
  const rg = Math.round(ag + (bg - ag) * k);
  const rb = Math.round(ab + (bb - ab) * k);
  return (rr << 16) | (rg << 8) | rb;
}

function smoothstep01(x: number): number {
  const c = Math.max(0, Math.min(1, x));
  return c * c * (3 - 2 * c);
}

/**
 * Matches FogPass sector-cone vision radius calculation so weather attenuation
 * tracks both the circular FOV and sniper/club directional sector cone.
 */
export function effectiveVisionRadiusAtPoint(
  dx: number,
  dy: number,
  baseR: number,
  bonusR: number,
  hasSector: boolean,
  aimYaw: number,
  halfRad: number,
): number {
  if (!hasSector || bonusR <= baseR) return baseR;
  const ang = Math.atan2(dy, dx);
  const d = Math.abs(wrapDelta(ang - aimYaw, Math.PI * 2));
  const coneBlend = Math.max(0.08, halfRad * 0.16);
  let sectorFrac = 0;
  if (d <= halfRad - coneBlend) {
    sectorFrac = 1;
  } else if (d < halfRad + coneBlend) {
    sectorFrac = smoothstep01(1 - (d - (halfRad - coneBlend)) / (2 * coneBlend));
  }
  return baseR + (bonusR - baseR) * sectorFrac;
}

export function computeVisionWeatherFactor(
  px: number,
  py: number,
  selfX: number,
  selfY: number,
  baseR: number,
  bonusR: number,
  hasSector: boolean,
  aimYaw: number,
  halfRad: number,
  innerAlphaMult: number,
): number {
  const dx = px - selfX;
  const dy = py - selfY;
  const rEff = effectiveVisionRadiusAtPoint(dx, dy, baseR, bonusR, hasSector, aimYaw, halfRad);
  const dist = Math.hypot(dx, dy);
  const innerEdge = rEff * 0.78;
  const outerEdge = rEff * 1.12;
  if (dist <= innerEdge) return innerAlphaMult;
  if (dist >= outerEdge) return 1.0;
  const t = smoothstep01((dist - innerEdge) / Math.max(1, outerEdge - innerEdge));
  return innerAlphaMult + (1.0 - innerAlphaMult) * t;
}

export function computeOuterMistFactor(
  px: number,
  py: number,
  selfX: number,
  selfY: number,
  baseR: number,
  bonusR: number,
  hasSector: boolean,
  aimYaw: number,
  halfRad: number,
  innerLeakAlpha: number,
): number {
  const dx = px - selfX;
  const dy = py - selfY;
  const rEff = effectiveVisionRadiusAtPoint(dx, dy, baseR, bonusR, hasSector, aimYaw, halfRad);
  const dist = Math.hypot(dx, dy);
  const innerEdge = rEff * 0.88;
  const outerEdge = rEff * 1.28;
  if (dist <= innerEdge) return innerLeakAlpha;
  if (dist >= outerEdge) return 1.0;
  const t = smoothstep01((dist - innerEdge) / Math.max(1, outerEdge - innerEdge));
  return innerLeakAlpha + (1.0 - innerLeakAlpha) * t;
}

import { ref } from 'vue';

export type WeatherQualityMode = 'off' | 'simple' | 'full';

const STORAGE_KEY = 'dts2d_weather_quality';

export const weatherQuality = ref<WeatherQualityMode>('full');
export const prefersReducedMotion = ref<boolean>(false);

let mediaBound = false;

function isValidMode(val: string | null): val is WeatherQualityMode {
  return val === 'off' || val === 'simple' || val === 'full';
}

export function initWeatherSettings(): WeatherQualityMode {
  if (typeof window !== 'undefined' && window.matchMedia && !mediaBound) {
    mediaBound = true;
    const mql = window.matchMedia('(prefers-reduced-motion: reduce)');
    prefersReducedMotion.value = mql.matches;
    const onChange = (ev: MediaQueryListEvent) => {
      prefersReducedMotion.value = ev.matches;
    };
    if (typeof mql.addEventListener === 'function') {
      mql.addEventListener('change', onChange);
    }
  }

  let mode: WeatherQualityMode = prefersReducedMotion.value ? 'simple' : 'full';
  try {
    if (typeof window !== 'undefined') {
      const saved = window.localStorage.getItem(STORAGE_KEY);
      if (isValidMode(saved)) {
        mode = saved;
      }
    }
  } catch {
    // ignore storage failures in private browsing
  }
  weatherQuality.value = mode;
  return mode;
}

export function setWeatherQuality(mode: WeatherQualityMode): void {
  weatherQuality.value = mode;
  try {
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(STORAGE_KEY, mode);
    }
  } catch {
    // ignore storage failures in private browsing
  }
}

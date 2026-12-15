import { ref } from 'vue';

export type AppRoutePath =
  | '/'
  | '/entry'
  | '/game'
  | '/register'
  | '/profile'
  | '/map'
  | '/news'
  | '/alive'
  | '/winner'
  | '/rank'
  | '/messages'
  | '/help/intro'
  | '/help/mix'
  | '/help/map'
  | '/help/npc'
  | '/help/items'
  | '/help/calculator'
  | '/vnworld'
  | '/record'
  | '/admin'
  | '/dev';

const VALID_ROUTES = new Set<string>([
  '/',
  '/entry',
  '/game',
  '/register',
  '/profile',
  '/map',
  '/news',
  '/alive',
  '/winner',
  '/rank',
  '/messages',
  '/help/intro',
  '/help/mix',
  '/help/map',
  '/help/npc',
  '/help/items',
  '/help/calculator',
  '/vnworld',
  '/record',
  '/admin',
  '/dev',
]);

function normalizePath(raw: string): AppRoutePath {
  const clean = raw.replace(/\/+$/, '') || '/';
  if (clean === '/help') return '/help/intro';
  if (VALID_ROUTES.has(clean)) return clean as AppRoutePath;
  return '/';
}

const BASE_TITLE = 'ACFUN大逃杀2D';

const ROUTE_TITLES: Record<AppRoutePath, string> = {
  '/': BASE_TITLE,
  '/entry': '进入战场',
  '/game': '实时战场',
  '/register': '账号注册',
  '/profile': '账号资料',
  '/map': '战场情报 · 战场地图',
  '/news': '战场情报 · 进行状况',
  '/alive': '战场情报 · 当前幸存',
  '/winner': '历代优胜',
  '/rank': '玩家排行榜',
  '/messages': '站内信箱',
  '/help/intro': '游戏帮助',
  '/help/mix': '合成表',
  '/help/map': '地图说明',
  '/help/npc': 'NPC 图鉴',
  '/help/items': '物品目录',
  '/help/calculator': '伤害计算器',
  '/vnworld': '平行世界',
  '/record': '历史战绩',
  '/admin': '管理后台',
  '/dev': '开发者工坊',
};

function syncDocumentTitle(path: AppRoutePath): void {
  const pageTitle = ROUTE_TITLES[path];
  document.title = !pageTitle || pageTitle === BASE_TITLE ? BASE_TITLE : `${pageTitle} · ${BASE_TITLE}`;
}

export const currentPath = ref<AppRoutePath>(normalizePath(window.location.pathname));
export const routeSearch = ref<string>(window.location.search || '');
syncDocumentTitle(currentPath.value);

export function navigateTo(
  path: AppRoutePath,
  query?: Record<string, string | number | undefined | null>,
): void {
  const normalized = normalizePath(path);
  let searchStr = '';
  if (query) {
    const params = new URLSearchParams();
    for (const [k, v] of Object.entries(query)) {
      if (v !== undefined && v !== null && String(v) !== '') {
        params.set(k, String(v));
      }
    }
    const qs = params.toString();
    if (qs) searchStr = `?${qs}`;
  }
  const targetUrl = `${normalized}${searchStr}`;
  if (`${window.location.pathname}${window.location.search}` !== targetUrl) {
    window.history.pushState({}, '', targetUrl);
  }
  currentPath.value = normalized;
  routeSearch.value = searchStr;
  syncDocumentTitle(normalized);
}

window.addEventListener('popstate', () => {
  const normalized = normalizePath(window.location.pathname);
  currentPath.value = normalized;
  routeSearch.value = window.location.search || '';
  syncDocumentTitle(normalized);
});

import { navigateTo } from '../../router';

export function mapRoomModeBadge(mode: string): string {
  if (mode === 'standard') return '大房间';
  if (mode === 'demo') return '练习房';
  return '快速模式';
}

export function openPlayerProfile(username: string): void {
  const clean = username.trim();
  if (!clean) return;
  navigateTo('/profile', { u: clean });
}

export function openWinnerList(): void {
  navigateTo('/winner');
}

export function openWinnerCmd(cmd: 'info' | 'news', gnum: number): void {
  navigateTo('/winner', { cmd, gnum });
}

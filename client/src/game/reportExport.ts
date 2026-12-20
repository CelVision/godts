import { buildReportLoadoutRows, formatElapsedMMSS, roomModeShortLabel } from './reportBuilder';
import type { InvestigationReportView } from './types';

function wrapCanvasLines(ctx: CanvasRenderingContext2D, text: string, maxW: number): string[] {
  const out: string[] = [];
  for (const para of String(text || '').split('\n')) {
    let cur = '';
    for (const ch of para) {
      const test = cur + ch;
      if (cur && ctx.measureText(test).width > maxW) {
        out.push(cur);
        cur = ch;
      } else {
        cur = test;
      }
    }
    out.push(cur);
  }
  return out;
}

function loadImageSafe(src: string): Promise<HTMLImageElement | null> {
  return new Promise((resolve) => {
    const img = new Image();
    img.crossOrigin = 'anonymous';
    img.onload = () => resolve(img);
    img.onerror = () => resolve(null);
    img.src = src;
  });
}

function stampLabelForReport(report: InvestigationReportView): { text: string; color: string } {
  if (report.kind === 'dissolve') return { text: '幻境解离 · 归档', color: '#0369a1' };
  if (report.kind === 'victory') return { text: '任务达成 · 归还', color: '#166534' };
  return { text: '已阵亡 · 记忆复原', color: '#b91c1c' };
}

function endingCodeBadge(report: InvestigationReportView): string {
  if (report.kind === 'death') return `STATE #${report.stateCode || 10}`;
  const m = String(report.endingType || '').match(/^end(\d+)/i);
  return m ? `END #${m[1]}` : 'ENDED';
}

function renderReportToCanvas(
  report: InvestigationReportView,
  manifestoText: string,
  avatarImg: HTMLImageElement | null,
  pairImg: HTMLImageElement | null,
): HTMLCanvasElement {
  const W = 1120;
  const isDeath = report.kind === 'death';
  const isDissolve = report.kind === 'dissolve';
  const memoLines = isDeath ? (report.comments ?? []) : [];
  const hasSticky = isDeath && memoLines.length > 0;
  const loadoutRows = buildReportLoadoutRows(report);
  const timelineItems = (report.timeline ?? []).slice(0, 8);
  const stamp = stampLabelForReport(report);

  const probe = document.createElement('canvas').getContext('2d')!;
  const memoW = 290;
  const memoPad = 18;
  let memoContentH = 44;
  const measuredMemo = memoLines.map((ln) => {
    const isE = ln.who === 'e';
    const tag = isE ? '【Ｅ】' : '【Ｐ】';
    probe.font = isE
      ? '600 17px "STXingkai", "FZShuti", "KaiTi", serif'
      : '700 15.5px "DFKai-SB", "STKaiti", "KaiTi", serif';
    const lines = wrapCanvasLines(probe, tag + ln.text, memoW - memoPad * 2);
    const lh = isE ? 23 : 22;
    memoContentH += lines.length * lh + 8;
    return { isE, lines, lh };
  });
  const memoH = Math.max(250, memoContentH + 14);

  const lw = 340;
  probe.font = '13.5px "FangSong", "Songti SC", serif';
  const narrLines = wrapCanvasLines(probe, report.narrative || '', lw - 28);
  const causeH = 56 + Math.max(1, narrLines.length) * 20 + 30;
  const leftBottom = 282 + causeH + 20 + 28 + 4 * 32 + 18 + 26 + 50;

  const rightTableBottom = 176 + 26 + loadoutRows.length * 28;
  const lowerTop = rightTableBottom + 24;
  const timelineH = 28 + Math.max(1, timelineItems.length) * 42 + 16;
  const sideBoxH = hasSticky ? memoH : 196;
  const rightBottom = lowerTop + Math.max(sideBoxH, timelineH);
  const H = Math.max(820, Math.max(leftBottom, rightBottom) + 64);

  const canvas = document.createElement('canvas');
  const scale = 2;
  canvas.width = W * scale;
  canvas.height = H * scale;
  const ctx = canvas.getContext('2d')!;
  ctx.scale(scale, scale);

  // Warm archival cotton paper
  ctx.fillStyle = '#f6f1e6';
  ctx.fillRect(0, 0, W, H);
  const crease = ctx.createLinearGradient(0, H * 0.47, 0, H * 0.5);
  crease.addColorStop(0, 'rgba(35,32,28,0)');
  crease.addColorStop(0.5, 'rgba(35,32,28,0.055)');
  crease.addColorStop(1, 'rgba(35,32,28,0)');
  ctx.fillStyle = crease;
  ctx.fillRect(0, H * 0.47, W, H * 0.03);

  // Double border frame
  ctx.strokeStyle = '#23201c';
  ctx.lineWidth = 3;
  ctx.strokeRect(24, 24, W - 48, H - 48);
  ctx.lineWidth = 1;
  ctx.strokeRect(30, 30, W - 60, H - 60);

  // Header
  ctx.textAlign = 'center';
  ctx.fillStyle = '#766d60';
  ctx.font = '600 11px ui-monospace, Menlo, Consolas, monospace';
  const serial = report.matchId ? `#${report.matchId}` : 'LOCAL-SNAPSHOT';
  ctx.fillText(`TEMPORAL ENVOY ARCHIVE // MEMORY REWIND REPORT ${serial}`, W / 2, 62);
  ctx.fillStyle = '#1e1b18';
  ctx.font = '700 32px "Vonwaon16px", "FusionPixel12px", "Songti SC", serif';
  ctx.fillText('时空特使 · 记忆回溯调查报告', W / 2, 102);
  ctx.strokeStyle = '#23201c';
  ctx.lineWidth = 2;
  ctx.beginPath(); ctx.moveTo(52, 122); ctx.lineTo(W - 52, 122); ctx.stroke();
  ctx.lineWidth = 1;
  ctx.beginPath(); ctx.moveTo(52, 126); ctx.lineTo(W - 52, 126); ctx.stroke();

  // Slanted rubber stamp
  ctx.save();
  ctx.translate(W - 148, 86);
  ctx.rotate(-0.12);
  ctx.fillStyle = 'rgba(246,241,230,0.85)';
  ctx.fillRect(-92, -20, 184, 38);
  ctx.strokeStyle = stamp.color;
  ctx.lineWidth = 2.8;
  ctx.strokeRect(-92, -20, 184, 38);
  ctx.lineWidth = 1;
  ctx.strokeRect(-96, -24, 192, 46);
  ctx.fillStyle = stamp.color;
  ctx.font = '700 16px "Vonwaon16px", "Songti SC", serif';
  ctx.textAlign = 'center';
  ctx.fillText(stamp.text, 0, 5);
  ctx.restore();

  // Left column: Identity + Cause + Metrics + NPC tiers
  ctx.textAlign = 'left';
  const lx = 52;
  ctx.fillStyle = '#fffdf8';
  ctx.fillRect(lx, 148, 114, 114);
  ctx.strokeStyle = 'rgba(35,32,28,0.35)';
  ctx.strokeRect(lx, 148, 114, 114);
  if (avatarImg && avatarImg.complete && avatarImg.naturalWidth > 0) {
    ctx.drawImage(avatarImg, lx + 6, 154, 102, 102);
  } else {
    ctx.fillStyle = '#dcd5c6';
    ctx.fillRect(lx + 6, 154, 102, 102);
  }
  ctx.fillStyle = '#1e1b18';
  ctx.font = '700 17px "FangSong", "Songti SC", serif';
  ctx.fillText(report.actorName || '未知参展者', lx + 130, 178);
  ctx.fillStyle = '#166534';
  ctx.font = '700 12px "Microsoft YaHei", sans-serif';
  ctx.fillText(`[${report.activeTitle || '参展者'}]`, lx + 130, 204);
  ctx.fillStyle = '#4d463c';
  ctx.font = '14px "FangSong", "Songti SC", serif';
  ctx.fillText(`社团：${report.clubName || '无社团'}`, lx + 130, 230);
  const metaRight = report.matchId ? `#${report.matchId} · ${roomModeShortLabel(report.roomMode)}` : roomModeShortLabel(report.roomMode);
  ctx.fillText(`局次：${metaRight}`, lx + 130, 254);

  // Cause box
  let cy = 282;
  const accent = isDissolve ? '#0369a1' : isDeath ? '#b91c1c' : '#166534';
  const boxFill = isDissolve ? 'rgba(3,105,161,0.06)' : isDeath ? 'rgba(185,28,28,0.06)' : 'rgba(22,101,52,0.06)';
  const boxStroke = isDissolve ? 'rgba(3,105,161,0.5)' : isDeath ? 'rgba(185,28,28,0.5)' : 'rgba(22,101,52,0.5)';
  ctx.fillStyle = boxFill;
  ctx.fillRect(lx, cy, lw, causeH);
  ctx.strokeStyle = boxStroke;
  ctx.strokeRect(lx, cy, lw, causeH);
  ctx.fillStyle = accent;
  ctx.fillRect(lx, cy, 4, causeH);
  ctx.font = '700 11px "Microsoft YaHei", sans-serif';
  ctx.fillText(`${isDeath ? '死因记录' : '终局结局'}  ${endingCodeBadge(report)}`, lx + 14, cy + 20);
  ctx.font = '700 18px "Vonwaon16px", "Songti SC", serif';
  ctx.fillText(report.headline || (isDeath ? '莫名身亡' : '对局结束'), lx + 14, cy + 44);
  ctx.fillStyle = '#1e1b18';
  ctx.font = '13.5px "FangSong", "Songti SC", serif';
  (narrLines.length ? narrLines : ['（无详细叙述记录）']).forEach((line, idx) => {
    ctx.fillText(line, lx + 14, cy + 68 + idx * 20);
  });
  ctx.fillStyle = '#4d463c';
  ctx.font = '11.5px "FangSong", "Songti SC", serif';
  const subPieces = [`地点：${report.finalMapName || '未知'}`];
  if (report.weatherName) subPieces.push(`天气：${report.weatherName}`);
  if (isDeath && report.killerName) subPieces.push(`元凶：${report.killerName}`);
  ctx.fillText(subPieces.join(' · ').slice(0, 34), lx + 14, cy + causeH - 12);

  // Core metrics grid
  cy += causeH + 20;
  ctx.fillStyle = '#ece5d6';
  ctx.fillRect(lx, cy, lw, 28);
  ctx.strokeStyle = '#23201c';
  ctx.strokeRect(lx, cy, lw, 28);
  ctx.fillStyle = '#1e1b18';
  ctx.font = '700 13px "Vonwaon16px", "Songti SC", serif';
  ctx.fillText('核心调查统计', lx + 10, cy + 19);
  cy += 28;
  const nk = report.npcKills ?? { minion: 0, hologram: 0, artisan: 0, boss: 0, special: 0, total: 0 };
  const metrics: Array<[string, string]> = [
    ['存活时长', formatElapsedMMSS(report.survivalSec)],
    ['最终等级', `Lv.${report.level || 1}`],
    ['最高伤害', String(report.maxDamage || 0).replace(/\B(?=(\d{3})+(?!\d))/g, ',')],
    ['推倒 NPC', String(nk.total || 0)],
    ['击杀玩家', String(report.playerKills || 0)],
    ['持有金钱', `￥${report.money || 0}`],
    ['总输出', String(report.damageDealt || 0).replace(/\B(?=(\d{3})+(?!\d))/g, ',')],
    ['总承伤', String(report.damageTaken || 0).replace(/\B(?=(\d{3})+(?!\d))/g, ',')],
  ];
  ctx.strokeRect(lx, cy, lw, 4 * 32);
  metrics.forEach((m, i) => {
    const col = i % 2;
    const row = Math.floor(i / 2);
    const mx = lx + col * (lw / 2);
    const my = cy + row * 32;
    ctx.fillStyle = '#4d463c';
    ctx.font = '12.5px "Microsoft YaHei", sans-serif';
    ctx.fillText(m[0], mx + 10, my + 21);
    ctx.fillStyle = m[0] === '最高伤害' ? '#991b1b' : '#1e1b18';
    ctx.font = '700 14px ui-monospace, Menlo, Consolas, monospace';
    ctx.textAlign = 'right';
    ctx.fillText(m[1], mx + lw / 2 - 10, my + 21);
    ctx.textAlign = 'left';
  });

  // 5-tier NPC breakdown
  cy += 4 * 32 + 18;
  ctx.fillStyle = '#ece5d6';
  ctx.fillRect(lx, cy, lw, 26);
  ctx.strokeRect(lx, cy, lw, 26);
  ctx.fillStyle = '#1e1b18';
  ctx.font = '700 13px "Vonwaon16px", "Songti SC", serif';
  ctx.fillText(`推倒 NPC 分类明细  (合计 ${nk.total || 0})`, lx + 10, cy + 18);
  cy += 26;
  const tiers: Array<[string, number]> = [
    ['小兵', nk.minion || 0],
    ['全息', nk.hologram || 0],
    ['精英', nk.artisan || 0],
    ['首领', nk.boss || 0],
    ['特殊', nk.special || 0],
  ];
  ctx.strokeRect(lx, cy, lw, 50);
  tiers.forEach((t, i) => {
    const tx = lx + i * (lw / 5) + lw / 10;
    ctx.textAlign = 'center';
    ctx.fillStyle = '#766d60';
    ctx.font = '11px "Microsoft YaHei", sans-serif';
    ctx.fillText(t[0], tx, cy + 19);
    ctx.fillStyle = t[0] === '首领' ? '#991b1b' : '#1e1b18';
    ctx.font = '700 15px ui-monospace, Menlo, Consolas, monospace';
    ctx.fillText(String(t[1]), tx, cy + 40);
  });
  ctx.textAlign = 'left';

  // Right column: Loadout table
  const rx = 418;
  const rw = W - rx - 52;
  ctx.fillStyle = '#ece5d6';
  ctx.fillRect(rx, 148, rw, 28);
  ctx.strokeStyle = '#23201c';
  ctx.strokeRect(rx, 148, rw, 28);
  ctx.fillStyle = '#1e1b18';
  ctx.font = '700 13px "Vonwaon16px", "Songti SC", serif';
  ctx.fillText('终局装备与随身包裹', rx + 10, 167);

  const cols = [0, 56, 128, rw - 190, rw - 138, rw - 86, rw];
  let ty = 176;
  ctx.fillStyle = 'rgba(236,229,214,0.75)';
  ctx.fillRect(rx, ty, rw, 26);
  ctx.strokeRect(rx, ty, rw, 26);
  ctx.fillStyle = '#4d463c';
  ctx.font = '700 11.5px "Microsoft YaHei", sans-serif';
  ['槽位', '类别', '名称', '效', '耐', '词条'].forEach((h, i) => {
    ctx.textAlign = i === 2 ? 'left' : 'center';
    const px = i === 2 ? rx + cols[i] + 8 : rx + (cols[i] + cols[i + 1]) / 2;
    ctx.fillText(h, px, ty + 17);
  });
  ty += 26;
  loadoutRows.forEach((row) => {
    if (row.dividerBefore) {
      ctx.strokeStyle = '#23201c';
      ctx.beginPath(); ctx.moveTo(rx, ty); ctx.lineTo(rx + rw, ty); ctx.stroke();
    }
    ctx.fillStyle = 'rgba(255,253,248,0.62)';
    ctx.fillRect(rx, ty, rw, 28);
    ctx.strokeStyle = '#c6beae';
    ctx.beginPath(); ctx.moveTo(rx, ty + 28); ctx.lineTo(rx + rw, ty + 28); ctx.stroke();
    ctx.fillStyle = row.empty ? '#766d60' : '#1e1b18';
    const flagsTxt = row.flags.map((f) => f.label).join('·') || '—';
    const vals = [row.slotCode, row.kindLabel, row.name, row.effectText, row.stackText, flagsTxt];
    vals.forEach((txt, i) => {
      ctx.font = i === 3 || i === 4 || i === 0
        ? '600 12px ui-monospace, Menlo, Consolas, monospace'
        : i === 2 && !row.empty
          ? '700 12.5px "Microsoft YaHei", sans-serif'
          : '11.5px "Microsoft YaHei", sans-serif';
      ctx.textAlign = i === 2 ? 'left' : 'center';
      const px = i === 2 ? rx + cols[i] + 8 : rx + (cols[i] + cols[i + 1]) / 2;
      const clipped = txt.length > 14 && i === 2 ? `${txt.slice(0, 13)}…` : (i === 5 && txt.length > 8 ? `${txt.slice(0, 7)}…` : txt);
      ctx.fillText(clipped, px, ty + 18);
    });
    ty += 28;
  });
  ctx.strokeStyle = '#23201c';
  ctx.strokeRect(rx, 176, rw, ty - 176);

  // Lower right: Timeline + Sticky note (death only) or Manifesto (victory/dissolve)
  const tlW = rw - memoW - 24;
  const ly = ty + 24;
  ctx.textAlign = 'left';
  ctx.fillStyle = '#ece5d6';
  ctx.fillRect(rx, ly, tlW, 28);
  ctx.strokeRect(rx, ly, tlW, 28);
  ctx.fillStyle = '#1e1b18';
  ctx.font = '700 13px "Vonwaon16px", "Songti SC", serif';
  ctx.fillText('记忆回溯时间轴', rx + 10, ly + 19);
  const tly = ly + 28;
  ctx.strokeRect(rx, tly, tlW, Math.max(1, timelineItems.length) * 42 + 12);
  if (timelineItems.length === 0) {
    ctx.fillStyle = '#766d60';
    ctx.font = '12.5px "FangSong", "Songti SC", serif';
    ctx.fillText('（暂无该角色的进行状况电文摘要）', rx + 18, tly + 28);
  } else {
    timelineItems.forEach((item, idx) => {
      const yPos = tly + 24 + idx * 42;
      ctx.fillStyle = item.isFatal ? '#b91c1c' : '#4d463c';
      ctx.beginPath(); ctx.arc(rx + 14, yPos - 4, item.isFatal ? 4 : 3, 0, Math.PI * 2); ctx.fill();
      ctx.font = item.isFatal
        ? '700 12.5px "FangSong", "Songti SC", serif'
        : '12.5px "FangSong", "Songti SC", serif';
      const lineStr = `${formatElapsedMMSS(item.elapsedSec)}  ${item.text}`;
      wrapCanvasLines(ctx, lineStr, tlW - 36).slice(0, 2).forEach((ln, li) => {
        ctx.fillText(ln, rx + 26, yPos + li * 16);
      });
    });
  }

  const mx = rx + tlW + 24;
  if (hasSticky) {
    ctx.save();
    ctx.translate(mx + memoW / 2, ly + memoH / 2);
    ctx.rotate(-0.04);
    ctx.translate(-memoW / 2, -memoH / 2);
    ctx.fillStyle = '#fbf1bd';
    ctx.fillRect(0, 0, memoW, memoH);
    if (pairImg && pairImg.complete && pairImg.naturalWidth > 0) {
      ctx.save();
      ctx.beginPath(); ctx.rect(0, 0, memoW, memoH); ctx.clip();
      ctx.globalAlpha = 0.5;
      const drawW = memoW * 1.56;
      const drawH = drawW * (pairImg.naturalHeight / pairImg.naturalWidth);
      ctx.drawImage(pairImg, -memoW * 0.57, -memoW * 0.31, drawW, drawH);
      ctx.restore();
    }
    ctx.fillStyle = 'rgba(255,251,226,0.34)';
    ctx.fillRect(0, 0, memoW, memoH);
    ctx.strokeStyle = 'rgba(154,128,56,0.5)';
    ctx.strokeRect(0, 0, memoW, memoH);
    ctx.fillStyle = 'rgba(232,224,200,0.75)';
    ctx.fillRect(memoW / 2 - 36, -9, 72, 18);
    ctx.fillStyle = 'rgba(88,69,32,0.75)';
    ctx.font = '700 10.5px ui-monospace, Menlo, Consolas, monospace';
    ctx.fillText(`MEMO // E & P    D-${report.stateCode || 10}`, 14, 24);
    let my = 48;
    measuredMemo.forEach((blk) => {
      ctx.fillStyle = blk.isE ? '#9e0e0e' : '#0f3287';
      ctx.font = blk.isE
        ? '600 17px "STXingkai", "FZShuti", "KaiTi", serif'
        : '700 15.5px "DFKai-SB", "STKaiti", "KaiTi", serif';
      blk.lines.forEach((ln) => {
        ctx.fillText(ln, memoPad, my);
        my += blk.lh;
      });
      my += 8;
    });
    ctx.restore();
  } else {
    const mColor = isDissolve ? '#0369a1' : '#166534';
    const mBg = isDissolve ? 'rgba(224,242,254,0.36)' : 'rgba(220,252,231,0.32)';
    const mBorder = isDissolve ? 'rgba(3,105,161,0.55)' : 'rgba(22,101,52,0.55)';
    ctx.fillStyle = mBg;
    ctx.fillRect(mx, ly, memoW, 196);
    ctx.strokeStyle = mBorder;
    ctx.setLineDash([5, 4]);
    ctx.strokeRect(mx, ly, memoW, 196);
    ctx.setLineDash([]);
    ctx.fillStyle = mColor;
    ctx.font = '700 13px "Vonwaon16px", "Songti SC", serif';
    ctx.fillText('胜者宣言 · 归档留名', mx + 12, ly + 24);
    const body = (manifestoText || report.manifesto || '').trim() || '（暂无宣言）';
    ctx.fillStyle = '#1e1b18';
    ctx.font = '14px "STKaiti", "KaiTi", serif';
    wrapCanvasLines(ctx, body, memoW - 24).slice(0, 6).forEach((ln, i) => {
      ctx.fillText(ln, mx + 12, ly + 56 + i * 22);
    });
  }

  return canvas;
}

export async function exportInvestigationReportPng(
  report: InvestigationReportView,
  opts: { manifestoText?: string } = {},
): Promise<void> {
  const avatarSrc = `/img/${report.avatar || 'f_0.gif'}`;
  const isDeath = report.kind === 'death' && (report.comments?.length ?? 0) > 0;
  const [avatarImg, pairImg] = await Promise.all([
    loadImageSafe(avatarSrc),
    isDeath ? loadImageSafe('/assets/ui/dossier/ep_pair_light.png') : Promise.resolve(null),
  ]);
  const canvas = renderReportToCanvas(report, opts.manifestoText ?? '', avatarImg, pairImg);
  const tag =
    report.kind === 'dissolve'
      ? '终局报告_幻境解离'
      : report.kind === 'victory'
        ? `终局报告_${report.headline || '胜利'}`
        : `调查报告_${report.headline || '阵亡'}`;
  const serial = report.matchId ? `#${report.matchId}_` : '';
  const filename = `${tag}_${serial}${report.actorName || 'player'}.png`.replace(/[\\/:*?"<>|]/g, '_');

  await new Promise<void>((resolve) => {
    canvas.toBlob((blob) => {
      if (blob) {
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = filename;
        document.body.appendChild(a);
        a.click();
        a.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      }
      resolve();
    }, 'image/png');
  });
}

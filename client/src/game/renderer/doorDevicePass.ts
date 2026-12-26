import { Assets, Container, Graphics, Sprite, Text, TextStyle, type Texture } from 'pixi.js';
import type { DeviceView, DoorView, WorldSnapshot } from '../types';
import { fieldKeys } from '../fieldKeys';
import { doorOutline } from './doorOutline';
import { setTextIfChanged, setTintIfChanged } from './objectPool';

interface DoorEntry {
  sprite: Sprite;
  label: Text;
  slideProgress: number;
}

interface DeviceEntry {
  sprite: Sprite;
  label: Text;
}

const DOOR_ASSET_PATHS: Record<string, { closed: string; open?: string }> = {
  'device.m00.void_gate': {
    closed: '/assets/devices/door_m00_void_gate_closed.png',
    open: '/assets/devices/door_m00_void_gate_open.png',
  },
  'device.m01.airlock_door': {
    closed: '/assets/devices/door_m01_airlock_closed.png',
    open: '/assets/devices/door_m01_airlock_open.png',
  },
  'device.m02.school_door': {
    closed: '/assets/devices/door_m02_school_door_closed.png',
    open: '/assets/devices/door_m02_school_door_open.png',
  },
  'device.m21.blast_door': {
    closed: '/assets/devices/door_m21_blast_door_closed.png',
    open: '/assets/devices/door_m21_blast_door_open.png',
  },
  'device.m21.blast_door_lg': {
    closed: '/assets/devices/door_m21_blast_door_closed.png',
    open: '/assets/devices/door_m21_blast_door_open.png',
  },
  'device.m16.cabin_wood_door': {
    closed: '/assets/devices/door_m16_cabin_wood_door_closed.png',
    open: '/assets/devices/door_m16_cabin_wood_door_open.png',
  },
  'device.m17.academy_door': {
    closed: '/assets/devices/door_m17_academy_door_closed.png',
    open: '/assets/devices/door_m17_academy_door_open.png',
  },
  'device.m17.academy_gate': {
    closed: '/assets/devices/door_m17_academy_door_closed.png',
    open: '/assets/devices/door_m17_academy_door_open.png',
  },
  'device.m18.showa_door': {
    closed: '/assets/devices/door_m18_showa_door_closed.png',
    open: '/assets/devices/door_m18_showa_door_open.png',
  },
  'device.m19.auto_glass_door': {
    closed: '/assets/devices/door_m19_auto_glass_door_closed.png',
    open: '/assets/devices/door_m19_auto_glass_door_open.png',
  },
  'device.m19.outer_glass_door': {
    closed: '/assets/devices/door_m19_auto_glass_door_closed.png',
    open: '/assets/devices/door_m19_auto_glass_door_open.png',
  },
  'device.m20.town_door': {
    closed: '/assets/devices/door_m20_town_door_closed.png',
    open: '/assets/devices/door_m20_town_door_open.png',
  },
  'device.m11.office_door': {
    closed: '/assets/devices/door_m11_office_door_closed.png',
    open: '/assets/devices/door_m11_office_door_open.png',
  },
  'device.m12.sliding_shoji_door': {
    closed: '/assets/devices/door_m12_sliding_shoji_closed.png',
    open: '/assets/devices/door_m12_sliding_shoji_open.png',
  },
  'device.m14.school_door': {
    closed: '/assets/devices/door_m14_school_door_closed.png',
    open: '/assets/devices/door_m14_school_door_open.png',
  },
  'device.m03.timber_door': {
    closed: '/assets/devices/door_m03_timber_door_closed.png',
    open: '/assets/devices/door_m03_timber_door_open.png',
  },
  'device.m25.fairy_cottage_door': {
    closed: '/assets/devices/door_m25_fairy_cottage_door_closed.png',
    open: '/assets/devices/door_m25_fairy_cottage_door_open.png',
  },
  'device.m05.blast_door': {
    closed: '/assets/devices/prop_m05_blast_door_closed.png',
    open: '/assets/devices/prop_m05_blast_door_open.png',
  },
  'prop.m05.blast_door': {
    closed: '/assets/props/prop_m05_blast_door_closed.png',
    open: '/assets/props/prop_m05_blast_door_open.png',
  },
  'device.m28.blast_door': {
    closed: '/assets/devices/prop_m05_blast_door_closed.png',
    open: '/assets/devices/prop_m05_blast_door_open.png',
  },
  'device.m30.blast_door': {
    closed: '/assets/devices/prop_m05_blast_door_closed.png',
    open: '/assets/devices/prop_m05_blast_door_open.png',
  },
  'prop.m32.scp_blast_door': {
    closed: '/assets/props/prop_m32_scp_blast_door_closed.png',
    open: '/assets/props/prop_m32_scp_blast_door_open.png',
  },
  'landmark.m06.wrought_iron_gate': {
    closed: '/assets/devices/landmark_m06_wrought_iron_gate.png',
  },
  'prop.m19.auto_glass_door': {
    closed: '/assets/devices/door_m19_auto_glass_door_closed.png',
    open: '/assets/devices/door_m19_auto_glass_door_open.png',
  },
};

const DEVICE_ASSET_PATHS: Record<string, string> = {
  'landmark.m00.supply_terminal': '/assets/devices/landmark_m00_supply_terminal.png',
  'prop.m00.turret_pad': '/assets/devices/prop_m00_turret_pad.png',
  'prop.m01.pulse_pylon': '/assets/devices/prop_m01_pulse_pylon.png',
  'landmark.m02.vending_machine': '/assets/devices/landmark_m02_vending_machine.png',
  'landmark.m05.cipher_safe': '/assets/devices/landmark_m05_cipher_safe.png',
  'prop.m05.defense_turret_node': '/assets/devices/prop_m05_defense_turret_node.png',
  'prop.m06.youkai_ward_node': '/assets/devices/prop_m06_youkai_ward_node.png',
  'prop.m09.pitfall_rune_tile': '/assets/devices/prop_m09_pitfall_rune_tile.png',
  'landmark.m11.meal_ticket_machine': '/assets/devices/landmark_m11_meal_ticket_machine.png',
  'prop.m11.booby_trap_plate': '/assets/devices/prop_m11_booby_trap_plate.png',
  'landmark.m12.peach_vending_machine': '/assets/devices/landmark_m12_peach_vending_machine.png',
  'prop.m16.bear_trap': '/assets/devices/prop_m16_bear_trap.png',
  'prop.m17.academy_defense_node': '/assets/devices/prop_m17_academy_defense_node.png',
  'landmark.m19.pc_link_terminal': '/assets/devices/landmark_m19_pc_link_terminal.png',
  'prop.m21.defense_line_turret': '/assets/devices/prop_m21_defense_line_turret.png',
  'landmark.m32.breach_master_button': '/assets/props/landmark_m32_breach_master_button.png',
  'landmark.m32.scp294_main_machine': '/assets/props/landmark_m32_scp294_main_machine.png',
  'landmark.m33.kagari_phantom': '/assets/props/landmark_m33_kagari_phantom.png',
  'landmark.m34.valhalla_central_shrine': '/assets/props/landmark_m34_valhalla_central_shrine.png',
};

/**
 * Renders switchable doors (blast dual-state PNG swap + iron/glass horizontal slide animation)
 * and interactive landmark devices (e.g. m32 big red breach-all button) with lazy texture caching.
 */
export class DoorDevicePass {
  private readonly gfx = new Graphics();
  private readonly spriteLayer = new Container();
  private readonly labelLayer = new Container();
  private readonly texCache = new Map<string, Texture | 'loading' | null>();
  private readonly doorEntries = new Map<string, DoorEntry>();
  private readonly deviceEntries = new Map<string, DeviceEntry>();
  private readonly activeIds = new Set<string>();
  private readonly labelStyle = new TextStyle({
    fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
    fontSize: 10,
    fontWeight: 'bold',
    fill: 0xffffff,
    stroke: { color: 0x020617, width: 2 },
  });
  private dpr = 1;

  constructor(parentLayer: Container) {
    parentLayer.addChild(this.gfx);
    parentLayer.addChild(this.spriteLayer);
    parentLayer.addChild(this.labelLayer);
  }

  setDpr(dpr: number): void {
    this.dpr = Math.min(2, Math.max(1, dpr));
    for (const e of this.doorEntries.values()) e.label.resolution = this.dpr;
    for (const e of this.deviceEntries.values()) e.label.resolution = this.dpr;
  }

  /** Reports whether all requested door/device textures finished loading. */
  isSettled(): boolean {
    for (const v of this.texCache.values()) {
      if (v === 'loading') return false;
    }
    return true;
  }

  private getTexture(path: string | undefined): Texture | null {
    if (!path) return null;
    const cached = this.texCache.get(path);
    if (cached && cached !== 'loading') return cached;
    if (cached === undefined) {
      this.texCache.set(path, 'loading');
      void Assets.load<Texture>(path)
        .then((tex) => {
          this.texCache.set(path, tex ?? null);
        })
        .catch(() => {
          this.texCache.set(path, null);
        });
    }
    return null;
  }

  private createLabel(): Text {
    const t = new Text({ text: '', style: this.labelStyle });
    t.anchor.set(0.5, 1);
    t.resolution = this.dpr;
    t.visible = false;
    this.labelLayer.addChild(t);
    return t;
  }

  sync(
    snap: WorldSnapshot,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    dtSec: number,
    nowSec: number,
    exactRenderedAssets?: ReadonlySet<string>,
  ): void {
    this.gfx.clear();
    this.syncDoors(snap.doors ?? [], snap.nearDoorId ?? '', toScreenX, toScreenY, ppm, dtSec);
    this.syncDevices(snap.devices ?? [], snap.nearDeviceId ?? '', toScreenX, toScreenY, ppm, nowSec, exactRenderedAssets);
  }

  private syncDoors(
    doors: DoorView[],
    nearDoorId: string,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    dtSec: number,
  ): void {
    this.activeIds.clear();
    const step = Math.min(1, Math.max(0.08, dtSec * 7.5));

    for (let i = 0; i < doors.length; i++) {
      const dr = doors[i];
      this.activeIds.add(dr.id);
      let entry = this.doorEntries.get(dr.id);
      if (!entry) {
        const sprite = new Sprite();
        sprite.anchor.set(0.5);
        this.spriteLayer.addChild(sprite);
        entry = { sprite, label: this.createLabel(), slideProgress: dr.open ? 1 : 0 };
        this.doorEntries.set(dr.id, entry);
      }

      const target = dr.open ? 1 : 0;
      entry.slideProgress += (target - entry.slideProgress) * step;
      if (Math.abs(target - entry.slideProgress) < 0.005) entry.slideProgress = target;

      const cx = toScreenX(dr.x + dr.w * 0.5);
      const cy = toScreenY(dr.y + dr.h * 0.5);
      const pw = dr.w * ppm;
      const ph = dr.h * ppm;
      const horiz = dr.w >= dr.h;
      const isNear = dr.id === nearDoorId;

      const assets = dr.prefabId ? DOOR_ASSET_PATHS[dr.prefabId] : undefined;
      const hasOpenTex = Boolean(assets?.open);
      const tex = this.getTexture(dr.open && hasOpenTex ? assets?.open : assets?.closed);
      const p = dr.points?.length === 4 ? dr.points : undefined;
      const slide = hasOpenTex ? 0 : entry.slideProgress * 0.85;
      const ox = slide * (p ? (p[1].x - p[0].x) * ppm : horiz ? pw : 0);
      const oy = slide * (p ? (p[1].y - p[0].y) * ppm : horiz ? 0 : ph);

      if (tex) {
        entry.sprite.texture = tex;
        entry.sprite.visible = true;
        entry.sprite.position.set(cx + ox, cy + oy);
        const lw = p ? Math.hypot(p[1].x - p[0].x, p[1].y - p[0].y) * ppm : horiz ? pw : ph;
        const lh = p ? Math.hypot(p[2].x - p[1].x, p[2].y - p[1].y) * ppm : horiz ? ph : pw;
        entry.sprite.scale.set(lw / Math.max(1, tex.width), lh / Math.max(1, tex.height));
        entry.sprite.rotation = p ? Math.atan2(p[1].y - p[0].y, p[1].x - p[0].x) : horiz ? 0 : Math.PI * 0.5;
        entry.sprite.alpha = dr.open && !hasOpenTex ? 0.62 : 1.0;
        setTintIfChanged(entry.sprite, 0xffffff);
      } else {
        entry.sprite.visible = false;
        const fill = dr.deviceKind === 'door_glass' ? 0x67e8f9 : dr.deviceKind === 'door_iron' ? 0x64748b : 0x334155;
        const alpha = dr.deviceKind === 'door_glass' ? 0.45 : 0.92;
        if (!dr.open || !hasOpenTex) {
          doorOutline(this.gfx, dr, cx + ox, cy + oy, ppm)
            .fill({ color: fill, alpha: dr.open ? 0.35 : alpha })
            .stroke({ color: dr.open ? 0x4ade80 : dr.locked ? 0xf87171 : 0xfbbf24, width: 1.5, alpha: 0.95 });
        }
      }

      if (isNear) {
        const strokeCol = dr.open ? 0x4ade80 : dr.locked ? 0xf87171 : 0xfef08a;
        doorOutline(this.gfx, dr, cx + ox, cy + oy, ppm).stroke({ color: strokeCol, width: 2, alpha: 0.88 });
        entry.label.visible = true;
        entry.label.position.set(cx, cy - Math.max(ph * 0.5, 10) - 6);
        setTextIfChanged(entry.label, '按[' + fieldKeys.value.F + ']' + (dr.open ? '关闭' : dr.locked ? '解锁' : '打开'));
        setTintIfChanged(entry.label, dr.open ? 0x86efac : dr.locked ? 0xfca5a5 : 0xfef08a);
      } else {
        entry.label.visible = false;
      }
    }

    for (const [id, entry] of this.doorEntries.entries()) {
      if (!this.activeIds.has(id)) {
        entry.sprite.destroy();
        entry.label.destroy();
        this.doorEntries.delete(id);
      }
    }
  }

  private syncDevices(
    devices: DeviceView[],
    nearDeviceId: string,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    nowSec: number,
    exactRenderedAssets?: ReadonlySet<string>,
  ): void {
    this.activeIds.clear();
    const pulse = 0.5 + 0.5 * Math.sin(nowSec * 4.2);

    for (let i = 0; i < devices.length; i++) {
      const dev = devices[i];
      this.activeIds.add(dev.id);
      let entry = this.deviceEntries.get(dev.id);
      if (!entry) {
        const sprite = new Sprite();
        sprite.anchor.set(0.5);
        this.spriteLayer.addChild(sprite);
        entry = { sprite, label: this.createLabel() };
        this.deviceEntries.set(dev.id, entry);
      }

      const cx = toScreenX(dev.x + dev.w * 0.5);
      const cy = toScreenY(dev.y + dev.h * 0.5);
      const pw = Math.max(12, dev.w * ppm);
      const ph = Math.max(12, dev.h * ppm);
      const isNear = dev.id === nearDeviceId;
      const isBtn = dev.deviceKind === 'landmark_button';

      const assetPath = dev.prefabId ? DEVICE_ASSET_PATHS[dev.prefabId] : undefined;
      const assetBase = assetPath ? assetPath.slice(assetPath.lastIndexOf('/') + 1) : '';
      const alreadyInExact = Boolean(assetBase && exactRenderedAssets?.has(assetBase));
      const tex = alreadyInExact ? null : this.getTexture(assetPath);
      if (tex) {
        entry.sprite.texture = tex;
        entry.sprite.visible = true;
        entry.sprite.position.set(cx, cy);
        entry.sprite.width = pw;
        entry.sprite.height = ph;
        entry.sprite.alpha = dev.deviceKind === 'landmark_event' && dev.prefabId?.includes('kagari') ? 0.85 : 1.0;
      } else {
        entry.sprite.visible = false;
        if (!alreadyInExact) {
          const fill = isBtn ? 0xdc2626 : dev.deviceKind === 'landmark_vending' ? 0x0ea5e9 : 0x475569;
          this.gfx.circle(cx, cy, Math.max(8, Math.min(pw, ph) * 0.48)).fill({ color: fill, alpha: 0.88 }).stroke({ color: 0xf8fafc, width: 1.5, alpha: 0.8 });
        }
      }

      if (isBtn && dev.state !== 'triggered') {
        const rad = Math.max(pw, ph) * 0.56 + pulse * 5;
        this.gfx.circle(cx, cy, rad).stroke({ color: 0xef4444, width: 2.0, alpha: 0.42 + pulse * 0.35 });
      } else if (isNear) {
        this.gfx.circle(cx, cy, Math.max(pw, ph) * 0.58 + 3).stroke({ color: 0xfef08a, width: 2.0, alpha: 0.9 });
      }

      if (isNear) {
        entry.label.visible = true;
        entry.label.position.set(cx, cy - ph * 0.5 - 6);
        setTextIfChanged(entry.label, `按[${fieldKeys.value.F}]${dev.verb || '交互'}`);
        setTintIfChanged(entry.label, isBtn ? 0xfca5a5 : 0xfef08a);
      } else {
        entry.label.visible = false;
      }
    }

    for (const [id, entry] of this.deviceEntries.entries()) {
      if (!this.activeIds.has(id)) {
        entry.sprite.destroy();
        entry.label.destroy();
        this.deviceEntries.delete(id);
      }
    }
  }

  destroy(): void {
    for (const e of this.doorEntries.values()) {
      e.sprite.destroy();
      e.label.destroy();
    }
    this.doorEntries.clear();
    for (const e of this.deviceEntries.values()) {
      e.sprite.destroy();
      e.label.destroy();
    }
    this.deviceEntries.clear();
    this.gfx.destroy();
    this.spriteLayer.destroy({ children: true });
    this.labelLayer.destroy({ children: true });
  }
}

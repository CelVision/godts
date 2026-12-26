import { ACTION_ACTIVE, ACTION_ATTACK, ACTION_HOLD_ATTACK, ACTION_HOLD_MOBILITY, ACTION_MOBILITY_TAP } from './net';
import type { ActorView } from './types';

const CHARGE_CLASSES = new Set(['wp_club', 'wp_heavy_club', 'wp_gauntlet', 'wp_whip', 'wp_brick']);

type Weapon = Pick<ActorView, 'weaponKey' | 'weaponClass'> | undefined;

function reverseThrow(self: Weapon): boolean {
  return self?.weaponKey === 'WC' && self.weaponClass !== 'wb_default';
}

function firesOnRelease(self: Weapon): boolean {
  return reverseThrow(self) || (!!self?.weaponClass && CHARGE_CLASSES.has(self.weaponClass));
}

export function isFieldEditor(target: EventTarget | null): target is HTMLElement {
  if (!(target instanceof HTMLElement)) return false;
  if (target instanceof HTMLInputElement) {
    return !['button', 'checkbox', 'radio', 'range', 'submit', 'reset'].includes(target.type);
  }
  return target.tagName === 'SELECT' || target.tagName === 'TEXTAREA' || target.isContentEditable;
}

// One owner for keyboard, mouse and HUD holds. The next simulation step consumes
// taps once, even if the press and release both occurred between two steps.
export class ArenaControls {
  readonly keys = new Set<string>();
  ctrlTapPending = false;
  mouseDown = false;
  private hudMobility = false;
  private heldAttackSent = false;
  private reverseRelease = false;
  private taps = 0;

  get attacking(): boolean {
    return this.mouseDown || this.keys.has('KeyJ');
  }

  get moveX(): number {
    return Number(this.keys.has('KeyD') || this.keys.has('ArrowRight'))
      - Number(this.keys.has('KeyA') || this.keys.has('ArrowLeft'));
  }

  get moveY(): number {
    return Number(this.keys.has('KeyS') || this.keys.has('ArrowDown'))
      - Number(this.keys.has('KeyW') || this.keys.has('ArrowUp'));
  }

  reset(): void {
    this.keys.clear();
    this.ctrlTapPending = false;
    this.hudMobility = false;
    this.cancelAttack();
    this.taps = 0;
  }

  cancelAttack(): void {
    this.mouseDown = false;
    this.keys.delete('KeyJ');
    this.heldAttackSent = false;
    this.reverseRelease = false;
    this.taps &= ~ACTION_ATTACK;
  }

  pressAttack(source: 'keyboard' | 'mouse', self: Weapon): void {
    const alreadyHeld = this.attacking;
    if (source === 'keyboard') this.keys.add('KeyJ');
    else this.mouseDown = true;
    if (alreadyHeld) return;
    this.heldAttackSent = false;
    this.reverseRelease = false;
    if (!firesOnRelease(self)) this.taps |= ACTION_ATTACK;
  }

  releaseAttack(source: 'keyboard' | 'mouse', self: Weapon): void {
    if (source === 'keyboard') {
      if (!this.keys.delete('KeyJ')) return;
    } else {
      if (!this.mouseDown) return;
      this.mouseDown = false;
    }
    if (this.attacking) return;
    this.reverseRelease = reverseThrow(self);
    if (firesOnRelease(self) && !this.heldAttackSent) this.taps |= ACTION_ATTACK;
  }

  aimYaw(rawYaw: number, self: Weapon): number {
    if (!reverseThrow(self) || !(this.attacking || this.reverseRelease)) return rawYaw;
    return rawYaw > 0 ? rawYaw - Math.PI : rawYaw + Math.PI;
  }

  active(): void {
    this.taps |= ACTION_ACTIVE;
  }

  mobilityTap(): void {
    this.taps |= ACTION_MOBILITY_TAP;
  }

  setHudMobility(held: boolean): void {
    if (held && !this.hudMobility) this.mobilityTap();
    this.hudMobility = held;
  }

  consumeActions(): number {
    let bits = this.taps;
    this.taps = 0;
    if (this.hudMobility || this.keys.has('ShiftLeft') || this.keys.has('ShiftRight') || this.keys.has('Space')) {
      bits |= ACTION_HOLD_MOBILITY;
    }
    if (this.attacking) {
      bits |= ACTION_HOLD_ATTACK;
      this.heldAttackSent = true;
    }
    this.reverseRelease = false;
    return bits;
  }
}

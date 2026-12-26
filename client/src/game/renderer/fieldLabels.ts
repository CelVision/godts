// A small, reusable screen-space grid shared by the two Pixi passes. In gameplay
// we reserve portraits and health bars first, then names, then sensed loot.
// The workshop leaves this out so an author can still inspect every label.
const CELL = 4;
const ACTOR = 1;
const LOOT = 2;

export class FieldLabels {
  private cells = new Uint8Array(0);
  private cols = 0;
  private rows = 0;
  private readonly bar = { x: 0, y: 0 };

  begin(width: number, height: number): void {
    this.cols = Math.ceil(width / CELL);
    this.rows = Math.ceil(height / CELL);
    const length = this.cols * this.rows;
    if (this.cells.length < length) this.cells = new Uint8Array(length);
    else this.cells.fill(0, 0, length);
  }

  // The returned point is scratch storage for the immediate draw. An actor
  // directly below a higher priority portrait can carry its bar underneath.
  reserveActor(x: number, y: number, r: number): Readonly<{ x: number; y: number }> {
    const half = Math.max(19, r * 1.2);
    const bar = this.bar;
    bar.x = x;
    bar.y = y - r - 9;
    if (this.overlaps(x, bar.y, half, bar.y + 5, ACTOR)) {
      const direction = x < this.cols * CELL / 2 ? -1 : 1;
      for (let step = CELL; step <= half; step += CELL) {
        const candidate = x + step * direction;
        if (!this.overlaps(candidate, bar.y, half, bar.y + 5, ACTOR)) {
          bar.x = candidate;
          break;
        }
      }
      const below = y + r + 4;
      if (bar.x === x && !this.overlaps(x, below, half, below + 5, ACTOR)) bar.y = below;
    }
    this.mark(x, y - r, r, y + r, ACTOR);
    this.mark(bar.x, bar.y, half, bar.y + 5, ACTOR);
    return bar;
  }

  reserveLoot(x: number, y: number): boolean {
    const covered = this.overlaps(x, y - 10, 10, y + 10, ACTOR);
    this.mark(x, y - 10, 10, y + 10, LOOT);
    return covered;
  }

  // Labels are bottom-anchored. Estimate from glyph count, avoiding Pixi text measurement.
  claim(x: number, bottom: number, length: number, fontPx: number, loot = false): boolean {
    const half = length * fontPx * 0.5 + 2;
    const top = bottom - fontPx - 4;
    if (this.overlaps(x, top, half, bottom, ACTOR | LOOT)) return false;
    this.mark(x, top, half, bottom, loot ? LOOT : ACTOR);
    return true;
  }

  private overlaps(x: number, top: number, half: number, bottom: number, mask: number): boolean {
    const left = Math.max(0, Math.floor((x - half) / CELL));
    const right = Math.min(this.cols, Math.ceil((x + half) / CELL));
    const end = Math.min(this.rows, Math.ceil(bottom / CELL));
    for (let j = Math.max(0, Math.floor(top / CELL)); j < end; j++) {
      const row = j * this.cols;
      for (let i = left; i < right; i++) {
        if (this.cells[row + i] & mask) return true;
      }
    }
    return false;
  }

  private mark(x: number, top: number, half: number, bottom: number, mask: number): void {
    const left = Math.max(0, Math.floor((x - half) / CELL));
    const right = Math.min(this.cols, Math.ceil((x + half) / CELL));
    const end = Math.min(this.rows, Math.ceil(bottom / CELL));
    for (let j = Math.max(0, Math.floor(top / CELL)); j < end; j++) {
      const row = j * this.cols;
      for (let i = left; i < right; i++) this.cells[row + i] |= mask;
    }
  }
}

#!/usr/bin/env python3
"""
Production art engine for DTS-2D items, weapons, armor, accessories, and projectiles.

Subcommands:
  run-shard <spec.json> [--workers 2] [--skip-existing] [--only k1,k2]
  merge-shards [--shards-dir scratch/art_work/shards]

Guarantees:
- Never prints or logs API keys.
- Never lets subagents directly mutate server/data/{item_icons,projectile_sprites}.json.
- Uses adaptive empty-gutter valley finding for 2x2 and 2x1 slicing so soft glow halos never clip.
- Enforces corner transparency, pixel fill bounds, PCA angle detection/lossless 1024px calibration.
- Enforces unique iconId, unique templateId, file existence, and poison-disguise parity on merge.
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import io
import json
import math
import os
import re
import sys
import time
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path
from typing import Any

import numpy as np
from PIL import Image, ImageDraw, ImageFont

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
if hasattr(sys.stderr, "reconfigure"):
    sys.stderr.reconfigure(encoding="utf-8", errors="replace")

REPO_ROOT = Path(__file__).resolve().parents[2]
DATA_DIR = REPO_ROOT / "server" / "data"
ASSETS_DIR = REPO_ROOT / "client" / "public" / "assets"
RAW_ROOT = REPO_ROOT / "scratch" / "art_work" / "raw"
REF_BOARD_DIR = REPO_ROOT / "scratch" / "art_work" / "ref_boards"
SHARDS_OUT_DIR = REPO_ROOT / "scratch" / "art_work" / "shards"
SHEETS_OUT_DIR = Path(
    r"C:\Users\david\.gemini\antigravity\brain\da75d71c-3685-48fc-8fe6-0f763a6e6df4\art_sheets"
)

ITEM_ICONS_JSON = DATA_DIR / "item_icons.json"
PROJECTILE_SPRITES_JSON = DATA_DIR / "projectile_sprites.json"

FINAL_SIZE = 128
PAD_PX = 6
TARGET_SPAN = FINAL_SIZE - PAD_PX * 2
DEFAULT_MODEL = "gpt-image-2.6-sunburst"
ICON_ID_RE = re.compile(r"^[a-z0-9_]+$")

NORMAL_SUPPLY_KINDS = {"HH", "HS", "HB", "HR", "HM", "HT"}
POISON_SUPPLY_KINDS = {"PH", "PS", "PB", "PR", "PM", "PT", "PH2", "PB2", "PS2"}


def redact(text: str) -> str:
    s = str(text or "")
    s = re.sub(r"sk-[A-Za-z0-9_-]+", "sk-***", s)
    s = re.sub(r"uak_[A-Za-z0-9_-]+", "uak_***", s)
    return s


def load_kedaya_config() -> dict[str, str]:
    cfg_path = Path.home() / ".kedaya" / "config.json"
    file_cfg: dict[str, Any] = {}
    if cfg_path.exists():
        file_cfg = json.loads(cfg_path.read_text(encoding="utf-8"))
    base_url = (os.environ.get("KEDAYA_BASE_URL") or file_cfg.get("baseUrl") or "https://kedaya.ai/v1").rstrip("/")
    api_key = os.environ.get("KEDAYA_API_KEY") or file_cfg.get("apiKey") or ""
    model = file_cfg.get("defaultModel") or DEFAULT_MODEL
    if not api_key:
        raise RuntimeError(f"missing API key (checked KEDAYA_API_KEY and {cfg_path})")
    return {"base_url": base_url, "api_key": api_key, "model": str(model)}


def resolve_ref_path(p: str) -> Path:
    pp = Path(p)
    if pp.is_absolute():
        return pp
    return REPO_ROOT / pp


def build_ref_board(ref_paths: list[Path], out_path: Path) -> Path:
    imgs = [Image.open(p).convert("RGBA") for p in ref_paths]
    cell_h = 512
    resized = []
    gap = 24
    total_w = 0
    for im in imgs:
        ratio = cell_h / max(1, im.height)
        nw = max(128, min(768, int(round(im.width * ratio))))
        resized.append(im.resize((nw, cell_h), Image.Resampling.LANCZOS))
        total_w += nw
    total_w += gap * (len(resized) - 1)
    canvas = Image.new("RGBA", (total_w + 32, cell_h + 32), (245, 245, 248, 255))
    x = 16
    for im in resized:
        canvas.alpha_composite(im, (x, 16))
        x += im.width + gap
    out_path.parent.mkdir(parents=True, exist_ok=True)
    canvas.save(out_path, "PNG")
    return out_path


def _multipart_encode(fields: list[tuple[str, str]], files: list[tuple[str, str, bytes, str]]) -> tuple[bytes, str]:
    boundary = "----dts2dart" + hashlib.md5(f"{time.time_ns()}".encode()).hexdigest()
    buf = io.BytesIO()
    for k, v in fields:
        buf.write(f"--{boundary}\r\n".encode("utf-8"))
        buf.write(f'Content-Disposition: form-data; name="{k}"\r\n\r\n'.encode("utf-8"))
        buf.write(v.encode("utf-8"))
        buf.write(b"\r\n")
    for field_name, filename, content, ctype in files:
        buf.write(f"--{boundary}\r\n".encode("utf-8"))
        buf.write(
            f'Content-Disposition: form-data; name="{field_name}"; filename="{filename}"\r\n'.encode("utf-8")
        )
        buf.write(f"Content-Type: {ctype}\r\n\r\n".encode("utf-8"))
        buf.write(content)
        buf.write(b"\r\n")
    buf.write(f"--{boundary}--\r\n".encode("utf-8"))
    return buf.getvalue(), f"multipart/form-data; boundary={boundary}"


def _extract_image_bytes(raw_json: dict[str, Any]) -> bytes:
    data = raw_json.get("data") or []
    if not data:
        raise RuntimeError("empty data array from image API")
    entry = data[0]
    if entry.get("b64_json"):
        return base64.b64decode(entry["b64_json"])
    if entry.get("url"):
        with urllib.request.urlopen(entry["url"], timeout=120) as resp:
            return resp.read()
    raise RuntimeError("missing b64_json and url in API response")


def call_kedaya_image(
    cfg: dict[str, str],
    prompt: str,
    out_png: Path,
    ref_paths: list[Path] | None = None,
    model: str | None = None,
    size: str = "1024x1024",
    quality: str = "high",
    retries: int = 3,
) -> Path:
    use_model = model or cfg["model"]
    out_png.parent.mkdir(parents=True, exist_ok=True)
    last_err: Exception | None = None

    for attempt in range(retries + 1):
        try:
            if not ref_paths:
                payload = {
                    "model": use_model,
                    "prompt": prompt,
                    "size": size,
                    "n": 1,
                    "quality": quality,
                    "background": "transparent",
                    "output_format": "png",
                }
                req = urllib.request.Request(
                    f"{cfg['base_url']}/images/generations",
                    data=json.dumps(payload).encode("utf-8"),
                    headers={
                        "Authorization": f"Bearer {cfg['api_key']}",
                        "Content-Type": "application/json",
                    },
                    method="POST",
                )
                with urllib.request.urlopen(req, timeout=180) as resp:
                    img_bytes = _extract_image_bytes(json.loads(resp.read().decode("utf-8")))
            else:
                def _post_edit(paths: list[Path], field_name: str) -> bytes:
                    fields = [
                        ("model", use_model),
                        ("prompt", prompt),
                        ("size", size),
                        ("quality", quality),
                        ("background", "transparent"),
                        ("output_format", "png"),
                    ]
                    files = [(field_name, p.name, p.read_bytes(), "image/png") for p in paths]
                    body, ctype = _multipart_encode(fields, files)
                    req = urllib.request.Request(
                        f"{cfg['base_url']}/images/edits",
                        data=body,
                        headers={
                            "Authorization": f"Bearer {cfg['api_key']}",
                            "Content-Type": ctype,
                        },
                        method="POST",
                    )
                    with urllib.request.urlopen(req, timeout=180) as resp:
                        return _extract_image_bytes(json.loads(resp.read().decode("utf-8")))

                if len(ref_paths) == 1:
                    img_bytes = _post_edit(ref_paths, "image")
                else:
                    try:
                        img_bytes = _post_edit(ref_paths, "image[]")
                    except urllib.error.HTTPError as he:
                        if he.code not in (400, 415, 422):
                            raise
                        board_path = REF_BOARD_DIR / f"{out_png.stem}_refs.png"
                        build_ref_board(ref_paths, board_path)
                        print(f"  [fallback] multi-image[] HTTP {he.code} -> board {board_path.name}")
                        img_bytes = _post_edit([board_path], "image")

            out_png.write_bytes(img_bytes)
            print(f"  [ok] {out_png.name} ({len(img_bytes)} B)", flush=True)
            return out_png
        except Exception as exc:
            is_policy = False
            sleep_sec = min(30.0, 2.5 * (2 ** attempt))
            if isinstance(exc, urllib.error.HTTPError):
                try:
                    err_body = redact(exc.read().decode("utf-8", errors="ignore")[:360])
                except Exception:
                    err_body = ""
                err_msg = f"HTTP {exc.code}: {err_body}"
                if "content_policy_violation" in err_body:
                    is_policy = True
                elif exc.code == 429:
                    sleep_sec = min(45.0, 6.0 * (attempt + 1))
            else:
                err_msg = redact(str(exc))
            last_err = RuntimeError(err_msg)
            print(f"  [retry {attempt+1}/{retries+1}] {out_png.name}: {err_msg}", flush=True)
            if is_policy and attempt >= 1:
                break
            if attempt < retries:
                time.sleep(sleep_sec)

    assert last_err is not None
    raise last_err


def find_best_valley(img: Image.Image, horizontal: bool, search_radius: int = 56, alpha_thresh: int = 24) -> tuple[int, int]:
    """Finds the cleanest cutline near the image midpoint inside +/-search_radius."""
    alpha = np.asarray(img.convert("RGBA"))[:, :, 3]
    size = alpha.shape[0] if horizontal else alpha.shape[1]
    mid = size // 2
    lo = max(16, mid - search_radius)
    hi = min(size - 16, mid + search_radius)
    if horizontal:
        counts = (alpha[lo:hi, :] > alpha_thresh).sum(axis=1)
        alpha_sums = alpha[lo:hi, :].astype(np.int64).sum(axis=1)
    else:
        counts = (alpha[:, lo:hi] > alpha_thresh).sum(axis=0)
        alpha_sums = alpha[:, lo:hi].astype(np.int64).sum(axis=0)

    offsets = np.abs(np.arange(lo, hi) - mid)
    # Prefer zero solid-pixel leak, then lowest total alpha, then closest to exact midpoint
    order = np.lexsort((offsets, alpha_sums, counts))
    best_idx = int(order[0])
    return lo + best_idx, int(counts[best_idx])


def measure_pca_angle_deg(img: Image.Image) -> float | None:
    arr = np.asarray(img.convert("RGBA"))
    ys, xs = np.where(arr[:, :, 3] > 28)
    if len(xs) < 20:
        return None
    pts = np.stack([xs.astype(np.float64), ys.astype(np.float64)], axis=1)
    pts -= pts.mean(axis=0, keepdims=True)
    cov = np.cov(pts, rowvar=False)
    eigvals, eigvecs = np.linalg.eigh(cov)
    if eigvals[1] <= 1e-6 or (eigvals[1] / max(eigvals[0], 1e-6)) < 1.35:
        return None
    vx, vy = float(eigvecs[0, 1]), float(eigvecs[1, 1])
    ang = math.degrees(math.atan2(vy, vx))
    while ang > 90.0:
        ang -= 180.0
    while ang < -90.0:
        ang += 180.0
    return ang


def _norm_delta_deg(delta: float) -> float:
    d = delta
    while d > 90.0:
        d -= 180.0
    while d < -90.0:
        d += 180.0
    return d


def process_and_qa_tile(
    tile: Image.Image,
    out_webp: Path,
    angle_policy: str = "exempt",
    proj_tight_tol: bool = False,
) -> dict[str, Any]:
    rgba = tile.convert("RGBA")
    arr = np.asarray(rgba)
    alpha = arr[:, :, 3]

    corners = [
        int(alpha[:5, :5].max()),
        int(alpha[:5, -5:].max()),
        int(alpha[-5:, :5].max()),
        int(alpha[-5:, -5:].max()),
    ]
    corners_ok = all(c <= 12 for c in corners)
    fill_ratio = int((alpha > 12).sum()) / max(1, alpha.size)

    expected_deg: float | None = None
    measured_deg: float | None = measure_pca_angle_deg(rgba)
    calibrated_deg = 0.0
    angle_status = "exempt"
    working = rgba

    if angle_policy == "diag_45":
        expected_deg = -45.0
        tol, max_auto = 12.0, 32.0
        if measured_deg is None:
            angle_status = "pass"
        else:
            diff = _norm_delta_deg(measured_deg - expected_deg)
            if abs(diff) <= tol:
                angle_status = "pass"
            elif abs(diff) <= max_auto:
                calibrated_deg = round(diff, 2)
                working = rgba.rotate(diff, resample=Image.Resampling.BICUBIC, expand=True)
                angle_status = "calibrated"
            else:
                angle_status = "warn"
    elif angle_policy == "horiz_0":
        expected_deg = 0.0
        tol = 5.0 if proj_tight_tol else 8.0
        max_auto = 25.0
        if measured_deg is None:
            angle_status = "pass"
        else:
            diff = _norm_delta_deg(measured_deg - expected_deg)
            if abs(diff) <= tol:
                angle_status = "pass"
            elif abs(diff) <= max_auto:
                calibrated_deg = round(diff, 2)
                working = rgba.rotate(diff, resample=Image.Resampling.BICUBIC, expand=True)
                angle_status = "calibrated"
            else:
                angle_status = "warn"

    w_arr = np.asarray(working)
    mask = w_arr[:, :, 3] > 10
    if not mask.any():
        return {
            "cornersOk": False,
            "fillRatio": 0.0,
            "expectedAngleDeg": expected_deg,
            "measuredAngleDeg": None,
            "postAngleDeg": None,
            "calibratedDeg": None,
            "angleStatus": "warn",
            "qaOk": False,
            "error": "empty_transparent_tile",
        }
    ys, xs = np.where(mask)
    x0, x1 = int(xs.min()), int(xs.max()) + 1
    y0, y1 = int(ys.min()), int(ys.max()) + 1
    cropped = working.crop((x0, y0, x1, y1))

    cw, ch = cropped.size
    scale = TARGET_SPAN / max(1, max(cw, ch))
    nw = max(1, min(FINAL_SIZE - 2, int(round(cw * scale))))
    nh = max(1, min(FINAL_SIZE - 2, int(round(ch * scale))))
    resized = cropped.resize((nw, nh), Image.Resampling.LANCZOS)

    canvas = Image.new("RGBA", (FINAL_SIZE, FINAL_SIZE), (0, 0, 0, 0))
    canvas.alpha_composite(resized, ((FINAL_SIZE - nw) // 2, (FINAL_SIZE - nh) // 2))

    out_webp.parent.mkdir(parents=True, exist_ok=True)
    canvas.save(out_webp, "WEBP", quality=92, method=6)

    post_measured = measure_pca_angle_deg(canvas)
    qa_ok = corners_ok and (0.03 <= fill_ratio <= 0.92) and angle_status != "warn"
    return {
        "cornersOk": corners_ok,
        "fillRatio": round(fill_ratio, 3),
        "expectedAngleDeg": expected_deg,
        "measuredAngleDeg": round(measured_deg, 1) if measured_deg is not None else None,
        "postAngleDeg": round(post_measured, 1) if post_measured is not None else None,
        "calibratedDeg": calibrated_deg if calibrated_deg != 0.0 else None,
        "angleStatus": angle_status,
        "qaOk": qa_ok,
    }


def _draw_checkerboard(img: Image.Image, box: tuple[int, int, int, int], tile_sz: int = 10) -> None:
    x0, y0, x1, y1 = box
    draw = ImageDraw.Draw(img)
    for y in range(y0, y1, tile_sz):
        for x in range(x0, x1, tile_sz):
            col = (44, 52, 68, 255) if ((x - x0) // tile_sz + (y - y0) // tile_sz) % 2 == 0 else (26, 32, 44, 255)
            draw.rectangle([x, y, min(x1, x + tile_sz) - 1, min(y1, y + tile_sz) - 1], fill=col)


def _load_font(size: int) -> ImageFont.FreeTypeFont | ImageFont.ImageFont:
    for fp in (
        r"C:\Windows\Fonts\msyh.ttc",
        r"C:\Windows\Fonts\msyhbd.ttc",
        r"C:\Windows\Fonts\simhei.ttf",
        r"C:\Windows\Fonts\arial.ttf",
    ):
        if os.path.exists(fp):
            try:
                return ImageFont.truetype(fp, size)
            except Exception:
                continue
    return ImageFont.load_default()


def render_contact_sheets(shard_id: str, records: list[dict[str, Any]], page_size: int = 48) -> list[str]:
    SHEETS_OUT_DIR.mkdir(parents=True, exist_ok=True)
    if not records:
        return []
    font_title = _load_font(20)
    font_label = _load_font(12)
    font_small = _load_font(10)
    cols = 8
    cell_w, cell_h = 176, 198
    pad, header_h = 14, 72
    out_paths: list[str] = []

    pages = [records[i: i + page_size] for i in range(0, len(records), page_size)]
    for pi, chunk in enumerate(pages, start=1):
        rows = max(1, math.ceil(len(chunk) / cols))
        W = pad * 2 + cols * cell_w + (cols - 1) * 8
        H = header_h + pad + rows * cell_h + (rows - 1) * 8 + pad
        sheet = Image.new("RGBA", (W, H), (14, 18, 28, 255))
        draw = ImageDraw.Draw(sheet)

        ok_cnt = sum(1 for r in chunk if r.get("qa", {}).get("qaOk", True))
        warn_cnt = len(chunk) - ok_cnt
        draw.text((pad, 14), f"DTS-2D Art Shard: {shard_id}  (Page {pi}/{len(pages)})", fill=(248, 250, 252, 255), font=font_title)
        draw.text(
            (pad, 44),
            f"本页: {len(chunk)}  |  PASS: {ok_cnt}  |  WARN: {warn_cnt}  |  基准线: 青=-45° 黄=0°",
            fill=(52, 211, 153, 255) if warn_cnt == 0 else (251, 191, 36, 255),
            font=font_label,
        )

        for idx, rec in enumerate(chunk):
            r = idx // cols
            c = idx % cols
            x0 = pad + c * (cell_w + 8)
            y0 = header_h + r * (cell_h + 8)
            qa = rec.get("qa", {})
            qa_ok = qa.get("qaOk", True)
            border_col = (52, 211, 153, 170) if qa_ok else (244, 63, 94, 240)
            draw.rounded_rectangle([x0, y0, x0 + cell_w, y0 + cell_h], radius=6, fill=(22, 29, 44, 255), outline=border_col, width=1)

            bx0 = x0 + (cell_w - 128) // 2
            by0 = y0 + 8
            _draw_checkerboard(sheet, (bx0, by0, bx0 + 128, by0 + 128), 10)
            pol = rec.get("anglePolicy", "exempt")
            if pol == "diag_45":
                draw.line([(bx0 + 10, by0 + 118), (bx0 + 118, by0 + 10)], fill=(56, 189, 248, 170), width=1)
            elif pol == "horiz_0":
                draw.line([(bx0 + 8, by0 + 64), (bx0 + 120, by0 + 64)], fill=(250, 204, 21, 180), width=1)

            img_path = Path(rec["absPath"])
            if img_path.exists():
                spr = Image.open(img_path).convert("RGBA")
                sheet.alpha_composite(spr, (bx0, by0))

            chip = "WARN" if not qa_ok else ("CAL" if qa.get("angleStatus") == "calibrated" else "PASS")
            chip_col = (244, 63, 94, 255) if chip == "WARN" else ((250, 204, 21, 255) if chip == "CAL" else (16, 185, 129, 255))
            draw.rounded_rectangle([x0 + 6, y0 + 6, x0 + 42, y0 + 20], radius=3, fill=chip_col)
            draw.text((x0 + 10, y0 + 7), chip, fill=(10, 14, 22, 255), font=font_small)

            if rec.get("sharedCount", 1) > 1:
                draw.rounded_rectangle([x0 + cell_w - 42, y0 + 6, x0 + cell_w - 6, y0 + 20], radius=3, fill=(245, 158, 11, 255))
                draw.text((x0 + cell_w - 38, y0 + 7), f"1:{rec['sharedCount']}", fill=(15, 23, 42, 255), font=font_small)

            draw.text((x0 + 8, y0 + 140), rec["label"][:14], fill=(241, 245, 249, 255), font=font_label)
            draw.text((x0 + 8, y0 + 160), rec["id"][:24], fill=(148, 163, 184, 255), font=font_small)
            meas = qa.get("measuredAngleDeg")
            ang_txt = f"{meas}°" if meas is not None else "exempt"
            fill_txt = f"f={int((qa.get('fillRatio', 0)) * 100)}%"
            draw.text((x0 + 8, y0 + 177), f"{ang_txt}  {fill_txt}", fill=(125, 211, 252, 255) if qa_ok else (252, 165, 165, 255), font=font_small)

        out_p = SHEETS_OUT_DIR / f"{shard_id}_p{pi}.png"
        sheet.convert("RGB").save(out_p, "PNG")
        out_paths.append(str(out_p))
        print(f"[sheet] saved {out_p} ({W}x{H})", flush=True)
    return out_paths


def cmd_run_shard(args: argparse.Namespace) -> None:
    spec_path = Path(args.spec)
    spec = json.loads(spec_path.read_text(encoding="utf-8"))
    shard_id = spec["shardId"]
    jobs: list[dict[str, Any]] = spec.get("jobs", [])
    only_set = {x.strip() for x in args.only.split(",") if x.strip()}
    raw_dir = RAW_ROOT / shard_id
    raw_dir.mkdir(parents=True, exist_ok=True)
    SHARDS_OUT_DIR.mkdir(parents=True, exist_ok=True)

    cfg = load_kedaya_config()

    def _run_wave(wave_num: int) -> dict[str, str]:
        wave_jobs = [j for j in jobs if int(j.get("wave", 1)) == wave_num]
        to_gen = []
        for j in wave_jobs:
            raw_p = raw_dir / f"{j['key']}.png"
            if only_set:
                if j["key"] in only_set:
                    to_gen.append((j, raw_p))
            elif args.skip_existing and raw_p.exists():
                continue
            else:
                to_gen.append((j, raw_p))
        errors: dict[str, str] = {}
        if not to_gen:
            return errors
        print(f"=== [{shard_id}] Wave {wave_num}: {len(to_gen)} calls (workers={args.workers}) ===", flush=True)
        with ThreadPoolExecutor(max_workers=max(1, args.workers)) as pool:
            futs = {}
            for j, raw_p in to_gen:
                refs = [resolve_ref_path(r) for r in (j.get("refs") or [])] or None
                fut = pool.submit(
                    call_kedaya_image,
                    cfg,
                    j["prompt"],
                    raw_p,
                    refs,
                    j.get("model"),
                    j.get("size", "1024x1024"),
                    j.get("quality", "high"),
                )
                futs[fut] = j["key"]
            for fut in as_completed(futs):
                k = futs[fut]
                try:
                    fut.result()
                except Exception as exc:
                    errors[k] = redact(str(exc))
                    print(f"  [FAILED] {k}: {errors[k]}", flush=True)
        return errors

    failed_map: dict[str, str] = {}
    failed_map.update(_run_wave(1))
    failed_map.update(_run_wave(2))

    # Slice & QA all jobs that have a raw PNG
    item_entries: list[dict[str, Any]] = []
    proj_entries: list[dict[str, Any]] = []
    sheet_records: list[dict[str, Any]] = []

    for j in jobs:
        key = j["key"]
        raw_p = raw_dir / f"{key}.png"
        if not raw_p.exists():
            if key not in failed_map:
                failed_map[key] = "raw_png_missing"
            continue
        im = Image.open(raw_p).convert("RGBA")
        layout = j.get("layout", "solo")
        kind = j.get("kind", "items")

        if layout == "grid_2x2":
            thresh = 96 if kind == "projectiles" else 28
            cut_y, leak_h = find_best_valley(im, True, search_radius=60, alpha_thresh=thresh)
            cut_x, leak_v = find_best_valley(im, False, search_radius=60, alpha_thresh=thresh)
            if leak_h > 0 or leak_v > 0:
                print(f"  [WARN] {key} adaptive valley leak h={leak_h} v={leak_v} at ({cut_x},{cut_y})", flush=True)
            w, h = im.size
            quads = [
                im.crop((0, 0, cut_x, cut_y)),
                im.crop((cut_x, 0, w, cut_y)),
                im.crop((0, cut_y, cut_x, h)),
                im.crop((cut_x, cut_y, w, h)),
            ]
            for cell in j.get("cells", []):
                qidx = int(cell["quad"])
                tile = quads[qidx]
                if kind == "projectiles":
                    sp_key = cell["spriteKey"]
                    out_webp = ASSETS_DIR / "projectiles" / f"{sp_key}.webp"
                    qa = process_and_qa_tile(tile, out_webp, angle_policy=cell.get("anglePolicy", "exempt"), proj_tight_tol=True)
                    if leak_h > 0 or leak_v > 0:
                        qa["qaOk"] = False
                        qa["valleyLeak"] = {"h": leak_h, "v": leak_v}
                    proj_entries.append({
                        "spriteKey": sp_key,
                        "group": cell["group"],
                        "shape": cell["shape"],
                        "asset": f"projectiles/{sp_key}.webp",
                        "resolution": FINAL_SIZE,
                        "tintable": bool(cell.get("tintable", False)),
                        "nativeAngle": float(cell.get("nativeAngle", 0.0)),
                        "scale": float(cell.get("scale", 1.0)),
                        "spinRadPerSec": float(cell.get("spinRadPerSec", 0.0)),
                        "status": "draft",
                        "tier": cell.get("tier", "A"),
                        "note": cell.get("note", ""),
                    })
                    sheet_records.append({
                        "id": sp_key,
                        "label": cell.get("note") or sp_key,
                        "absPath": str(out_webp),
                        "anglePolicy": cell.get("anglePolicy", "exempt"),
                        "sharedCount": 1,
                        "qa": qa,
                    })
                else:
                    dom = cell.get("domain", j.get("domain", "special"))
                    ico_id = cell["iconId"]
                    rel_dir = f"items/custom/{dom}"
                    out_webp = ASSETS_DIR / rel_dir / f"{ico_id}.webp"
                    qa = process_and_qa_tile(tile, out_webp, angle_policy=cell.get("anglePolicy", "exempt"))
                    if leak_h > 0 or leak_v > 0:
                        qa["qaOk"] = False
                        qa["valleyLeak"] = {"h": leak_h, "v": leak_v}
                    entry: dict[str, Any] = {
                        "iconId": ico_id,
                        "asset": f"{rel_dir}/{ico_id}.webp",
                        "viewLayout": "grid_2x2",
                        "resolution": FINAL_SIZE,
                        "status": "draft",
                        "seriesId": cell.get("seriesId", ""),
                        "netaSource": cell.get("netaSource", ""),
                        "anglePolicy": cell.get("anglePolicy", "exempt"),
                        "angleStatus": qa["angleStatus"],
                        "templateIds": cell["templateIds"],
                        "originNames": cell["originNames"],
                    }
                    if qa["expectedAngleDeg"] is not None:
                        entry["expectedAngleDeg"] = qa["expectedAngleDeg"]
                    if qa["measuredAngleDeg"] is not None:
                        entry["measuredAngleDeg"] = qa["measuredAngleDeg"]
                    if qa["calibratedDeg"] is not None:
                        entry["calibratedDeg"] = qa["calibratedDeg"]
                    item_entries.append(entry)
                    sheet_records.append({
                        "id": ico_id,
                        "label": cell["originNames"][0],
                        "absPath": str(out_webp),
                        "anglePolicy": cell.get("anglePolicy", "exempt"),
                        "sharedCount": len(cell["templateIds"]),
                        "qa": qa,
                    })
        elif layout == "dual_side_top":
            dom = j["domain"]
            ico_id = j["iconId"]
            rel_dir = f"items/custom/{dom}"
            cut_y, leak_h = find_best_valley(im, True, search_radius=60, alpha_thresh=28)
            w, h = im.size
            top_half = im.crop((0, 0, w, cut_y))
            bot_half = im.crop((0, cut_y, w, h))
            out_main = ASSETS_DIR / rel_dir / f"{ico_id}.webp"
            out_top = ASSETS_DIR / rel_dir / f"{ico_id}_top.webp"
            qa_main = process_and_qa_tile(top_half, out_main, angle_policy=j.get("anglePolicy", "horiz_0"))
            qa_top = process_and_qa_tile(bot_half, out_top, angle_policy=j.get("worldAnglePolicy", "horiz_0"))
            if leak_h > 0:
                qa_main["qaOk"] = False
                qa_top["qaOk"] = False
            entry = {
                "iconId": ico_id,
                "asset": f"{rel_dir}/{ico_id}.webp",
                "worldAsset": f"{rel_dir}/{ico_id}_top.webp",
                "viewLayout": "dual_side_top",
                "resolution": FINAL_SIZE,
                "status": "draft",
                "seriesId": j.get("seriesId", ""),
                "netaSource": j.get("netaSource", ""),
                "anglePolicy": j.get("anglePolicy", "horiz_0"),
                "angleStatus": qa_main["angleStatus"],
                "templateIds": j["templateIds"],
                "originNames": j["originNames"],
            }
            if j.get("npcOwnerIds"):
                entry["npcOwnerIds"] = j["npcOwnerIds"]
            if j.get("npcAvatarRef"):
                entry["npcAvatarRef"] = j["npcAvatarRef"]
            if qa_main["expectedAngleDeg"] is not None:
                entry["expectedAngleDeg"] = qa_main["expectedAngleDeg"]
            if qa_main["measuredAngleDeg"] is not None:
                entry["measuredAngleDeg"] = qa_main["measuredAngleDeg"]
            if qa_main["calibratedDeg"] is not None:
                entry["calibratedDeg"] = qa_main["calibratedDeg"]
            item_entries.append(entry)
            sheet_records.append({"id": ico_id, "label": f"{j['originNames'][0]}[侧]", "absPath": str(out_main), "anglePolicy": j.get("anglePolicy", "horiz_0"), "sharedCount": len(j["templateIds"]), "qa": qa_main})
            sheet_records.append({"id": f"{ico_id}_top", "label": f"{j['originNames'][0]}[俯]", "absPath": str(out_top), "anglePolicy": j.get("worldAnglePolicy", "horiz_0"), "sharedCount": len(j["templateIds"]), "qa": qa_top})
        else:
            dom = j["domain"]
            ico_id = j["iconId"]
            rel_dir = f"items/custom/{dom}"
            out_main = ASSETS_DIR / rel_dir / f"{ico_id}.webp"
            qa = process_and_qa_tile(im, out_main, angle_policy=j.get("anglePolicy", "exempt"))
            entry = {
                "iconId": ico_id,
                "asset": f"{rel_dir}/{ico_id}.webp",
                "viewLayout": "solo",
                "resolution": FINAL_SIZE,
                "status": "draft",
                "seriesId": j.get("seriesId", ""),
                "netaSource": j.get("netaSource", ""),
                "anglePolicy": j.get("anglePolicy", "exempt"),
                "angleStatus": qa["angleStatus"],
                "templateIds": j["templateIds"],
                "originNames": j["originNames"],
            }
            if j.get("npcOwnerIds"):
                entry["npcOwnerIds"] = j["npcOwnerIds"]
            if j.get("npcAvatarRef"):
                entry["npcAvatarRef"] = j["npcAvatarRef"]
            if qa["expectedAngleDeg"] is not None:
                entry["expectedAngleDeg"] = qa["expectedAngleDeg"]
            if qa["measuredAngleDeg"] is not None:
                entry["measuredAngleDeg"] = qa["measuredAngleDeg"]
            if qa["calibratedDeg"] is not None:
                entry["calibratedDeg"] = qa["calibratedDeg"]
            item_entries.append(entry)
            sheet_records.append({"id": ico_id, "label": j["originNames"][0], "absPath": str(out_main), "anglePolicy": j.get("anglePolicy", "exempt"), "sharedCount": len(j["templateIds"]), "qa": qa})

    sheet_paths = render_contact_sheets(shard_id, sheet_records, page_size=48)
    warn_items = [r["id"] for r in sheet_records if not r.get("qa", {}).get("qaOk", True)]
    out_summary = {
        "shardId": shard_id,
        "items": item_entries,
        "projectiles": proj_entries,
        "failedJobs": [{"key": k, "error": v} for k, v in sorted(failed_map.items())],
        "qaSummary": {
            "totalRendered": len(sheet_records),
            "passed": len(sheet_records) - len(warn_items),
            "warnCount": len(warn_items),
            "warnIds": warn_items,
            "contactSheets": sheet_paths,
        },
    }
    out_json = SHARDS_OUT_DIR / f"{shard_id}_out.json"
    out_json.write_text(json.dumps(out_summary, ensure_ascii=False, indent=2) + "\n", encoding="utf-8", newline="\n")
    print(f"[{shard_id}] DONE: items={len(item_entries)}, projectiles={len(proj_entries)}, failed={len(failed_map)}, warn={len(warn_items)}, sheets={len(sheet_paths)}", flush=True)
    if failed_map:
        print(f"[{shard_id}] FAILED JOBS: {list(failed_map.keys())}", flush=True)
    if warn_items:
        print(f"[{shard_id}] WARN IDS: {warn_items}", flush=True)


def cmd_merge_shards(args: argparse.Namespace) -> None:
    shards_dir = Path(args.shards_dir)
    base_items = json.loads(ITEM_ICONS_JSON.read_text(encoding="utf-8")).get("items", []) if ITEM_ICONS_JSON.exists() else []
    base_projs = json.loads(PROJECTILE_SPRITES_JSON.read_text(encoding="utf-8")).get("sprites", []) if PROJECTILE_SPRITES_JSON.exists() else []

    items_by_id: dict[str, dict[str, Any]] = {e["iconId"]: e for e in base_items}
    projs_by_key: dict[str, dict[str, Any]] = {e["spriteKey"]: e for e in base_projs}
    source_by_icon: dict[str, str] = {e["iconId"]: "base" for e in base_items}

    shard_files = sorted(shards_dir.glob("*_out.json"))
    for sf in shard_files:
        data = json.loads(sf.read_text(encoding="utf-8"))
        sid = data.get("shardId", sf.name)
        for it in data.get("items", []):
            iid = it["iconId"]
            items_by_id[iid] = it
            source_by_icon[iid] = sid
        for pr in data.get("projectiles", []):
            projs_by_key[pr["spriteKey"]] = pr

    # Load all item templates for validation
    tmpls_by_id: dict[str, dict[str, Any]] = {}
    tmpls_by_name: dict[str, list[dict[str, Any]]] = {}
    for fp in sorted((DATA_DIR / "items").glob("*.json")):
        d = json.loads(fp.read_text(encoding="utf-8"))
        for t in d.get("items", []):
            tmpls_by_id[t["templateId"]] = t
            tmpls_by_name.setdefault(t["name"], []).append(t)

    errs: list[str] = []
    tid_owner: dict[str, str] = {}
    for iid, it in sorted(items_by_id.items()):
        if not ICON_ID_RE.match(iid):
            errs.append(f"invalid iconId {iid}")
        asset_p = ASSETS_DIR / it["asset"]
        if not asset_p.exists():
            errs.append(f"missing asset file for {iid}: {it['asset']}")
        if it.get("worldAsset") and not (ASSETS_DIR / it["worldAsset"]).exists():
            errs.append(f"missing worldAsset file for {iid}: {it['worldAsset']}")
        for tid in it.get("templateIds", []):
            if tid not in tmpls_by_id:
                errs.append(f"unknown templateId {tid} in {iid} ({source_by_icon.get(iid)})")
            if tid in tid_owner and tid_owner[tid] != iid:
                errs.append(f"duplicate templateId {tid}: {tid_owner[tid]} ({source_by_icon.get(tid_owner[tid])}) vs {iid} ({source_by_icon.get(iid)})")
            tid_owner[tid] = iid

    for pk, pr in sorted(projs_by_key.items()):
        if not (ASSETS_DIR / pr["asset"]).exists():
            errs.append(f"missing projectile file for {pk}: {pr['asset']}")

    # Poison disguise parity check
    for nm, lst in tmpls_by_name.items():
        normals = [t for t in lst if t["kind"] in NORMAL_SUPPLY_KINDS]
        poisons = [t for t in lst if t["kind"] in POISON_SUPPLY_KINDS]
        if not normals or not poisons:
            continue
        mapped_icons = {tid_owner[t["templateId"]] for t in (normals + poisons) if t["templateId"] in tid_owner}
        if not mapped_icons:
            continue
        missing = [t["templateId"] for t in (normals + poisons) if t["templateId"] not in tid_owner]
        if len(mapped_icons) > 1:
            errs.append(f"poison disguise mismatch for {nm}: {sorted(mapped_icons)}")
        if missing:
            errs.append(f"poison disguise incomplete for {nm}: missing {missing}")

    if errs:
        print(f"[MERGE FAIL] {len(errs)} validation error(s):", flush=True)
        for e in errs[:40]:
            print("  -", e, flush=True)
        sys.exit(1)

    merged_items = sorted(items_by_id.values(), key=lambda x: x["iconId"])
    merged_projs = sorted(projs_by_key.values(), key=lambda x: x["spriteKey"])
    ITEM_ICONS_JSON.write_text(
        json.dumps({"version": "1.0", "items": merged_items}, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
        newline="\n",
    )
    PROJECTILE_SPRITES_JSON.write_text(
        json.dumps({"version": "1.0", "sprites": merged_projs}, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
        newline="\n",
    )
    print(f"[MERGE PASS] merged {len(shard_files)} shard(s) -> {len(merged_items)} unique iconIds covering {len(tid_owner)}/{len(tmpls_by_id)} templateIds, {len(merged_projs)} projectiles")


def main() -> None:
    parser = argparse.ArgumentParser()
    sub = parser.add_subparsers(dest="cmd", required=True)

    p_run = sub.add_parser("run-shard")
    p_run.add_argument("spec")
    p_run.add_argument("--workers", type=int, default=2)
    p_run.add_argument("--skip-existing", action="store_true")
    p_run.add_argument("--only", default="")

    p_merge = sub.add_parser("merge-shards")
    p_merge.add_argument("--shards-dir", default=str(SHARDS_OUT_DIR))

    args = parser.parse_args()
    if args.cmd == "run-shard":
        cmd_run_shard(args)
    else:
        cmd_merge_shards(args)


if __name__ == "__main__":
    main()

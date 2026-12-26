#!/usr/bin/env python3
"""
Reusable Kedaya.ai image generation, dual-view/2x2 slicing, PCA angle calibration,
QA gate, manifest writer, and Contact Sheet renderer for DTS-2D items & projectiles.

Never prints or logs API keys from ~/.kedaya/config.json or environment variables.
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

REPO_ROOT = Path(__file__).resolve().parents[2]
DATA_DIR = REPO_ROOT / "server" / "data"
ASSETS_DIR = REPO_ROOT / "client" / "public" / "assets"
RAW_DIR = REPO_ROOT / "scratch" / "art_work" / "raw"
REF_DIR = REPO_ROOT / "scratch" / "art_work" / "npc_avatars"
REF_BOARD_DIR = REPO_ROOT / "scratch" / "art_work" / "ref_boards"
CONTACT_SHEET_OUT = Path(
    r"C:\Users\david\.gemini\antigravity\brain\da75d71c-3685-48fc-8fe6-0f763a6e6df4\pilot_art_contact_sheet.png"
)

ITEM_ICONS_JSON = DATA_DIR / "item_icons.json"
PROJECTILE_SPRITES_JSON = DATA_DIR / "projectile_sprites.json"

FINAL_SIZE = 128
PAD_PX = 6
TARGET_SPAN = FINAL_SIZE - PAD_PX * 2
DEFAULT_MODEL = "gpt-image-2.6-sunburst"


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


def make_icon_id(domain: str, slug: str, seed_key: str) -> str:
    h6 = hashlib.sha256(seed_key.encode("utf-8")).hexdigest()[:6]
    clean_slug = re.sub(r"[^a-z0-9_]+", "_", slug.lower()).strip("_")[:20] or "item"
    return f"ico_{domain}_{clean_slug}_{h6}"


def build_ref_board(ref_paths: list[Path], out_path: Path) -> Path:
    """Composes 2+ reference images side-by-side onto a clean label-free canvas."""
    imgs = [Image.open(p).convert("RGBA") for p in ref_paths]
    cell_h = 512
    resized = []
    total_w = 0
    gap = 24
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
    boundary = "----dts2dart" + hashlib.md5(str(time.time()).encode()).hexdigest()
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
    retries: int = 2,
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
                        print(f"  [fallback] multi-image[] HTTP {he.code} -> using combined board {board_path.name}")
                        img_bytes = _post_edit([board_path], "image")

            out_png.write_bytes(img_bytes)
            print(f"  [ok] generated {out_png.name} ({len(img_bytes)} bytes)")
            return out_png
        except Exception as exc:
            err_msg = redact(str(exc))
            if isinstance(exc, urllib.error.HTTPError):
                try:
                    err_body = redact(exc.read().decode("utf-8", errors="ignore")[:300])
                except Exception:
                    err_body = ""
                err_msg = f"HTTP {exc.code}: {err_body}"
            last_err = RuntimeError(err_msg)
            print(f"  [retry {attempt+1}/{retries+1}] {out_png.name}: {err_msg}")
            if attempt < retries:
                time.sleep(2.5 * (attempt + 1))

    assert last_err is not None
    raise last_err


def measure_pca_angle_deg(img: Image.Image) -> float | None:
    """Measures principal axis angle in screen coords (+x right, +y down) normalized to [-90, 90]."""
    arr = np.asarray(img.convert("RGBA"))
    ys, xs = np.where(arr[:, :, 3] > 28)
    if len(xs) < 20:
        return None
    pts = np.stack([xs.astype(np.float64), ys.astype(np.float64)], axis=1)
    pts -= pts.mean(axis=0, keepdims=True)
    cov = np.cov(pts, rowvar=False)
    eigvals, eigvecs = np.linalg.eigh(cov)
    # Check aspect anisotropy; near-circular sprites have unstable PCA axes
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

    # Corner transparency check (5x5 sample)
    corners = [
        int(alpha[:5, :5].max()),
        int(alpha[:5, -5:].max()),
        int(alpha[-5:, :5].max()),
        int(alpha[-5:, -5:].max()),
    ]
    corners_ok = all(c <= 8 for c in corners)

    nonzero = int((alpha > 12).sum())
    fill_ratio = nonzero / max(1, alpha.size)

    expected_deg: float | None = None
    measured_deg: float | None = measure_pca_angle_deg(rgba)
    calibrated_deg: float = 0.0
    angle_status = "exempt"

    working = rgba
    if angle_policy == "diag_45":
        expected_deg = -45.0
        tol = 12.0
        max_auto = 32.0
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

    # Trim transparent border and scale cleanly to 128x128 with 6px safety margin
    w_arr = np.asarray(working)
    mask = w_arr[:, :, 3] > 10
    if not mask.any():
        raise RuntimeError(f"tile for {out_webp.name} is completely transparent")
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
    qa_ok = corners_ok and (0.04 <= fill_ratio <= 0.90) and angle_status != "warn"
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


def check_band_clear(img: Image.Image, horizontal: bool, pos: int, half_band: int = 10, alpha_thresh: int = 24) -> int:
    arr = np.asarray(img.convert("RGBA"))
    alpha = arr[:, :, 3]
    if horizontal:
        band = alpha[max(0, pos - half_band): min(alpha.shape[0], pos + half_band), :]
    else:
        band = alpha[:, max(0, pos - half_band): min(alpha.shape[1], pos + half_band)]
    return int((band > alpha_thresh).sum())


def load_template_ids_by_exact_names(names: list[str]) -> list[str]:
    found: list[str] = []
    target_set = set(names)
    for fp in sorted((DATA_DIR / "items").glob("*.json")):
        data = json.loads(fp.read_text(encoding="utf-8"))
        for it in data.get("items", []):
            if it.get("name") in target_set:
                found.append(it["templateId"])
    return found


def build_pilot_specs() -> dict[str, Any]:
    h = make_icon_id
    hongmu_cannon_id = h("wep", "hongmu_cannon", "wep_wg_mk_ii_c141455a")
    hongmu_body_id = h("arm", "hongmu_body", "arm_db_b_262e48f3")
    hongmu_head_id = h("arm", "hongmu_head", "arm_dh_h_d8770fb8")
    hongmu_arm_id = h("arm", "hongmu_arm", "arm_da_a_cb4ead0e")
    hongmu_foot_id = h("arm", "hongmu_foot", "arm_df_f_04d81ec1")
    hongmu_banner_id = h("acc", "hongmu_banner", "acc_a_472c74a0")

    bow_id = h("wep", "compound_bow", "wep_wb_55126ee6")
    katana_id = h("wep", "katana", "wep_wk_45de5eff")
    boomerang_id = h("wep", "boomerang", "wep_wc_f127917b")
    timebomb_id = h("wep", "timebomb", "wep_wd_e1608cd3")
    amulet_id = h("shared", "hakurei_amulet", "wep_wf_120b6abe")

    cure_para_id = h("con", "cure_paralyze", "con_ce_68b43316")
    cure_thaw_id = h("con", "cure_thaw", "con_ci_668ff0c6")
    cure_poison_id = h("con", "cure_poison", "con_cp_c9e72855")
    cure_burn_id = h("con", "cure_burn", "con_cu_eb43c4e7")

    whet_id = h("itm", "whetstone", "whetstone_shared")
    sew_id = h("itm", "sewing_kit", "sewing_kit_shared")
    apple_id = h("con", "apple", "apple_shared_disguise")
    sanae_id = h("con", "sanae_bread", "sanae_bread_shared_disguise")

    hongmu_style = (
        "anime sci-fi magitech mecha-armor style matching the reference character avatar's crimson-red and dark gunmetal-iron "
        "palette with glowing ice-white/cyan energy slits, fiery orange inner core vents, and sleek white wing-fin trim. "
        "Clean crisp game-item icon, high-contrast metallic shading, subtle dark outline, transparent background, "
        "NO text, NO labels, NO ground shadow, NO character, NO face, NO head, NO body, NO mannequin."
    )

    solo_and_dual = [
        # --- Wave 1: Hongmu Anchor Pieces (ref: n_7.png) ---
        {
            "key": "hongmu_cannon",
            "wave": 1,
            "layout": "dual_side_top",
            "domain": "weapons",
            "iconId": hongmu_cannon_id,
            "refs": [REF_DIR / "n_7.png"],
            "anglePolicy": "horiz_0",
            "worldAnglePolicy": "horiz_0",
            "seriesId": "npc_set_hongmu",
            "npcOwnerIds": [1, 2, 37],
            "npcAvatarRef": "n_7.gif",
            "netaSource": "原创Boss红暮（红杀领导人）专属燃素加农炮 MK-II，参考 n_7.gif 绯红暗灰机甲配色",
            "templateIds": ["wep_wg_mk_ii_c141455a", "wep_wg_mk_ii_2dc9b25e"],
            "originNames": ["燃素加农炮『爆炎』MK-II"],
            "prompt": (
                "Orthographic 2-row engineering game weapon sheet on a 1024x1024 transparent canvas with NO dividing line, NO grid, NO text, NO labels. "
                "Leave a wide empty transparent horizontal gap across the middle (y=470 to y=550). "
                "TOP HALF (centered at y=256): clean crisp SIDE-VIEW profile of a heavy futuristic crimson-and-gunmetal phlogiston flame cannon rifle "
                "with fiery orange core chamber and glowing ice-white vents, stock strictly on the LEFT, muzzle barrel pointing strictly horizontally RIGHT (0 degrees). "
                "BOTTOM HALF (centered at y=768): EXACT matching TOP-DOWN overhead view of the SAME cannon directly aligned underneath, stock on LEFT, barrel pointing strictly RIGHT (0 degrees). "
                f"Style: {hongmu_style}"
            ),
        },
        {
            "key": "hongmu_body",
            "wave": 1,
            "layout": "solo",
            "domain": "armor",
            "iconId": hongmu_body_id,
            "refs": [REF_DIR / "n_7.png"],
            "anglePolicy": "exempt",
            "seriesId": "npc_set_hongmu",
            "npcOwnerIds": [1, 2, 37],
            "npcAvatarRef": "n_7.gif",
            "netaSource": "原创Boss红暮『奥术盔甲B - 炎』，参考 n_7.gif 绯红机娘装甲",
            "templateIds": ["arm_db_b_262e48f3"],
            "originNames": ["奥术盔甲B - 炎"],
            "prompt": (
                "Single isolated futuristic chest armor cuirass game icon, centered front 3/4 view filling 78% of canvas. "
                "Sleek crimson-red and dark gunmetal layered battle chestplate with a glowing fiery-orange arcane core crystal in the center, "
                "small glowing ice-white shoulder slit vents, and sharp white mechanical wing-blade collar trim. "
                f"Hollow empty armor piece floating alone. {hongmu_style}"
            ),
        },
        # --- Wave 2: Hongmu Set Concurrent (dual-ref: n_7.png + hongmu_body.png) ---
        {
            "key": "hongmu_head",
            "wave": 2,
            "layout": "solo",
            "domain": "armor",
            "iconId": hongmu_head_id,
            "refs": [REF_DIR / "n_7.png", RAW_DIR / "hongmu_body.png"],
            "anglePolicy": "exempt",
            "seriesId": "npc_set_hongmu",
            "npcOwnerIds": [1, 2, 37],
            "npcAvatarRef": "n_7.gif",
            "netaSource": "原创Boss红暮『奥术盔甲H - 炎』，呼应头像双侧机甲耳翼护饰",
            "templateIds": ["arm_dh_h_d8770fb8"],
            "originNames": ["奥术盔甲H - 炎"],
            "prompt": (
                "Single isolated futuristic mecha headset visor crown matching the reference armor and character headset EXACTLY. "
                "Two symmetrical dark-gunmetal and metallic-crimson ear-wing armor pods with glowing cyan-white energy slits and flared white wing fins, "
                "connected by a thin arcane metal headband arch. Hollow floating headgear icon ONLY, NO head, NO hair, NO face inside! "
                f"{hongmu_style}"
            ),
        },
        {
            "key": "hongmu_arm",
            "wave": 2,
            "layout": "solo",
            "domain": "armor",
            "iconId": hongmu_arm_id,
            "refs": [REF_DIR / "n_7.png", RAW_DIR / "hongmu_body.png"],
            "anglePolicy": "exempt",
            "seriesId": "npc_set_hongmu",
            "npcOwnerIds": [1, 2, 37],
            "npcAvatarRef": "n_7.gif",
            "netaSource": "原创Boss红暮『奥术盔甲A - 炎』，配套臂甲护手",
            "templateIds": ["arm_da_a_cb4ead0e"],
            "originNames": ["奥术盔甲A - 炎"],
            "prompt": (
                "Single isolated pair of sleek sci-fi battle gauntlets/bracers matching the reference chestplate armor set. "
                "Crimson-red and dark gunmetal segmented forearm plates, glowing fiery-orange knuckle vents, ice-white side slits, white fin accents. "
                f"Floating empty gauntlets icon ONLY, NO arms, NO skin. {hongmu_style}"
            ),
        },
        {
            "key": "hongmu_foot",
            "wave": 2,
            "layout": "solo",
            "domain": "armor",
            "iconId": hongmu_foot_id,
            "refs": [REF_DIR / "n_7.png", RAW_DIR / "hongmu_body.png"],
            "anglePolicy": "exempt",
            "seriesId": "npc_set_hongmu",
            "npcOwnerIds": [1, 2, 37],
            "npcAvatarRef": "n_7.gif",
            "netaSource": "原创Boss红暮『奥术盔甲F - 炎』，配套喷射翼靴",
            "templateIds": ["arm_df_f_04d81ec1"],
            "originNames": ["奥术盔甲F - 炎"],
            "prompt": (
                "Single isolated pair of futuristic armored combat greave boots matching the reference chestplate armor set. "
                "Crimson-red and dark gunmetal plating, fiery-orange ankle thruster vents, glowing ice-white energy trims, sleek white winglet heels. "
                f"Floating empty boots icon ONLY, NO legs, NO character. {hongmu_style}"
            ),
        },
        {
            "key": "hongmu_banner",
            "wave": 2,
            "layout": "solo",
            "domain": "accessories",
            "iconId": hongmu_banner_id,
            "refs": [REF_DIR / "n_7.png", RAW_DIR / "hongmu_body.png"],
            "anglePolicy": "exempt",
            "seriesId": "npc_set_hongmu",
            "npcOwnerIds": [1, 2, 37],
            "npcAvatarRef": "n_7.gif",
            "netaSource": "原创Boss红暮专属饰品『龙虎旗帜』，红杀战旗风",
            "templateIds": ["acc_a_472c74a0"],
            "originNames": ["龙虎旗帜"],
            "prompt": (
                "Single isolated ornate sci-fi war banner accessory icon matching the reference crimson armor set. "
                "Dark gunmetal lance pole topped with a glowing white-gold finial holding a flowing crimson silk pennant embroidered with "
                "abstract stylized golden flame dragon-and-tiger crest motifs (NO readable Chinese/English text), subtle white trim border. "
                f"{hongmu_style}"
            ),
        },
        # --- Wave 1: 1 Dual-View Bow + 4 Solo Weapons ---
        {
            "key": "compound_bow",
            "wave": 1,
            "layout": "dual_side_top",
            "domain": "weapons",
            "iconId": bow_id,
            "refs": None,
            "anglePolicy": "exempt",
            "worldAnglePolicy": "exempt",
            "seriesId": "tactical_bows",
            "netaSource": "现代战术复合弓（WB 弓系基准双视图）",
            "templateIds": ["wep_wb_55126ee6"],
            "originNames": ["复合弓"],
            "prompt": (
                "Clean game weapon 2-row sheet on a 1024x1024 transparent canvas with NO dividing line, NO grid, NO text, NO shadow. "
                "Leave a wide empty transparent horizontal gap across the middle (y=460 to y=560). "
                "TOP HALF (centered at y=256): angled 45-degree UI icon of a sleek matte-black and brushed-bronze modern tactical compound bow "
                "with dual pulley cams and a single metallic arrow pointing toward TOP-RIGHT. "
                "BOTTOM HALF (centered at y=768): TOP-DOWN overhead silhouette of the SAME compound bow WITHOUT any arrow, standing like a symmetrical "
                "parenthesis ')' arch: taut straight bowstring running horizontally? NO — straight bowstring vertically on the LEFT side, "
                "curved bronze-and-black bow arms bowing symmetrically toward the RIGHT, top limb and bottom limb identical mirror images. "
                "Clean anime-tactical shading, crisp dark outline."
            ),
        },
        {
            "key": "katana",
            "wave": 1,
            "layout": "solo",
            "domain": "weapons",
            "iconId": katana_id,
            "refs": None,
            "anglePolicy": "diag_45",
            "seriesId": "traditional_blades",
            "netaSource": "经典日式打刀/日本刀（WK 斩系标准 -45° 朝向基准）",
            "templateIds": ["wep_wk_45de5eff"],
            "originNames": ["日本刀"],
            "prompt": (
                "Single isolated classic Japanese katana sword game icon on a transparent background. "
                "STRICT DIAGONAL ORIENTATION: wrapped dark-indigo tsuka hilt at the BOTTOM-LEFT corner, ornate round bronze tsuba guard, "
                "sleek curved steel blade with crisp hamon temper line extending diagonally toward the TOP-RIGHT corner (-45 degrees). "
                "Fills ~80% of canvas diagonal, crisp anime game icon shading, clean dark outline, NO scabbard, NO text, NO background, NO shadow."
            ),
        },
        {
            "key": "boomerang",
            "wave": 1,
            "layout": "solo",
            "domain": "weapons",
            "iconId": boomerang_id,
            "refs": None,
            "anglePolicy": "diag_45",
            "seriesId": "classic_thrown",
            "netaSource": "经典木制弧形回力镖（WC 投系 1:3 模板复用样本）",
            "templateIds": ["wep_wc_f127917b", "wep_wc_03f48d9d", "wep_wc_06fa8cc4"],
            "originNames": ["回力镖", "☆回力镖☆"],
            "prompt": (
                "Single isolated stylized carved hardwood boomerang weapon icon on a transparent background. "
                "Warm polished amber-brown wood with subtle red and ivory painted tribal stripes along the tips. "
                "Orient diagonally from bottom-left to top-right (-45 degrees). Crisp anime game icon art, clean dark outline, NO text, NO shadow."
            ),
        },
        {
            "key": "timebomb",
            "wave": 1,
            "layout": "solo",
            "domain": "weapons",
            "iconId": timebomb_id,
            "refs": None,
            "anglePolicy": "exempt",
            "seriesId": "modern_explosives",
            "netaSource": "经典绑束式定时炸弹（WD 爆系地面部署兼背包图标）",
            "templateIds": ["wep_wd_e1608cd3"],
            "originNames": ["定时炸弹"],
            "prompt": (
                "Single isolated stylized cute-retro video game crimson mechanical alarm-core item icon on a transparent background, "
                "slight 3/4 overhead angle for an RPG inventory slot. Round chunky glossy crimson-red and dark-slate sci-fi canister pod "
                "with a polished brass band around the equator, a top glowing yellow beacon bulb cap, and a tiny front rectangular dark glass panel "
                "with glowing orange pixel bars (completely fictional anime game prop, cozy comic style, NO numbers, NO text, NO shadow, NO smoke)."
            ),
        },
        {
            "key": "hakurei_amulet",
            "wave": 1,
            "layout": "solo",
            "domain": "special",
            "iconId": amulet_id,
            "refs": None,
            "anglePolicy": "exempt",
            "seriesId": "touhou_hakurei",
            "netaSource": "东方Project 博丽灵梦经典红白御札护符（WF/X 跨分域共享样本）",
            "templateIds": ["wep_wf_120b6abe", "itm_x_253fe14a"],
            "originNames": ["☆博丽护符☆"],
            "prompt": (
                "Single isolated Touhou Project style Hakurei shrine paper talisman ofuda charm icon on a transparent background. "
                "Crisp cream-white slightly floating rectangular paper slip with a vivid vermilion-red inner border frame and graceful "
                "abstract stylized crimson shrine-brush seal strokes down the center (do NOT write real English or garbled text), subtle warm spiritual edge glow. "
                "Slight graceful tilt, clean crisp anime game icon, NO background, NO shadow."
            ),
        },
    ]

    sheets_2x2 = [
        {
            "key": "sheet_c1_cure_potions",
            "kind": "items",
            "domain": "consumables",
            "prompt": (
                "A clean 2x2 grid of 4 matching fantasy RPG cure potion glass bottles on a 1024x1024 transparent background. "
                "STRICT layout: 4 isolated objects centered inside the 4 quadrants with WIDE EMPTY TRANSPARENT margins between them; "
                "NO grid lines, NO borders, NO dividing bars, NO shadows, NO text, NO numbers. "
                "ALL 4 bottles share the EXACT SAME cute rounded apothecary flask silhouette, cork stopper, glass neck highlight, and parchment neck tag. "
                "TOP-LEFT: bright electric amber-yellow potion liquid with a tiny lightning emblem sticker (paralyze cure). "
                "TOP-RIGHT: warm glowing orange-red potion liquid with a tiny sun/flame emblem sticker (thaw potion). "
                "BOTTOM-LEFT: fresh emerald-green potion liquid with a tiny green leaf/cross emblem sticker (antidote). "
                "BOTTOM-RIGHT: cool crystal sky-blue potion liquid with a tiny water-drop emblem sticker (burn soothing potion). "
                "Cohesive anime game item icon style, crisp dark outlines, glossy glass reflections."
            ),
            "cells": [
                {
                    "quad": 0,
                    "iconId": cure_para_id,
                    "anglePolicy": "exempt",
                    "seriesId": "cure_potions",
                    "netaSource": "异常解药 C* 统一瓶型系列 — 麻痹药剂",
                    "templateIds": ["con_ce_68b43316"],
                    "originNames": ["麻痹药剂"],
                },
                {
                    "quad": 1,
                    "iconId": cure_thaw_id,
                    "anglePolicy": "exempt",
                    "seriesId": "cure_potions",
                    "netaSource": "异常解药 C* 统一瓶型系列 — 解冻药水",
                    "templateIds": ["con_ci_668ff0c6"],
                    "originNames": ["解冻药水"],
                },
                {
                    "quad": 2,
                    "iconId": cure_poison_id,
                    "anglePolicy": "exempt",
                    "seriesId": "cure_potions",
                    "netaSource": "异常解药 C* 统一瓶型系列 — 解毒剂",
                    "templateIds": ["con_cp_c9e72855"],
                    "originNames": ["解毒剂"],
                },
                {
                    "quad": 3,
                    "iconId": cure_burn_id,
                    "anglePolicy": "exempt",
                    "seriesId": "cure_potions",
                    "netaSource": "异常解药 C* 统一瓶型系列 — 烧伤药剂",
                    "templateIds": ["con_cu_eb43c4e7"],
                    "originNames": ["烧伤药剂"],
                },
            ],
        },
        {
            "key": "sheet_c2_shared_poison",
            "kind": "items",
            "domain": "special",
            "prompt": (
                "A clean 2x2 grid of 4 distinct RPG game item icons on a 1024x1024 transparent background. "
                "STRICT layout: 4 isolated objects centered inside the 4 quadrants with WIDE EMPTY TRANSPARENT margins between them; "
                "NO grid lines, NO borders, NO dividing bars, NO shadows, NO text, NO numbers. "
                "TOP-LEFT: a classic two-tone rectangular stone whetstone sharpening block in slate-gray and tan-beige with a slight metallic sheen. "
                "TOP-RIGHT: a cozy vintage cream-and-red tin sewing kit box slightly open showing neat colorful thread spools, scissors, and pins. "
                "BOTTOM-LEFT: a single fresh glossy delicious bright-red ripe apple with a cute green leaf and short brown stem (completely appetizing and wholesome). "
                "BOTTOM-RIGHT: a cute Japanese bakery golden-brown freshly baked sweet bread roll shaped like a slightly quirky soft smiling plush bun "
                "(CLANNAD Sanae bakery tribute, completely appetizing and cute, NO skull, NO poison aura). "
                "Crisp anime game item icon style, clean dark outlines."
            ),
            "cells": [
                {
                    "quad": 0,
                    "domain": "special",
                    "iconId": whet_id,
                    "anglePolicy": "exempt",
                    "seriesId": "enhance_tools",
                    "netaSource": "通用武器强化耗材 磨刀石（14 个 templateId 1:14 复用）",
                    "templateIds": load_template_ids_by_exact_names(["磨刀石"]),
                    "originNames": ["磨刀石"],
                },
                {
                    "quad": 1,
                    "domain": "special",
                    "iconId": sew_id,
                    "anglePolicy": "exempt",
                    "seriesId": "enhance_tools",
                    "netaSource": "通用防具强化耗材 针线包（8 个 templateId 1:8 复用）",
                    "templateIds": load_template_ids_by_exact_names(["针线包"]),
                    "originNames": ["针线包"],
                },
                {
                    "quad": 2,
                    "domain": "consumables",
                    "iconId": apple_id,
                    "anglePolicy": "exempt",
                    "seriesId": "foods_fruit",
                    "netaSource": "普通苹果（正常 HB + 同名毒苹果 PB 强制共享伪装）",
                    "templateIds": load_template_ids_by_exact_names(["苹果"]),
                    "originNames": ["苹果"],
                },
                {
                    "quad": 3,
                    "domain": "consumables",
                    "iconId": sanae_id,
                    "anglePolicy": "exempt",
                    "seriesId": "foods_clannad",
                    "netaSource": "CLANNAD 古河早苗面包（正常 HB + 同名毒面包 PB 强制共享伪装）",
                    "templateIds": load_template_ids_by_exact_names(["早苗面包"]),
                    "originNames": ["早苗面包"],
                },
            ],
        },
        {
            "key": "sheet_p1_wb_arrows",
            "kind": "projectiles",
            "prompt": (
                "A clean 2x2 grid of 4 matching elemental archery arrows on a 1024x1024 transparent background. "
                "STRICT layout: 4 isolated horizontal arrows centered inside the 4 quadrants with WIDE EMPTY TRANSPARENT margins; "
                "NO grid lines, NO borders, NO shadows, NO text. "
                "ALL 4 arrows MUST point strictly horizontally RIGHT (0 degrees, fletching on LEFT, arrowhead pointing RIGHT). "
                "All share the same sleek dark metallic arrow shaft and neat tail feathers. "
                "TOP-LEFT: fire arrow with glowing orange-gold blazing arrowhead flame. "
                "TOP-RIGHT: electric charge arrow with crackling bright cyan-blue plasma arrowhead. "
                "BOTTOM-LEFT: poison arrow with dripping vivid emerald-violet venomous barbed arrowhead. "
                "BOTTOM-RIGHT: explosive blast arrow with a compact red-brass warhead tip and glowing fuse ring. "
                "Crisp readable 2D top-down game projectile sprites."
            ),
            "cells": [
                {"quad": 0, "spriteKey": "proj_wb_arrow_fire", "group": "wb", "shape": "arrow_fire", "anglePolicy": "horiz_0", "tintable": False, "nativeAngle": 0.0, "scale": 1.35, "spin": 0.0, "tier": "A", "note": "火焰箭（GA）"},
                {"quad": 1, "spriteKey": "proj_wb_arrow_charge", "group": "wb", "shape": "arrow_charge", "anglePolicy": "horiz_0", "tintable": False, "nativeAngle": 0.0, "scale": 1.35, "spin": 0.0, "tier": "A", "note": "蓄能箭（GA）"},
                {"quad": 2, "spriteKey": "proj_wb_arrow_poison", "group": "wb", "shape": "arrow_poison", "anglePolicy": "horiz_0", "tintable": False, "nativeAngle": 0.0, "scale": 1.35, "spin": 0.0, "tier": "A", "note": "毒箭（GA）"},
                {"quad": 3, "spriteKey": "proj_wb_arrow_blast", "group": "wb", "shape": "arrow_blast", "anglePolicy": "horiz_0", "tintable": False, "nativeAngle": 0.0, "scale": 1.40, "spin": 0.0, "tier": "A", "note": "爆裂箭（GA）"},
            ],
        },
        {
            "key": "sheet_p2_common_proj",
            "kind": "projectiles",
            "prompt": (
                "A clean 2x2 grid of 4 distinct 2D shooter game projectile sprites on a 1024x1024 transparent background. "
                "STRICT layout: 4 isolated objects centered inside the 4 quadrants with WIDE EMPTY TRANSPARENT margins; "
                "NO grid lines, NO borders, NO shadows, NO text. "
                "TOP-LEFT: a classic clean steel-tipped wooden archery arrow pointing strictly horizontally RIGHT (0 degrees). "
                "TOP-RIGHT: a sleek glowing golden-yellow brass tracer bullet with a crisp white hot nose and short motion streak pointing strictly horizontally RIGHT (0 degrees). "
                "BOTTOM-LEFT: a heavy dark-steel rocket/cannon shell warhead with orange-yellow thruster flame plume at the tail pointing strictly horizontally RIGHT (0 degrees). "
                "BOTTOM-RIGHT: a soft stylized fluffy pale-white/gray translucent swirling gas cloud puff (grayscale-white base so it can be tinted in-game). "
                "Crisp high-contrast 2D top-down VFX game sprites."
            ),
            "cells": [
                {"quad": 0, "spriteKey": "proj_wb_arrow", "group": "wb", "shape": "arrow", "anglePolicy": "horiz_0", "tintable": False, "nativeAngle": 0.0, "scale": 1.30, "spin": 0.0, "tier": "A", "note": "通用箭矢"},
                {"quad": 1, "spriteKey": "proj_wg_bullet", "group": "wg", "shape": "bullet", "anglePolicy": "horiz_0", "tintable": False, "nativeAngle": 0.0, "scale": 1.05, "spin": 0.0, "tier": "A", "note": "标准曳光弹"},
                {"quad": 2, "spriteKey": "proj_wg_cannon", "group": "wg", "shape": "cannon", "anglePolicy": "horiz_0", "tintable": False, "nativeAngle": 0.0, "scale": 1.45, "spin": 0.0, "tier": "A", "note": "重型火箭/加农炮弹"},
                {"quad": 3, "spriteKey": "proj_wg_gas", "group": "wg", "shape": "gas", "anglePolicy": "exempt", "tintable": True, "nativeAngle": 0.0, "scale": 1.65, "spin": 0.8, "tier": "A", "note": "白灰可染色气雾云团"},
            ],
        },
        {
            "key": "sheet_p3_wf_tier_a",
            "kind": "projectiles",
            "prompt": (
                "A clean 2x2 grid of 4 crisp Touhou-inspired danmaku spirit projectile sprites on a 1024x1024 transparent background. "
                "STRICT layout: 4 isolated objects centered inside the 4 quadrants with WIDE EMPTY TRANSPARENT margins; "
                "NO grid lines, NO borders, NO shadows, NO text. "
                "TOP-LEFT: a pure luminous WHITE rectangular paper amulet talisman with delicate light-silver border markings (grayscale white base for runtime color tinting), pointing horizontally RIGHT (0 degrees). "
                "TOP-RIGHT: a classic circular crimson-red and pure-white Yin-Yang orb sphere (Touhou Reimu style, crisp dark thin outer rim, glossy sheen, fixed iconic red/white colors). "
                "BOTTOM-LEFT: a sleek glowing silver-white throwing kunai/dagger blade (Sakuya style, neutral white/silver base for tinting) pointing strictly horizontally RIGHT (0 degrees). "
                "BOTTOM-RIGHT: a crisp bright pure-WHITE glowing 5-pointed star bullet with soft pale-silver bevel facets (neutral white base for tinting). "
                "High visibility on dark battlefields, crisp edges."
            ),
            "cells": [
                {"quad": 0, "spriteKey": "proj_wf_amulet", "group": "wf", "shape": "amulet", "anglePolicy": "horiz_0", "tintable": True, "nativeAngle": 0.0, "scale": 1.15, "spin": 0.0, "tier": "A", "note": "白亮可染色御札弹"},
                {"quad": 1, "spriteKey": "proj_wf_yinyang", "group": "wf", "shape": "yinyang", "anglePolicy": "exempt", "tintable": False, "nativeAngle": 0.0, "scale": 1.25, "spin": 6.5, "tier": "A", "note": "红白阴阳玉（固有色旋转）"},
                {"quad": 2, "spriteKey": "proj_wf_knife", "group": "wf", "shape": "knife", "anglePolicy": "horiz_0", "tintable": True, "nativeAngle": 0.0, "scale": 1.35, "spin": 0.0, "tier": "A", "note": "银白可染色飞刀弹"},
                {"quad": 3, "spriteKey": "proj_wf_star", "group": "wf", "shape": "star", "anglePolicy": "exempt", "tintable": True, "nativeAngle": 0.0, "scale": 1.20, "spin": 4.5, "tier": "A", "note": "白亮可染色五角星弹"},
            ],
        },
    ]

    return {"solo_and_dual": solo_and_dual, "sheets_2x2": sheets_2x2}


def _draw_checkerboard(img: Image.Image, box: tuple[int, int, int, int], tile_sz: int = 12) -> None:
    x0, y0, x1, y1 = box
    draw = ImageDraw.Draw(img)
    for y in range(y0, y1, tile_sz):
        for x in range(x0, x1, tile_sz):
            col = (44, 52, 68, 255) if ((x - x0) // tile_sz + (y - y0) // tile_sz) % 2 == 0 else (26, 32, 44, 255)
            draw.rectangle([x, y, min(x1, x + tile_sz) - 1, min(y1, y + tile_sz) - 1], fill=col)


def _load_font(size: int) -> ImageFont.FreeTypeFont | ImageFont.ImageFont:
    candidates = [
        r"C:\Windows\Fonts\msyh.ttc",
        r"C:\Windows\Fonts\msyhbd.ttc",
        r"C:\Windows\Fonts\simhei.ttf",
        r"C:\Windows\Fonts\arial.ttf",
    ]
    for fp in candidates:
        if os.path.exists(fp):
            try:
                return ImageFont.truetype(fp, size)
            except Exception:
                continue
    return ImageFont.load_default()


def render_contact_sheet(records: list[dict[str, Any]], out_path: Path) -> None:
    font_title = _load_font(22)
    font_label = _load_font(13)
    font_small = _load_font(11)

    cols = 6
    cell_w, cell_h = 200, 214
    pad = 16
    header_h = 116
    rows = max(1, math.ceil(len(records) / cols))
    W = pad * 2 + cols * cell_w + (cols - 1) * 10
    H = header_h + pad + rows * cell_h + (rows - 1) * 10 + pad

    sheet = Image.new("RGBA", (W, H), (14, 18, 28, 255))
    draw = ImageDraw.Draw(sheet)

    draw.text((pad, 16), "DTS-2D 道具 / 武器 / 射弹 小规模试产 Contact Sheet (128x128 WebP)", fill=(248, 250, 252, 255), font=font_title)
    draw.text(
        (pad, 50),
        "红暮 NPC 双参考 6 格套装 + 上下 2x1 双视图 (枪/弓) + 4 把独立武器 + C* 解药 2x2 + 1:N/毒伪装 2x2 + 射弹 3x(2x2)",
        fill=(148, 163, 184, 255),
        font=font_label,
    )
    ok_cnt = sum(1 for r in records if r.get("qa", {}).get("qaOk", True))
    cal_cnt = sum(1 for r in records if r.get("qa", {}).get("angleStatus") == "calibrated")
    warn_cnt = sum(1 for r in records if not r.get("qa", {}).get("qaOk", True))
    draw.text(
        (pad, 74),
        f"产物总数: {len(records)}  |  QA 通过: {ok_cnt}  |  自动旋正: {cal_cnt}  |  需关注/告警: {warn_cnt}  |  基准线: 青=-45°  黄=0°",
        fill=(52, 211, 153, 255) if warn_cnt == 0 else (251, 191, 36, 255),
        font=font_label,
    )

    # Paste Hongmu reference avatar on top-right
    n7 = REF_DIR / "n_7.png"
    if n7.exists():
        av = Image.open(n7).convert("RGBA")
        av.thumbnail((148, 86), Image.Resampling.LANCZOS)
        sheet.alpha_composite(av, (W - pad - av.width, 14))
        draw.rectangle([W - pad - av.width, 14, W - pad, 14 + av.height], outline=(248, 113, 113, 220), width=2)
        draw.text((W - pad - av.width - 78, 48), "红暮原头像\nn_7.gif", fill=(252, 165, 165, 255), font=font_small)

    for idx, rec in enumerate(records):
        r = idx // cols
        c = idx % cols
        x0 = pad + c * (cell_w + 10)
        y0 = header_h + r * (cell_h + 10)
        qa = rec.get("qa", {})
        qa_ok = qa.get("qaOk", True)
        border_col = (52, 211, 153, 180) if qa_ok else (244, 63, 94, 230)
        draw.rounded_rectangle([x0, y0, x0 + cell_w, y0 + cell_h], radius=8, fill=(22, 29, 44, 255), outline=border_col, width=1)

        # 128x128 checkerboard box centered
        bx0 = x0 + (cell_w - 128) // 2
        by0 = y0 + 10
        _draw_checkerboard(sheet, (bx0, by0, bx0 + 128, by0 + 128), 10)

        # Optional angle guide line behind sprite
        pol = rec.get("anglePolicy", "exempt")
        if pol == "diag_45":
            draw.line([(bx0 + 10, by0 + 118), (bx0 + 118, by0 + 10)], fill=(56, 189, 248, 170), width=1)
        elif pol == "horiz_0":
            draw.line([(bx0 + 8, by0 + 64), (bx0 + 120, by0 + 64)], fill=(250, 204, 21, 180), width=1)

        img_path = Path(rec["absPath"])
        if img_path.exists():
            spr = Image.open(img_path).convert("RGBA")
            sheet.alpha_composite(spr, (bx0, by0))

        # Status chip
        ang_st = qa.get("angleStatus", "exempt")
        chip = "WARN" if not qa_ok else ("CAL" if ang_st == "calibrated" else "PASS")
        chip_col = (244, 63, 94, 255) if chip == "WARN" else ((250, 204, 21, 255) if chip == "CAL" else (16, 185, 129, 255))
        draw.rounded_rectangle([x0 + 8, y0 + 8, x0 + 48, y0 + 24], radius=4, fill=chip_col)
        draw.text((x0 + 13, y0 + 10), chip, fill=(10, 14, 22, 255), font=font_small)

        if rec.get("sharedCount", 1) > 1:
            draw.rounded_rectangle([x0 + cell_w - 46, y0 + 8, x0 + cell_w - 8, y0 + 24], radius=4, fill=(245, 158, 11, 255))
            draw.text((x0 + cell_w - 41, y0 + 10), f"1:{rec['sharedCount']}", fill=(15, 23, 42, 255), font=font_small)

        label = rec["label"][:18]
        sub_id = rec["id"][:26]
        meas = qa.get("measuredAngleDeg")
        cal = qa.get("calibratedDeg")
        ang_txt = f"ang={meas}°" if meas is not None else "exempt"
        if cal:
            ang_txt += f" (rot {cal:+.1f}°)"
        fill_txt = f"fill={int((qa.get('fillRatio', 0)) * 100)}%"
        draw.text((x0 + 10, y0 + 144), label, fill=(241, 245, 249, 255), font=font_label)
        draw.text((x0 + 10, y0 + 166), sub_id, fill=(148, 163, 184, 255), font=font_small)
        draw.text((x0 + 10, y0 + 186), f"{ang_txt}  {fill_txt}", fill=(125, 211, 252, 255) if qa_ok else (252, 165, 165, 255), font=font_small)

    out_path.parent.mkdir(parents=True, exist_ok=True)
    sheet.convert("RGB").save(out_path, "PNG")
    print(f"[contact sheet] saved {out_path} ({W}x{H})")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--skip-existing", action="store_true", help="Reuse cached raw 1024 PNGs")
    parser.add_argument("--only", default="", help="Comma-separated job keys to regenerate")
    args = parser.parse_args()

    only_set = {x.strip() for x in args.only.split(",") if x.strip()}
    cfg = load_kedaya_config()
    specs = build_pilot_specs()
    RAW_DIR.mkdir(parents=True, exist_ok=True)

    def should_gen(key: str, raw_path: Path) -> bool:
        if only_set:
            return key in only_set
        if args.skip_existing and raw_path.exists():
            return False
        return True

    # --- Wave 1: solo_and_dual wave 1 + 2x2 sheets concurrently (max 4 workers) ---
    wave1_jobs: list[tuple[str, str, Path, list[Path] | None]] = []
    for item in specs["solo_and_dual"]:
        if item["wave"] == 1:
            p = RAW_DIR / f"{item['key']}.png"
            if should_gen(item["key"], p):
                wave1_jobs.append((item["key"], item["prompt"], p, item.get("refs")))
    for sh in specs["sheets_2x2"]:
        p = RAW_DIR / f"{sh['key']}.png"
        if should_gen(sh["key"], p):
            wave1_jobs.append((sh["key"], sh["prompt"], p, None))

    if wave1_jobs:
        print(f"=== Running Wave 1 ({len(wave1_jobs)} image API calls, max_workers=4) ===")
        with ThreadPoolExecutor(max_workers=4) as pool:
            futs = {
                pool.submit(call_kedaya_image, cfg, prompt, out_p, refs): key
                for key, prompt, out_p, refs in wave1_jobs
            }
            for fut in as_completed(futs):
                k = futs[fut]
                fut.result()
                print(f"  wave1 done: {k}")

    # --- Wave 2: Hongmu armor/accessory dual-ref concurrent ---
    wave2_jobs: list[tuple[str, str, Path, list[Path] | None]] = []
    for item in specs["solo_and_dual"]:
        if item["wave"] == 2:
            p = RAW_DIR / f"{item['key']}.png"
            if should_gen(item["key"], p):
                wave2_jobs.append((item["key"], item["prompt"], p, item.get("refs")))

    if wave2_jobs:
        print(f"=== Running Wave 2 ({len(wave2_jobs)} dual-ref NPC set calls, max_workers=4) ===")
        with ThreadPoolExecutor(max_workers=4) as pool:
            futs = {
                pool.submit(call_kedaya_image, cfg, prompt, out_p, refs): key
                for key, prompt, out_p, refs in wave2_jobs
            }
            for fut in as_completed(futs):
                k = futs[fut]
                fut.result()
                print(f"  wave2 done: {k}")

    # --- Slice, Calibrate, QA, Build Manifests ---
    print("=== Slicing, Angle Calibration & QA ===")
    item_entries: list[dict[str, Any]] = []
    proj_entries: list[dict[str, Any]] = []
    sheet_records: list[dict[str, Any]] = []

    for item in specs["solo_and_dual"]:
        raw_p = RAW_DIR / f"{item['key']}.png"
        im = Image.open(raw_p).convert("RGBA")
        rel_dir = f"items/custom/{item['domain']}"
        out_main = ASSETS_DIR / rel_dir / f"{item['iconId']}.webp"
        rel_main = f"{rel_dir}/{item['iconId']}.webp"
        rel_world = ""
        if item["layout"] == "dual_side_top":
            w, h = im.size
            mid = h // 2
            leak = check_band_clear(im, True, mid, half_band=10)
            if leak > 0:
                print(f"  [WARN] dual_side_top horizontal gap leak for {item['key']}: {leak} px")
            top_half = im.crop((0, 0, w, mid))
            bot_half = im.crop((0, mid, w, h))
            qa_main = process_and_qa_tile(top_half, out_main, angle_policy=item["anglePolicy"])
            out_top = ASSETS_DIR / rel_dir / f"{item['iconId']}_top.webp"
            qa_top = process_and_qa_tile(bot_half, out_top, angle_policy=item.get("worldAnglePolicy", "exempt"))
            rel_world = f"{rel_dir}/{item['iconId']}_top.webp"
            if leak > 0:
                qa_main["qaOk"] = False
                qa_top["qaOk"] = False
            sheet_records.append({
                "id": item["iconId"],
                "label": f"{item['originNames'][0]} [侧视]",
                "absPath": str(out_main),
                "anglePolicy": item["anglePolicy"],
                "sharedCount": len(item["templateIds"]),
                "qa": qa_main,
            })
            sheet_records.append({
                "id": f"{item['iconId']}_top",
                "label": f"{item['originNames'][0]} [俯视]",
                "absPath": str(out_top),
                "anglePolicy": item.get("worldAnglePolicy", "exempt"),
                "sharedCount": len(item["templateIds"]),
                "qa": qa_top,
            })
            qa = qa_main
        else:
            qa = process_and_qa_tile(im, out_main, angle_policy=item["anglePolicy"])
            sheet_records.append({
                "id": item["iconId"],
                "label": item["originNames"][0],
                "absPath": str(out_main),
                "anglePolicy": item["anglePolicy"],
                "sharedCount": len(item["templateIds"]),
                "qa": qa,
            })

        entry: dict[str, Any] = {
            "iconId": item["iconId"],
            "asset": rel_main,
            "viewLayout": item["layout"],
            "resolution": FINAL_SIZE,
            "status": "draft",
            "seriesId": item.get("seriesId", ""),
            "netaSource": item.get("netaSource", ""),
            "anglePolicy": item["anglePolicy"],
            "angleStatus": qa["angleStatus"],
            "templateIds": item["templateIds"],
            "originNames": item["originNames"],
        }
        if rel_world:
            entry["worldAsset"] = rel_world
        if item.get("npcOwnerIds"):
            entry["npcOwnerIds"] = item["npcOwnerIds"]
        if item.get("npcAvatarRef"):
            entry["npcAvatarRef"] = item["npcAvatarRef"]
        if qa["expectedAngleDeg"] is not None:
            entry["expectedAngleDeg"] = qa["expectedAngleDeg"]
        if qa["measuredAngleDeg"] is not None:
            entry["measuredAngleDeg"] = qa["measuredAngleDeg"]
        if qa["calibratedDeg"] is not None:
            entry["calibratedDeg"] = qa["calibratedDeg"]
        item_entries.append(entry)
        print(f"  [{item['key']}] qa={qa}")

    for sh in specs["sheets_2x2"]:
        raw_p = RAW_DIR / f"{sh['key']}.png"
        im = Image.open(raw_p).convert("RGBA")
        w, h = im.size
        mx, my = w // 2, h // 2
        thresh = 96 if sh["kind"] == "projectiles" else 24
        hband = 6 if sh["kind"] == "projectiles" else 10
        leak_h = check_band_clear(im, True, my, half_band=hband, alpha_thresh=thresh)
        leak_v = check_band_clear(im, False, mx, half_band=hband, alpha_thresh=thresh)
        if leak_h > 0 or leak_v > 0:
            print(f"  [WARN] 2x2 crossband leak for {sh['key']}: h={leak_h} v={leak_v}")
        quads = [
            im.crop((0, 0, mx, my)),
            im.crop((mx, 0, w, my)),
            im.crop((0, my, mx, h)),
            im.crop((mx, my, w, h)),
        ]
        for cell in sh["cells"]:
            tile = quads[cell["quad"]]
            if sh["kind"] == "items":
                dom = cell.get("domain", sh["domain"])
                rel_dir = f"items/custom/{dom}"
                out_webp = ASSETS_DIR / rel_dir / f"{cell['iconId']}.webp"
                qa = process_and_qa_tile(tile, out_webp, angle_policy=cell["anglePolicy"])
                if leak_h > 0 or leak_v > 0:
                    qa["qaOk"] = False
                entry = {
                    "iconId": cell["iconId"],
                    "asset": f"{rel_dir}/{cell['iconId']}.webp",
                    "viewLayout": "grid_2x2",
                    "resolution": FINAL_SIZE,
                    "status": "draft",
                    "seriesId": cell.get("seriesId", ""),
                    "netaSource": cell.get("netaSource", ""),
                    "anglePolicy": cell["anglePolicy"],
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
                    "id": cell["iconId"],
                    "label": cell["originNames"][0],
                    "absPath": str(out_webp),
                    "anglePolicy": cell["anglePolicy"],
                    "sharedCount": len(cell["templateIds"]),
                    "qa": qa,
                })
                print(f"  [{sh['key']}#{cell['quad']}:{cell['originNames'][0]}] shared={len(cell['templateIds'])} qa={qa}")
            else:
                out_webp = ASSETS_DIR / "projectiles" / f"{cell['spriteKey']}.webp"
                qa = process_and_qa_tile(tile, out_webp, angle_policy=cell["anglePolicy"], proj_tight_tol=True)
                if leak_h > 0 or leak_v > 0:
                    qa["qaOk"] = False
                proj_entries.append({
                    "spriteKey": cell["spriteKey"],
                    "group": cell["group"],
                    "shape": cell["shape"],
                    "asset": f"projectiles/{cell['spriteKey']}.webp",
                    "resolution": FINAL_SIZE,
                    "tintable": cell["tintable"],
                    "nativeAngle": cell["nativeAngle"],
                    "scale": cell["scale"],
                    "spinRadPerSec": cell["spin"],
                    "status": "draft",
                    "tier": cell["tier"],
                    "note": cell["note"],
                })
                sheet_records.append({
                    "id": cell["spriteKey"],
                    "label": cell["note"],
                    "absPath": str(out_webp),
                    "anglePolicy": cell["anglePolicy"],
                    "sharedCount": 1,
                    "qa": qa,
                })
                print(f"  [{sh['key']}#{cell['quad']}:{cell['spriteKey']}] qa={qa}")

    # Write JSON manifests (UTF-8 without BOM, LF)
    ITEM_ICONS_JSON.write_text(
        json.dumps({"version": "1.0", "items": item_entries}, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
        newline="\n",
    )
    PROJECTILE_SPRITES_JSON.write_text(
        json.dumps({"version": "1.0", "sprites": proj_entries}, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
        newline="\n",
    )
    print(f"[manifests] wrote {len(item_entries)} item icons & {len(proj_entries)} projectiles")

    render_contact_sheet(sheet_records, CONTACT_SHEET_OUT)


if __name__ == "__main__":
    main()

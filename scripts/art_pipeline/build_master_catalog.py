#!/usr/bin/env python3
"""
Builds deterministic, conflict-free master worklists for Waves 1..4 covering
every remaining unmapped item templateId (100% coverage, 0 overlap) plus
extracting all remaining dedicated NPC portrait GIFs to PNG for Wave 2.
"""

from __future__ import annotations

import hashlib
import json
import re
import sys
from collections import defaultdict
from pathlib import Path
from typing import Any

from PIL import Image

if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")

REPO_ROOT = Path(__file__).resolve().parents[2]
DATA_DIR = REPO_ROOT / "server" / "data"
IMG_DIR = REPO_ROOT / "client" / "public" / "img"
WORKLIST_DIR = REPO_ROOT / "scratch" / "art_work" / "worklists"
NPC_AVATAR_DIR = REPO_ROOT / "scratch" / "art_work" / "npc_avatars"

NORMAL_SUPPLY_KINDS = {"HH", "HS", "HB", "HR", "HM", "HT"}
POISON_SUPPLY_KINDS = {"PH", "PS", "PB", "PR", "PM", "PT", "PH2", "PB2", "PS2"}

# Cross-category same-name items that represent DIFFERENT body slots or distinct asset types
SPLIT_BY_SLOT_NAMES = {"天神的荣光", "洁白羽翼", "◆残火", "◆篝火", "◆永火", "◆埋火"}

DOMAIN_DIR_MAP = {
    "weapons": "weapons",
    "armor": "armor",
    "accessories": "accessories",
    "consumables": "consumables",
    "ammo_traps": "ammo_traps",
    "special_materials": "special",
}

DOMAIN_PREFIX_MAP = {
    "weapons": "wep",
    "armor": "arm",
    "accessories": "acc",
    "consumables": "con",
    "ammo_traps": "amm",
    "special_materials": "itm",
}


def make_icon_id(prefix: str, seed: str) -> str:
    h6 = hashlib.sha256(seed.encode("utf-8")).hexdigest()[:6]
    ascii_part = re.sub(r"[^a-z0-9]+", "_", seed.lower()).strip("_")[:18] or "item"
    return f"ico_{prefix}_{ascii_part}_{h6}"


def main() -> None:
    WORKLIST_DIR.mkdir(parents=True, exist_ok=True)
    NPC_AVATAR_DIR.mkdir(parents=True, exist_ok=True)

    # 1. Load existing pilot mapped templateIds
    ii = json.loads((DATA_DIR / "item_icons.json").read_text(encoding="utf-8"))
    pilot_tids: set[str] = set()
    for e in ii.get("items", []):
        pilot_tids.update(e.get("templateIds", []))

    ps = json.loads((DATA_DIR / "projectile_sprites.json").read_text(encoding="utf-8"))
    pilot_proj_keys = {e["spriteKey"] for e in ps.get("sprites", [])}

    # 2. Load all 2,480 item templates
    all_items: list[dict[str, Any]] = []
    by_name: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for fp in sorted((DATA_DIR / "items").glob("*.json")):
        d = json.loads(fp.read_text(encoding="utf-8"))
        cat = d["category"]
        for it in d["items"]:
            rec = dict(it)
            rec["_cat"] = cat
            all_items.append(rec)
            by_name[rec["name"]].append(rec)

    # 3. Load NPC ownership
    npcs = json.loads((DATA_DIR / "npcs.json").read_text(encoding="utf-8"))["npcs"]
    tid_to_npc_info: dict[str, list[dict[str, Any]]] = defaultdict(list)
    tid_to_avatars: dict[str, set[int]] = defaultdict(set)
    npc_meta_by_avatar: dict[int, dict[str, Any]] = {}
    for n in npcs:
        av = int(n.get("avatar", 0))
        if av != 0 and av not in npc_meta_by_avatar:
            npc_meta_by_avatar[av] = {
                "npcId": n["id"],
                "name": n["name"],
                "avatar": f"n_{av}.gif",
                "desc": n.get("aiProfile", {}).get("description", ""),
            }
        for slot, sp in (n.get("equipment") or {}).items():
            if isinstance(sp, dict) and sp.get("templateId"):
                tid = sp["templateId"]
                tid_to_avatars[tid].add(av)
                tid_to_npc_info[tid].append({
                    "npcId": n["id"],
                    "name": n["name"],
                    "avatar": f"n_{av}.gif",
                    "slot": slot,
                })

    # 4. Build unique visual groups (each unmapped templateId assigned to EXACTLY ONE group!)
    assigned: set[str] = set(pilot_tids)
    groups: list[dict[str, Any]] = []

    def add_group(
        group_name: str,
        domain: str,
        prefix: str,
        seed: str,
        members: list[dict[str, Any]],
        extra: dict[str, Any] | None = None,
    ) -> None:
        fresh = [m for m in members if m["templateId"] not in assigned]
        if not fresh:
            return
        for m in fresh:
            assigned.add(m["templateId"])
        has_poison = any(m["kind"] in POISON_SUPPLY_KINDS for m in fresh)
        has_normal = any(m["kind"] in NORMAL_SUPPLY_KINDS for m in fresh)
        kinds = sorted({m["kind"] for m in fresh})
        wcs = sorted({m.get("weaponClass", "") for m in fresh if m.get("weaponClass")})
        # Check single-avatar NPC ownership
        avs: set[int] = set()
        owners: list[dict[str, Any]] = []
        for m in fresh:
            avs.update(tid_to_avatars.get(m["templateId"], set()))
            owners.extend(tid_to_npc_info.get(m["templateId"], []))
        single_av = next(iter(avs)) if len(avs) == 1 and next(iter(avs)) != 0 else None
        g = {
            "iconId": make_icon_id(prefix, seed),
            "name": group_name,
            "domain": domain,
            "kinds": kinds,
            "weaponClasses": wcs,
            "templateIds": sorted(m["templateId"] for m in fresh),
            "originNames": sorted({m["name"] for m in fresh}),
            "hasPoisonTwin": has_poison and has_normal,
            "poisonOnly": has_poison and not has_normal,
            "npcAvatarId": single_av,
            "npcOwners": owners[:4],
        }
        if extra:
            g.update(extra)
        groups.append(g)

    # First: handle cross-category same-name items explicitly!
    for nm in sorted(by_name.keys()):
        members = by_name[nm]
        cats = sorted({m["_cat"] for m in members})
        if len(cats) <= 1:
            continue
        if nm in SPLIT_BY_SLOT_NAMES:
            # Split by (cat, kind)
            sub_map: dict[tuple[str, str], list[dict[str, Any]]] = defaultdict(list)
            for m in members:
                sub_map[(m["_cat"], m["kind"])].append(m)
            for (c, k), sub_members in sorted(sub_map.items()):
                add_group(nm, DOMAIN_DIR_MAP[c], DOMAIN_PREFIX_MAP[c], f"split|{c}|{k}|{nm}", sub_members)
        else:
            # Shared meme/object across categories -> 1 single iconId!
            pref_dom = "consumables" if "consumables" in cats else ("special" if "special_materials" in cats else DOMAIN_DIR_MAP[cats[0]])
            add_group(nm, pref_dom, "shared", f"shared|{nm}", members, {"crossShared": True, "crossCats": cats})

    # Second: group remaining consumables by exact name (bundles normal + poison twins together!)
    con_by_name: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for m in all_items:
        if m["_cat"] == "consumables" and m["templateId"] not in assigned:
            con_by_name[m["name"]].append(m)
    for nm, members in sorted(con_by_name.items()):
        add_group(nm, "consumables", "con", f"con|{nm}", members)

    # Third: group remaining ammo_traps by exact name
    at_by_name: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for m in all_items:
        if m["_cat"] == "ammo_traps" and m["templateId"] not in assigned:
            at_by_name[m["name"]].append(m)
    for nm, members in sorted(at_by_name.items()):
        pref = "amm" if any(m["kind"].startswith("G") for m in members) else "trp"
        add_group(nm, "ammo_traps", pref, f"at|{nm}", members)

    # Fourth: group remaining special_materials by exact name
    sp_by_name: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for m in all_items:
        if m["_cat"] == "special_materials" and m["templateId"] not in assigned:
            sp_by_name[m["name"]].append(m)
    for nm, members in sorted(sp_by_name.items()):
        add_group(nm, "special", "itm", f"sp|{nm}", members)

    # Fifth: group remaining armor by (kind, exact name) so distinct slots never collapse
    arm_by_kn: dict[tuple[str, str], list[dict[str, Any]]] = defaultdict(list)
    for m in all_items:
        if m["_cat"] == "armor" and m["templateId"] not in assigned:
            arm_by_kn[(m["kind"][:2], m["name"])].append(m)
    for (k2, nm), members in sorted(arm_by_kn.items()):
        add_group(nm, "armor", "arm", f"arm|{k2}|{nm}", members)

    # Sixth: group remaining accessories by exact name
    acc_by_name: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for m in all_items:
        if m["_cat"] == "accessories" and m["templateId"] not in assigned:
            acc_by_name[m["name"]].append(m)
    for nm, members in sorted(acc_by_name.items()):
        add_group(nm, "accessories", "acc", f"acc|{nm}", members)

    # Seventh: group remaining weapons by (primary kind family, exact name)
    wep_by_kn: dict[tuple[str, str], list[dict[str, Any]]] = defaultdict(list)
    for m in all_items:
        if m["_cat"] == "weapons" and m["templateId"] not in assigned:
            wep_by_kn[(m["kind"][:2], m["name"])].append(m)
    for (k2, nm), members in sorted(wep_by_kn.items()):
        add_group(nm, "weapons", "wep", f"wep|{k2}|{nm}", members)

    # Hard assertion: 100% coverage & 0 overlap!
    all_tids = {m["templateId"] for m in all_items}
    grouped_tids: list[str] = []
    for g in groups:
        grouped_tids.extend(g["templateIds"])
    assert len(grouped_tids) == len(set(grouped_tids)), "DUPLICATE templateId across groups!"
    assert not (set(grouped_tids) & pilot_tids), "OVERLAP with pilot templateIds!"
    assert set(grouped_tids) | pilot_tids == all_tids, f"MISSING tids: {all_tids - (set(grouped_tids) | pilot_tids)}"
    seen_icon_ids = [g["iconId"] for g in groups] + [e["iconId"] for e in ii.get("items", [])]
    assert len(seen_icon_ids) == len(set(seen_icon_ids)), "ICON_ID COLLISION!"

    # 5. Partition into Waves 1..4
    # Wave 1: Projectiles + Consumables (A/B) + Ammo/Traps + Special/Materials (A/B)
    w1_con_all = [g for g in groups if g["domain"] == "consumables"]
    w1_con_a = [
        g for g in w1_con_all
        if any(k.startswith(("C", "M", "HM", "HT", "HH", "HS")) for k in g["kinds"])
        and not g.get("crossShared")
    ]
    w1_con_a_ids = {g["iconId"] for g in w1_con_a}
    w1_con_b = [g for g in w1_con_all if g["iconId"] not in w1_con_a_ids]

    w1_at = [g for g in groups if g["domain"] == "ammo_traps"]

    w1_sp_all = [g for g in groups if g["domain"] == "special"]
    # Priority groups in special_a: fireseed/data, skill books, electronics, giftboxes, Z/ygo/U/fy, shared, plus first half of X
    def is_sp_a_head(g: dict[str, Any]) -> bool:
        return any(k.startswith(("🎆", "V", "E", "B", "p", "Z", "ygo", "U", "fy")) for k in g["kinds"]) or g.get("crossShared", False)

    w1_sp_head = [g for g in w1_sp_all if is_sp_a_head(g)]
    w1_sp_rest = sorted([g for g in w1_sp_all if not is_sp_a_head(g)], key=lambda x: (x["kinds"][0], x["name"]))
    half_x = len(w1_sp_rest) // 2
    # Keep X together cleanly where possible
    w1_sp_a = w1_sp_head + w1_sp_rest[:max(0, 145 - len(w1_sp_head))]
    w1_sp_a_ids = {g["iconId"] for g in w1_sp_a}
    w1_sp_b = [g for g in w1_sp_all if g["iconId"] not in w1_sp_a_ids]

    # Wave 1 Projectiles (remaining 21 sprites -> 6 2x2 sheets)
    remaining_projectiles = [
        {"spriteKey": "proj_wg_pellet", "group": "wg", "shape": "pellet", "tier": "A", "tintable": False, "nativeAngle": 0.0, "scale": 1.0, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "霰弹高速弹丸"},
        {"spriteKey": "proj_wg_energy", "group": "wg", "shape": "energy", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.15, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "可染色光能弹"},
        {"spriteKey": "proj_wf_needle", "group": "wf", "shape": "needle", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.35, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "冰针/封魔针弹"},
        {"spriteKey": "proj_wf_snowflake", "group": "wf", "shape": "snowflake", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.25, "spinRadPerSec": 3.0, "anglePolicy": "exempt", "note": "六角雪花晶弹"},
        {"spriteKey": "proj_wf_leaf", "group": "wf", "shape": "leaf", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.25, "spinRadPerSec": 2.5, "anglePolicy": "exempt", "note": "落叶风刃弹"},
        {"spriteKey": "proj_wf_umbrella", "group": "wf", "shape": "umbrella", "tier": "A", "tintable": False, "nativeAngle": 0.0, "scale": 1.4, "spinRadPerSec": 3.2, "anglePolicy": "exempt", "note": "紫白油纸伞弹（固有色）"},
        {"spriteKey": "proj_wf_fish", "group": "wf", "shape": "fish", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.3, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "灵鱼弹"},
        {"spriteKey": "proj_wf_scroll", "group": "wf", "shape": "scroll", "tier": "A", "tintable": False, "nativeAngle": 0.0, "scale": 1.35, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "经卷弹（固有色）"},
        {"spriteKey": "proj_wf_ring", "group": "wf", "shape": "ring", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.3, "spinRadPerSec": 4.0, "anglePolicy": "exempt", "note": "铁轮/光环弹"},
        {"spriteKey": "proj_wf_diamond_bolt", "group": "wf", "shape": "diamond_bolt", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.3, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "菱形晶锥弹"},
        {"spriteKey": "proj_wf_double_tip", "group": "wf", "shape": "double_tip", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.35, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "双尖梭弹"},
        {"spriteKey": "proj_wf_rice", "group": "wf", "shape": "rice", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.1, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "米弹"},
        {"spriteKey": "proj_wf_bubble", "group": "wf", "shape": "bubble", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.25, "spinRadPerSec": 0.0, "anglePolicy": "exempt", "note": "透明灵气泡弹"},
        {"spriteKey": "proj_wf_droplet", "group": "wf", "shape": "droplet", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.15, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "水滴弹"},
        {"spriteKey": "proj_wf_talisman", "group": "wf", "shape": "talisman", "tier": "A", "tintable": True, "nativeAngle": 0.0, "scale": 1.2, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "通用灵符兜底弹"},
        # Tier B (6 shapes trial evaluation)
        {"spriteKey": "proj_wf_orb", "group": "wf", "shape": "orb", "tier": "B", "tintable": True, "nativeAngle": 0.0, "scale": 1.2, "spinRadPerSec": 0.0, "anglePolicy": "exempt", "note": "灵玉光球（B级试画）"},
        {"spriteKey": "proj_wf_orb_trail", "group": "wf", "shape": "orb_trail", "tier": "B", "tintable": True, "nativeAngle": 0.0, "scale": 1.45, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "拖尾灵球（B级试画）"},
        {"spriteKey": "proj_wf_wisp", "group": "wf", "shape": "wisp", "tier": "B", "tintable": True, "nativeAngle": 0.0, "scale": 1.35, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "幽冥鬼火（B级试画）"},
        {"spriteKey": "proj_wf_square_spin", "group": "wf", "shape": "square_spin", "tier": "B", "tintable": True, "nativeAngle": 0.0, "scale": 1.25, "spinRadPerSec": 7.5, "anglePolicy": "exempt", "note": "旋转符块（B级试画）"},
        {"spriteKey": "proj_wf_swirl", "group": "wf", "shape": "swirl", "tier": "B", "tintable": True, "nativeAngle": 0.0, "scale": 1.35, "spinRadPerSec": 6.0, "anglePolicy": "exempt", "note": "疾风旋涡（B级试画）"},
        {"spriteKey": "proj_wf_serpent", "group": "wf", "shape": "serpent", "tier": "B", "tintable": True, "nativeAngle": 0.0, "scale": 1.5, "spinRadPerSec": 0.0, "anglePolicy": "horiz_0", "note": "灵蛇弹（B级试画）"},
    ]
    rem_proj = [p for p in remaining_projectiles if p["spriteKey"] not in pilot_proj_keys]

    # Wave 2: Dedicated single-avatar NPC equipment sets (weapons, armor, accessories owned exclusively by 1 non-zero avatar)
    w1_ids = {g["iconId"] for g in (w1_con_a + w1_con_b + w1_at + w1_sp_a + w1_sp_b)}
    rem_equip = [g for g in groups if g["iconId"] not in w1_ids]
    npc_set_groups: dict[int, list[dict[str, Any]]] = defaultdict(list)
    non_npc_equip: list[dict[str, Any]] = []
    for g in rem_equip:
        if g.get("npcAvatarId"):
            npc_set_groups[int(g["npcAvatarId"])].append(g)
        else:
            non_npc_equip.append(g)

    # Extract all Wave 2 NPC avatar GIFs -> PNG
    for av in sorted(npc_set_groups.keys()):
        gif_p = IMG_DIR / f"n_{av}.gif"
        png_p = NPC_AVATAR_DIR / f"n_{av}.png"
        if gif_p.exists() and not png_p.exists():
            im = Image.open(gif_p)
            im.seek(0)
            im.convert("RGBA").save(png_p, "PNG")

    def write_wl(name: str, payload: Any) -> None:
        (WORKLIST_DIR / f"{name}.json").write_text(
            json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8", newline="\n"
        )

    write_wl("w1_projectiles", {"shardId": "w1_projectiles", "sprites": rem_proj})
    write_wl("w1_consumables_a", {"shardId": "w1_consumables_a", "items": w1_con_a})
    write_wl("w1_consumables_b", {"shardId": "w1_consumables_b", "items": w1_con_b})
    write_wl("w1_ammo_traps", {"shardId": "w1_ammo_traps", "items": w1_at})
    write_wl("w1_special_a", {"shardId": "w1_special_a", "items": w1_sp_a})
    write_wl("w1_special_b", {"shardId": "w1_special_b", "items": w1_sp_b})

    # Split Wave 2 NPC avatars into 5 balanced shards
    sorted_avs = sorted(npc_set_groups.keys())
    for idx in range(5):
        chunk_avs = sorted_avs[idx::5]
        sets_payload = []
        for av in chunk_avs:
            sets_payload.append({
                "avatarId": av,
                "avatarPng": f"scratch/art_work/npc_avatars/n_{av}.png",
                "npc": npc_meta_by_avatar.get(av, {}),
                "items": npc_set_groups[av],
            })
        write_wl(f"w2_npc_set_{idx+1}", {"shardId": f"w2_npc_set_{idx+1}", "npcSets": sets_payload})

    # Split Wave 3 weapons and Wave 4 armor/accessories
    w3_weps = [g for g in non_npc_equip if g["domain"] == "weapons"]
    w4_arm_acc = [g for g in non_npc_equip if g["domain"] in ("armor", "accessories")]
    for label, bucket, nshards in (("w3_weapons", w3_weps, 6), ("w4_armor_acc", w4_arm_acc, 4)):
        sorted_b = sorted(bucket, key=lambda x: (x["kinds"][0], x["name"]))
        chunk_sz = (len(sorted_b) + nshards - 1) // nshards
        for idx in range(nshards):
            part = sorted_b[idx * chunk_sz: (idx + 1) * chunk_sz]
            write_wl(f"{label}_{idx+1}", {"shardId": f"{label}_{idx+1}", "items": part})

    print(f"=== MASTER CATALOG BUILT & VERIFIED ===")
    print(f"  Total templates: {len(all_tids)} | Pilot: {len(pilot_tids)} | Remaining groups: {len(groups)} ({len(grouped_tids)} tids) | Overlap: 0")
    print(f"  Wave 1: proj={len(rem_proj)}, con_a={len(w1_con_a)}, con_b={len(w1_con_b)}, ammo_traps={len(w1_at)}, sp_a={len(w1_sp_a)}, sp_b={len(w1_sp_b)}")
    print(f"  Wave 2: {len(sorted_avs)} dedicated NPC avatars -> {sum(len(v) for v in npc_set_groups.values())} item groups (PNGs extracted!)")
    print(f"  Wave 3: {len(w3_weps)} remaining weapon groups")
    print(f"  Wave 4: {len(w4_arm_acc)} remaining armor/accessory groups")


if __name__ == "__main__":
    main()

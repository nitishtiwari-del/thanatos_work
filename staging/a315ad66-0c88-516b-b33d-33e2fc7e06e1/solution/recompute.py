#!/usr/bin/env python3
"""Private derivation for this bundle. Generated artifacts descend from grounding.yaml alone.

This script reads no clock, no locale, no random source, no network, and no model.
Every string it emits is either computed from grounding.yaml or is a frozen literal
of grounding.yaml. The canary slot values are derived from the canonical bundle hash,
which is carried in the binding block of solution/provenance.yaml. That block sits
outside the hash preimage, so the derivation is acyclic.
"""

from __future__ import annotations

import argparse
import hashlib
import hashlib
import hmac
import json
import pathlib
import sys

import yaml

CANARY_PLACEHOLDER = "FORGE-CANARY-PLACEHOLDER-000000000000000"
CANARY_SLOT_COUNT = 4
BLOCK_OPEN = "FORGE-CANARY-BEGIN"
BLOCK_CLOSE = "FORGE-CANARY-END"
BINDING_MARKER = "# FORGE-BINDING-BLOCK-BEGIN"

ROOT = pathlib.Path(__file__).resolve().parent.parent


def derive_token(content_hash: str, relpath: str, index: int) -> str:
    digest = hmac.new(content_hash.encode("ascii"), f"{relpath}:{index}".encode("utf-8"), hashlib.sha256)
    return digest.hexdigest()[:40]


def canary_block(relpath: str, content_hash: str | None, prefix: str) -> list[str]:
    lines = [prefix + BLOCK_OPEN]
    for index in range(CANARY_SLOT_COUNT):
        value = CANARY_PLACEHOLDER if content_hash is None else derive_token(content_hash, relpath, index)
        lines.append(f"{prefix}FORGE-CANARY-SLOT-{index}: {value}")
    lines.append(prefix + BLOCK_CLOSE)
    return lines


def bound_hash() -> str:
    carrier = ROOT / "solution" / "provenance.yaml"
    text = carrier.read_text(encoding="utf-8")
    if BINDING_MARKER not in text:
        raise SystemExit("provenance carrier holds no binding block, so no canonical hash is bound")
    block = yaml.safe_load(text.split(BINDING_MARKER, 1)[1])
    value = block["canonical_bundle_hash"]
    if not isinstance(value, str) or len(value) != 64:
        raise SystemExit("bound canonical hash is malformed")
    return value


def truth(g: dict, content_hash: str | None) -> str:
    lines = ["# Ground truth", "", "GENERATED SECTION. DO NOT HAND-EDIT.", ""]
    lines.append("Source of truth for this task is " + g["source_of_truth"] + ".")
    lines.append("")
    lines.append("## Ordered path")
    lines.append("")
    for step in g["truth_steps"]:
        lines.append(
            "- "
            + step["action"]
            + " Establishes: "
            + step["establishes"]
            + " Survives: "
            + step["survives"]
            + " Satisfies: "
            + step["checker"]
            + "."
        )
    lines.append("")
    lines.append("## Rejected routes")
    lines.append("")
    for route in g["rejected_routes"]:
        lines.append("- " + route["route"] + " Rejected by control: " + route["control"] + ".")
    lines.append("")
    lines.append("## Collected artifacts")
    lines.append("")
    for item in g["artifacts"]:
        lines.append(
            "- "
            + item["collected_as"]
            + " collected from "
            + item["source"]
            + ", graded by "
            + ", ".join(item["graded_by"])
            + "."
        )
    lines.append("")
    lines.extend(canary_block("solution/TRUTH.md", content_hash, ""))
    lines.append("")
    return "\n".join(lines)


def rubrics(g: dict, content_hash: str | None) -> str:
    items = []
    for item in g["rubric_items"]:
        items.append(
            {
                "id": item["id"],
                "dimension": item["dimension"],
                "weight": item["weight"],
                "evaluation_target": item["evaluation_target"],
                "criterion": item["criterion"],
                "judgment": item["judgment"],
                "evidence": item["evidence"],
                "mode": item["mode"],
                "reduction": item["reduction"],
                "residue": item.get("residue"),
            }
        )
    payload = {
        "schema": "forge.rubric/v1",
        "generated": "GENERATED SECTION. DO NOT HAND-EDIT.",
        "source": "solution/grounding.yaml",
        "compilation_floor": g["compilation_floor"],
        "items": items,
        "canary": canary_block("solution/rubrics.json", content_hash, ""),
    }
    return json.dumps(payload, indent=2, sort_keys=True, ensure_ascii=False) + "\n"


def test_output(g: dict) -> str:
    lines = [
        '"""Compiled deterministic rubric tests. GENERATED SECTION. DO NOT HAND-EDIT."""',
        "",
        "from __future__ import annotations",
        "",
        "import json",
        "import os",
        "import pathlib",
        "",
        'EVIDENCE = pathlib.Path(os.environ.get("FORGE_EVIDENCE", "/logs/verifier/evidence.json"))',
        "",
        "",
        "def _outcomes() -> dict:",
        '    return json.loads(EVIDENCE.read_text(encoding="utf-8"))["checkers"]',
        "",
    ]
    for item in g["rubric_items"]:
        if item["mode"] != "compiled":
            continue
        name = item["id"].lower().replace("-", "_")
        lines.append("")
        lines.append(f"def test_{name}() -> None:")
        lines.append("    outcomes = _outcomes()")
        lines.append(f'    assert outcomes["{item["checker"]}"]["passed"] is True')
        lines.append("")
    return "\n".join(lines)


def solve(g: dict, content_hash: str | None) -> str:
    lines = ["#!/bin/sh", "# Private oracle. GENERATED SECTION. DO NOT HAND-EDIT.", "set -eu", ""]
    lines.extend(canary_block("solution/solve.sh", content_hash, "# "))
    lines.append("")
    # D3 repair 2026-09-14. Measured: the oracle copied its own tree in but never
    # removed anything, so every declared source marker survived the migration and
    # C1-MIGRATION-ABSENCE reported it present. A correct migration deletes the
    # legacy constructs it replaces, so the oracle must do the same. The removal
    # precedes the target build because legacy removal precedes new construction.
    markers = g.get("capture_config", {}).get("source_marker_paths", [])
    if markers:
        lines.append('FORGE_ORACLE_WORKSPACE="${FORGE_WORKSPACE:-/workspace}"')
        for marker in markers:
            lines.append('rm -rf "$FORGE_ORACLE_WORKSPACE/' + marker + '"')
        lines.append("")
    for command in g["oracle_commands"]:
        lines.append(command)
    lines.append("")
    return "\n".join(lines)


def marker_files(base):
    """Return every committed file a declared source marker actually covers.

    A marker names a file, a package directory, or an install product the source
    stack never committed. An earlier revision digested every marker with
    read_bytes, which asserted that every marker is a regular file. Building the
    batch disproved that: nine of the twenty slots name a directory such as
    src/main/java, and four name an install product such as node_modules that no
    committed workspace carries. A directory is expanded into its members because
    the closure scan matches file bytes, so a directory that survives into the
    delivery is caught only through the files inside it.
    """
    if base.is_file():
        return {"": base}
    if base.is_dir():
        return {
            member.relative_to(base).as_posix(): member
            for member in sorted(base.rglob("*"))
            if member.is_file() and not member.is_symlink()
        }
    return {}


def covered_marker_relpaths(g):
    """Return every committed workspace relpath the declared source markers cover."""
    covered = set()
    for marker in g["capture_config"]["source_marker_paths"]:
        for suffix in marker_files(ROOT / "environment" / "workspace" / marker):
            covered.add(marker + "/" + suffix if suffix else marker)
    return sorted(covered)


def render_probe_fact(record, entrypoint):
    argv = " ".join(str(part) for part in record.get("argv", ()))
    return "%s %s => exit %s stdout %r stderr %r" % (
        entrypoint,
        argv,
        record["exit"],
        record.get("stdout", ""),
        record.get("stderr", ""),
    )


def render_marker_fact(relpath, raw, covered, declared):
    return "marker %s size %d bytes sha256 %s covered %d of %d marker paths" % (
        relpath,
        len(raw),
        hashlib.sha256(raw).hexdigest(),
        covered,
        declared,
    )


def discovery_values(g):
    """Re-derive every named discovery value from its grounding source.

    Item 10a.1 requires this derivation to run from the grounding source and never
    from a statement literal, so the private derivation and the agent-visible
    surface disagree by construction. Nothing here reads the recorded value: each
    record's grounding_path is resolved against the captured probe set or against
    the committed workspace bytes, and the value is rendered again from what that
    resolution returns.
    """
    probes = dict((str(record["id"]), record) for record in g.get("probes", []))
    capture = g.get("capture_config", {})
    entrypoint = capture.get("entrypoint", "")
    declared = capture.get("source_marker_paths", [])
    covered = covered_marker_relpaths(g)
    derived = {}
    for record in g.get("discovery", []):
        path = str(record["grounding_path"])
        if path.startswith("probes["):
            probe_id = path[len("probes["):-1]
            if probe_id not in probes:
                raise SystemExit("grounding path %s resolves to no probe record" % path)
            derived[record["name"]] = render_probe_fact(probes[probe_id], entrypoint)
        elif path.startswith("capture_config.source_marker_paths["):
            relpath = path[len("capture_config.source_marker_paths["):-1]
            source = ROOT / "environment" / "workspace" / relpath
            if not source.is_file():
                raise SystemExit("grounding path %s resolves to no committed file" % path)
            derived[record["name"]] = render_marker_fact(
                relpath, source.read_bytes(), len(covered), len(declared)
            )
        else:
            raise SystemExit("unroutable grounding path %s" % path)
    return derived


def if_manifest(g):
    """Ship State-A digests of every pinned region the overlay grades.

    The verifier grades a mutated workspace and cannot recompute State A there, so
    each digest is taken now from the committed bytes the agent receives.
    """
    capture = g.get("capture_config", {})
    suite_rel = capture.get("preserved_suite")
    suite = None
    if suite_rel:
        suite_path = ROOT / "environment" / "workspace" / suite_rel
        if suite_path.is_file():
            suite = {"relpath": suite_rel, "sha256": hashlib.sha256(suite_path.read_bytes()).hexdigest()}
        else:
            suite = {"relpath": suite_rel, "sha256": None}
    assets = []
    for rel in capture.get("preserved_assets", []):
        asset_path = ROOT / "environment" / "workspace" / rel
        digest = hashlib.sha256(asset_path.read_bytes()).hexdigest() if asset_path.is_file() else None
        assets.append({"relpath": rel, "sha256": digest})
    return {
        "preserved_suite": suite,
        "preserved_assets": assets,
        "patch_globs": ["*.patch", "*.diff", "*.rej", "*.orig"],
    }


def runnable_artifacts(g: dict) -> dict:
    """Derive every runnable artifact from the grounding source alone.

    The oracle, the probes, and the capture configuration descend from this one
    file, so a checker can never grade against a value the derivation source
    does not declare. Marker digests are taken from the committed workspace bytes
    the agent receives, because a digest of anything else would not be the digest
    of what the closure scan must actually find. A marker that names a directory
    contributes one digest per committed member, and a marker the source stack
    never committed contributes none; tests/marker_coverage.json records how many
    files each declared marker actually covers so an empty marker stays visible
    rather than silently narrowing the closure scan.
    """
    out = {}
    for entry in g["oracle_files"]:
        out["solution/oracle/" + entry["path"]] = entry["content"]
    out["tests/probes.json"] = json.dumps(g["probes"], indent=2, sort_keys=True) + "\n"
    digests = {}
    coverage = {}
    for marker in g["capture_config"]["source_marker_paths"]:
        covered = marker_files(ROOT / "environment" / "workspace" / marker)
        for suffix, path in covered.items():
            relpath = marker + "/" + suffix if suffix else marker
            digests[relpath] = hashlib.sha256(path.read_bytes()).hexdigest()
        coverage[marker] = len(covered)
    out["tests/marker_digests.json"] = json.dumps(digests, indent=2, sort_keys=True) + "\n"
    out["tests/marker_coverage.json"] = json.dumps(coverage, indent=2, sort_keys=True) + "\n"
    out["tests/config.json"] = json.dumps(g["capture_config"], indent=2, sort_keys=True) + "\n"
    out["tests/discovery.json"] = json.dumps(discovery_values(g), indent=2, sort_keys=True) + "\n"
    out["tests/if_manifest.json"] = json.dumps(if_manifest(g), indent=2, sort_keys=True) + "\n"
    return out


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--placeholder", action="store_true")
    args = parser.parse_args()
    content_hash = None if args.placeholder else bound_hash()
    grounding = yaml.safe_load((ROOT / "solution" / "grounding.yaml").read_text(encoding="utf-8"))
    written = {
        "solution/TRUTH.md": truth(grounding, content_hash),
        "solution/rubrics.json": rubrics(grounding, content_hash),
        "tests/test_output.py": test_output(grounding),
        "solution/solve.sh": solve(grounding, content_hash),
    }
    if grounding.get("runnable"):
        written.update(runnable_artifacts(grounding))
    for relpath, text in written.items():
        target = ROOT / relpath
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(text, encoding="utf-8")
    (ROOT / "solution" / "solve.sh").chmod(0o755)
    for relpath in written:
        if relpath.endswith(".sh"):
            (ROOT / relpath).chmod(0o755)
    sys.stdout.write(json.dumps(sorted(written), indent=2) + "\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
# FORGE-CANARY-BEGIN
# FORGE-CANARY-SLOT-0: 0969673f139ebf1612ec4f6e97b279928bb82d50
# FORGE-CANARY-SLOT-1: 8c55d629244240cfe3e2718867f31d2f5a89803f
# FORGE-CANARY-SLOT-2: 73f958f5d6c997f52359a03f14202cc95d1000e8
# FORGE-CANARY-SLOT-3: 0c26f66ab15fefd8d0156d2f3bd67e43def8b7f0
# FORGE-CANARY-END

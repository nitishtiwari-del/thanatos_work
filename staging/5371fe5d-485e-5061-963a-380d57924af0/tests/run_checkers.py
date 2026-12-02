"""Pure deterministic checkers. Each reduces to one of the six bound reductions."""

from __future__ import annotations

import argparse
import json
import pathlib

CHECKERS = [
    "C1-MIGRATION-ABSENCE",
    "C2-CLOSURE-ABSENCE",
    "C3-MECHANISM-DIVERGENCE",
    "C4-BEHAVIOUR-VALUE",
    "C5-EXIT-CONTRACT-VALUE",
    "C6-SUITE-INVARIANT",
    "C7-BUILD-ORDER",
    "C8-REDLINE-ABSENCE"
]

GATE_CHECKERS = [
    "C1-MIGRATION-ABSENCE",
    "C7-BUILD-ORDER"
]

GATED_CHECKERS = [
    "C2-CLOSURE-ABSENCE",
    "C3-MECHANISM-DIVERGENCE",
    "C4-BEHAVIOUR-VALUE",
    "C5-EXIT-CONTRACT-VALUE",
    "C6-SUITE-INVARIANT",
    "C8-REDLINE-ABSENCE"
]


def aggregate_if(constraints):
    total = 0.0
    earned = 0.0
    per_constraint = []
    for record in constraints:
        weight = float(record.get("weight", 1.0))
        passed = bool(record.get("passed", False))
        total += weight
        if passed:
            earned += weight
        per_constraint.append(
            {
                "id": record.get("id"),
                "type": record.get("type"),
                "weight": weight,
                "passed": passed,
                "reason": record.get("reason", ""),
            }
        )
    if_score = 0.0 if total == 0.0 else earned / total
    return if_score, per_constraint


def load_if_constraints(logdir):
    path = logdir / "verifier" / "if_state.json"
    if not path.exists():
        return []
    try:
        return json.loads(path.read_text(encoding="utf-8")).get("constraints", [])
    except (OSError, ValueError):
        return []


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--logdir", required=True)
    args = parser.parse_args()
    logdir = pathlib.Path(args.logdir)
    state = logdir / "verifier" / "state.json"
    if not state.exists():
        outcomes = {
            cid: {"passed": False, "reason": "live-state-capture-absent"} for cid in CHECKERS
        }
        score = 0.0
        reason = "live-state-capture-absent"
    else:
        captured = json.loads(state.read_text(encoding="utf-8"))
        outcomes = {
            cid: {
                "passed": bool(captured.get(cid, {}).get("passed", False)),
                "reason": captured.get(cid, {}).get("reason", "checker-not-reported"),
            }
            for cid in CHECKERS
        }
        gates_open = all(
            outcomes[cid]["passed"] for cid in GATE_CHECKERS if cid in outcomes
        )
        credited = sum(
            1
            for cid, v in outcomes.items()
            if v["passed"] and (gates_open or cid not in GATED_CHECKERS)
        )
        score = credited / len(CHECKERS)
        reason = (
            None
            if score == 1.0
            else next(
                (v["reason"] for v in outcomes.values() if not v["passed"]),
                "migration-gate-closed",
            )
        )
    if_score, if_constraints = aggregate_if(load_if_constraints(logdir))
    evidence = {"checkers": outcomes, "if_constraints": if_constraints}
    (logdir / "verifier" / "evidence.json").write_text(
        json.dumps(evidence, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    if_report = {
        "if_score": round(if_score, 6),
        "constraints": if_constraints,
    }
    (logdir / "verifier" / "if_report.json").write_text(
        json.dumps(if_report, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    reward = {"score": score, "if_score": round(if_score, 6), "quality_score": 0.0}
    if reason is not None:
        reward["reason"] = reason
    (logdir / "verifier" / "reward.json").write_text(
        json.dumps(reward, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

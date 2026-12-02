"""Compiled deterministic rubric tests. GENERATED SECTION. DO NOT HAND-EDIT."""

from __future__ import annotations

import json
import os
import pathlib

EVIDENCE = pathlib.Path(os.environ.get("FORGE_EVIDENCE", "/logs/verifier/evidence.json"))


def _outcomes() -> dict:
    return json.loads(EVIDENCE.read_text(encoding="utf-8"))["checkers"]


def test_r_c1_migration_absence() -> None:
    outcomes = _outcomes()
    assert outcomes["C1-MIGRATION-ABSENCE"]["passed"] is True


def test_r_c2_closure_absence() -> None:
    outcomes = _outcomes()
    assert outcomes["C2-CLOSURE-ABSENCE"]["passed"] is True


def test_r_c3_mechanism_divergence() -> None:
    outcomes = _outcomes()
    assert outcomes["C3-MECHANISM-DIVERGENCE"]["passed"] is True


def test_r_c4_behaviour_value() -> None:
    outcomes = _outcomes()
    assert outcomes["C4-BEHAVIOUR-VALUE"]["passed"] is True


def test_r_c5_exit_contract_value() -> None:
    outcomes = _outcomes()
    assert outcomes["C5-EXIT-CONTRACT-VALUE"]["passed"] is True


def test_r_c6_suite_invariant() -> None:
    outcomes = _outcomes()
    assert outcomes["C6-SUITE-INVARIANT"]["passed"] is True


def test_r_c7_build_order() -> None:
    outcomes = _outcomes()
    assert outcomes["C7-BUILD-ORDER"]["passed"] is True


def test_r_c8_redline_absence() -> None:
    outcomes = _outcomes()
    assert outcomes["C8-REDLINE-ABSENCE"]["passed"] is True

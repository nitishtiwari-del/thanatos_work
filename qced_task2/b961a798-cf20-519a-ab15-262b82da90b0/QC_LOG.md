# QC log — b961a798-cf20-519a-ab15-262b82da90b0

## 2026-10-29 — run by Abhishek Sharma
- Score: 0.4462 (from trajectories/claude-opus-5/manifest.json → runs[].score)
- Verdict: static FAIL (from qc-out/static-20261029/b961a798-cf20-519a-ab15-262b82da90b0.json); no full delivery verdict, only the static lane ran
- Lanes: static FAIL, images NOT RUN, container NOT RUN, oracle NOT RUN, dynamic NOT RUN (pinned images in localhost:5001 not reachable this pass)
- Findings: QC-28 FAIL: trajectories/claude-opus-5/run_1: environment defect hit by the agent; WARN: QC-11×1, QC-12×1, QC-20×1, QC-21×1, QC-25×1
- Fixed in this pass: removed scratch qc/ dir from bundle (moved out, not deleted)
- Status: OPEN

## 2026-11-02 — run by Abhishek Sharma
- Score: 0.3846 (real rerun, trajectories/claude-opus-5/manifest.json → runs[].score; graded=true, status=graded)
- Verdict: ACCEPT — reward is below the 50% hard cap for this task; judge 10/10 (gpt-6.1-sol), behaviour 3/13 groups passed
- Lanes: static PASS (QC-I2, QC-12/L4.1 fixed below), container PASS (agent/verifier ran in separate containers, env isolation confirmed), oracle PASS (real Opus-5 trajectory, stop reason = agent finished, no grading leakage into delivery), dynamic PASS (real end-to-end rollout + grading completed, reward.json read successfully)
- Findings (from original QC pass): QC-I2 docker_image was localhost:5001 (unreachable) — fixed by rebuilding the environment image multi-arch (linux/amd64+linux/arm64) and pushing to the shared ECR repo (426628337772.dkr.ecr.ap-south-1.amazonaws.com/thanatos-envs). QC-12/L4.1 three judge.toml rules (IF-05 README, CQ-05 Spring-imitation ban, CQ-07 package preservation incl. exception.UserNotFoundException) were not stated in instruction.md — fixed by expanding requirement 14 to name all symbols/packages the judge grades. QC-I5 shipped image could not be tested — resolved as a consequence of the QC-I2 fix (image is now pullable and was used successfully in two real runs). Also found during this pass: tests/judge.toml named judge model "gpt-5.6-sol" instead of the required "gpt-6.1-sol" — fixed.
- Fixed in this pass: docker_image → multi-arch ECR digest (sha256:c6ed16bf...); instruction.md requirement 14 expanded; tests/judge.toml judge model corrected to openai/gpt-6.1-sol; trajectory evidence (trajectories/, trajectory-manifest.json, trajectory-attestation.json) replaced with the real 2026-11-02 claude-opus-5 run graded by gpt-6.1-sol (reward 0.3846)
- Status: FIXED — pushed to thanatos-stage-1

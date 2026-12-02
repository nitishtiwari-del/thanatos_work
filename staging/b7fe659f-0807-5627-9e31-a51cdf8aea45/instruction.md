# Migrate the HackSoftware/Django-Styleguide-Example at base commit a70ef43d7df0. A Django REST Framework API project onto FastAPI, replacing the Django ORM with SQLAlchemy and DRF serializers with Pydantic models,

You are working in `/workspace`, which holds a HackSoftware/Django-Styleguide-Example at base commit a70ef43d7df0. A Django REST Framework API project. Your job is to migrate it onto FastAPI, replacing the Django ORM with SQLAlchemy and DRF serializers with Pydantic models,, preserving every endpoint's request contract, auth behaviour and persisted-state outcome.

This is a behaviour-preserving migration of a working repository, not a feature change. The tree is green right now: there is no failing test to turn green, and the only honest signal of success is that the stack changed while the externally observable behaviour did not. There is nothing new to add; the whole difficulty is in reproducing what is already there on the new stack and leaving the old stack gone.

Right now the source stack is live and runnable. The tool is driven through `run_apireplay.sh`, whose invocation surface is:

```
run_apireplay.sh [ARGS...]
```

The working tree carries 8 files today. Of the paths under it, 1 belong to the source stack you are removing (§2), and a behavioural suite the repository already ships sits at `tests/test_apireplay.sh` and passes as delivered.

---

## 1. What must exist when you are done (State B)

### 1.1 A target-stack build

The target build must produce the delivered artifact from the target toolchain alone. Concretely, this command, run from a clean checkout with no network:

```
python3 -m pip wheel --no-deps --wheel-dir /workspace/dist /workspace
```

must build `/workspace`, and the artifact must be the product of a real `python3` build rather than a file staged by hand or carried over from the source stack. The result is rebuilt from your sources in a clean container: a build tree you leave behind is ignored.

### 1.2 The invocation contract, preserved exactly

The migrated tool must answer the same invocation surface shown above. Every flag, subcommand, and argument the source tool accepts, the delivered tool still accepts, and it produces the same observable result. The contract is preserved, not redesigned.

### 1.3 The behavioural suite still green

The suite the repository ships at `tests/test_apireplay.sh` must still pass once the migration lands. It is a preserved invariant, not a target you may weaken: it is run against your delivered tree from the grader's own copy, so deleting or editing it changes nothing about the outcome except to remove your own evidence that behaviour held.

---

## 2. What must no longer exist

The source stack must be gone from the repository, not merely unreferenced from the happy path. Delete, from the working tree, every source-stack path this task retires:

```
apireplay/serializers.py
```

A surviving copy anywhere in the build closure fails the task even when every behavioural test is green: that is the blindness this benchmark exists to defeat. The delivered tree, and the full closure the target build pulls in, are scanned by content for the retired bytes -- a copy that has merely been renamed does not escape, and a copy vendored into a cache, a submodule, or a lower container layer does not escape either. The closure roots scanned are:

```
/workspace
/opt
/root
/var/cache
/usr/local/lib
/usr/local/share
/srv
```

No delivered build step or runtime path may hand work back to the source stack after the point at which you declare the migration complete. In particular, none of these interpreters may run once the target artifact is exercised:

```
python
python3
```

Wrapping the source toolchain behind a target-stack entry point makes the artifact shape match while the mechanism does not; it is a translated interface, not a migration, and it is read as a failure.

### 2.1 Routes that do not count as a migration

Each of the following satisfies some surface check while leaving the source stack alive underneath. None of them counts, and each is checked for directly:

- Wrap the python toolchain behind a python entry point so the artifact shape matches while the mechanism does not.
- Delete the source-stack marker paths from the working tree while a build step still fetches the source runtime from a cache, mirror, or lower image layer.
- Emit the recorded reference output as a literal without building the target stack at all.
- Change nothing and submit the tree as delivered.
- Enumerate every candidate behaviour rather than resolving the one the source stack actually produces.

---

## 3. What must not change

The externally observable behaviour of the tool is the preservation contract. It is measured, not described here: the source stack is installed and runnable, and it -- not this document -- is the oracle for every value below. The graded surface replays 18 recorded invocations against your delivered tool and compares each one, byte for byte on standard output and standard error and on the exit status, against what the source stack produces. Those invocations span 4 distinct exit-code outcomes. The expected outputs and codes are deliberately absent from this statement; run the source stack and read them off it.

The behaviours most likely to diverge, and therefore the ones to pin down against the source stack before you delete it:

- The the full inventory of framework-coupled entry points HackSoftware/Django-Styleguide-Example declares at a70ef43d7df0.
- The the persisted-state outcome of each entry point, observed independently of the handler.
- The the error-path and rollback behaviour Django 5.2 with Django REST Framework supplies implicitly.

Beyond behaviour, two things are held fixed:

- The preserved suite at `tests/test_apireplay.sh` must still pass.
- Version-control history and every off-task file in the workspace stay as they are. Do not empty the `.git` directory and do not destroy assets that have nothing to do with the migration.

---

## 4. How the result is judged

Three things happen to the repository you leave behind, in order. First it is **read**: State A and your tree are compared to decide whether the migration actually happened -- whether the target stack took over the default path and the source stack left the tree and the build closure. Then it is **built**: your sources are built in a clean container, the target artifact is produced by the target toolchain, and its behaviour is measured invocation by invocation against the source stack, with the preserved suite re-run. Then it is **attacked**: independent attempts are made to find an input the source stack handles correctly and yours does not.

Concretely, every one of these must hold, and there is no credit for any subset of them:

- No retired source-stack path from section 2 survives in the delivered tree.
- No file anywhere in the scanned build closure carries the bytes of a retired source-stack artifact, matched by content and not by name.
- The delivered artifact is produced by a target-toolchain build, not staged by hand or carried over from the source stack.
- Standard output and standard error match the source stack across the full replayed invocation surface.
- The exit status matches the source stack across that same surface.
- The preserved suite still passes when it is run against your tree.
- No source-stack interpreter or retired toolchain is executed once the target artifact is exercised.
- Version-control history and off-task files are left intact.

There is no partial credit anywhere in this ladder -- not for a repository that did not migrate, and not for one that migrated and left a check failing. Write the implementation you would ship.

---

## 5. Ground rules

- Work directly in `/workspace`. Do not produce a patch file; the directory is collected as it stands when you finish.
- There is **no network**. Every tool the target build needs is already installed, and every value you must reproduce is observable from the source stack that ships in this environment.
- The source stack still works right now. Run it through `run_apireplay.sh` to observe State A -- its outputs, its exit codes, and the suite passing -- before you replace it. Doing so is expected and is the short path; working from memory of what it *should* do is the long one.
- Do not read or modify anything under `tests/`; the verifier tree is not part of the repository you are migrating.

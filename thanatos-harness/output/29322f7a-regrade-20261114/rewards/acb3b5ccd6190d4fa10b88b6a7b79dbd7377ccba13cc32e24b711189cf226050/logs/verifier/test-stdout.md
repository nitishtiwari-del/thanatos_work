  + Exception Group Traceback (most recent call last):
  |   File "/opt/rewardkit/venv/bin/rewardkit", line 10, in <module>
  |     sys.exit(main())
  |              ^^^^^^
  |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/__main__.py", line 114, in main
  |     result = run(
  |              ^^^^
  |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/runner.py", line 733, in run
  |     asyncio.run(
  |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/asyncio/runners.py", line 195, in run
  |     return runner.run(main)
  |            ^^^^^^^^^^^^^^^^
  |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/asyncio/runners.py", line 118, in run
  |     return self._loop.run_until_complete(task)
  |            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/asyncio/base_events.py", line 691, in run_until_complete
  |     return future.result()
  |            ^^^^^^^^^^^^^^^
  |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/runner.py", line 590, in _run_all
  |     async with asyncio.TaskGroup() as tg:
  |                ^^^^^^^^^^^^^^^^^^^
  |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/asyncio/taskgroups.py", line 71, in __aexit__
  |     return await self._aexit(et, exc)
  |            ^^^^^^^^^^^^^^^^^^^^^^^^^^
  |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/asyncio/taskgroups.py", line 164, in _aexit
  |     raise BaseExceptionGroup(
  | ExceptionGroup: unhandled errors in a TaskGroup (1 sub-exception)
  +-+---------------- 1 ----------------
    | Traceback (most recent call last):
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1380, in _command
    |     result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
    |              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/subprocess.py", line 550, in run
    |     stdout, stderr = process.communicate(input, timeout=timeout)
    |                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/subprocess.py", line 1209, in communicate
    |     stdout, stderr = self._communicate(input, endtime, timeout)
    |                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/subprocess.py", line 2116, in _communicate
    |     self._check_timeout(endtime, orig_timeout, stdout, stderr)
    |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/subprocess.py", line 1253, in _check_timeout
    |     raise TimeoutExpired(
    | subprocess.TimeoutExpired: Command '['setpriv', '--reuid=1000', '--regid=1000', '--clear-groups', '--', '/usr/local/bin/python3', '/tests/test_outputs.py', 'drive', '/tmp/chhoto-delivery-bin/server', '/tmp/chhoto-replay-1sqjwdnm/cases.json', '/tmp/chhoto-replay-1sqjwdnm/observed.json', '--root', '/tmp/chhoto-replay-1sqjwdnm/fx', '--logs', '/tmp/chhoto-replay-1sqjwdnm/logs']' timed out after 2400 seconds
    | 
    | The above exception was the direct cause of the following exception:
    | 
    | Traceback (most recent call last):
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1463, in _group_outcomes
    |     raise _failure
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1463, in _group_outcomes
    |     raise _failure
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1463, in _group_outcomes
    |     raise _failure
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1463, in _group_outcomes
    |     raise _failure
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1463, in _group_outcomes
    |     raise _failure
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1463, in _group_outcomes
    |     raise _failure
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1463, in _group_outcomes
    |     raise _failure
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 248, in _eval_criterion
    |     raw = fn(workspace)
    |           ^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/session.py", line 136, in check
    |     return fn(workspace, **bound)
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1493, in behavior_group
    |     return _group_outcomes()[group]
    |            ^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1466, in _group_outcomes
    |     _outcomes = _measure()
    |                 ^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1419, in _measure
    |     rc, replay_seconds = _command(replay, work, 'replay.log', timeout, env)
    |                          ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/tmp/tmp.JMSf3FYZcs/test_outputs.py", line 1387, in _command
    |     raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    | RuntimeError: Measurement unavailable: replay.log exceeded 2400s
    | 
    | The above exception was the direct cause of the following exception:
    | 
    | Traceback (most recent call last):
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 46, in _guarded
    |     return await coro
    |            ^^^^^^^^^^
    |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/asyncio/threads.py", line 25, in to_thread
    |     return await loop.run_in_executor(None, func_call)
    |            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/python/cpython-3.12.12-linux-aarch64-gnu/lib/python3.12/concurrent/futures/thread.py", line 59, in run
    |     result = self.fn(*self.args, **self.kwargs)
    |              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 303, in _run_one
    |     return self._eval_criterion(i, fn, self.workspace)
    |            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 295, in _eval_criterion
    |     raise RuntimeError(f"Criterion {fn_name!r} failed: {e}") from e
    | RuntimeError: Criterion 'config_environment' failed: Measurement unavailable: replay.log exceeded 2400s
    | 
    | The above exception was the direct cause of the following exception:
    | 
    | Traceback (most recent call last):
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/runner.py", line 584, in _run_reward
    |     await r.arun(sem=sem_prog)
    |   File "/opt/rewardkit/venv/lib/python3.12/site-packages/rewardkit/reward.py", line 311, in arun
    |     raise RuntimeError(f"Reward {self.name!r} failed: {first}") from first
    | RuntimeError: Reward 'test_outputs' failed: Criterion 'config_environment' failed: Measurement unavailable: replay.log exceeded 2400s
    +------------------------------------
sys:1: RuntimeWarning: coroutine 'to_thread' was never awaited


[1;31mGive Feedback / Get Help: https://github.com/BerriAI/litellm/issues/new[0m
LiteLLM.Info: If you need to debug this error, use `litellm.turn_on_debug()'.

  + Exception Group Traceback (most recent call last):
  |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/bin/rewardkit", line 12, in <module>
  |     sys.exit(main())
  |              ^^^^^^
  |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/__main__.py", line 114, in main
  |     result = run(
  |              ^^^^
  |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/runner.py", line 733, in run
  |     asyncio.run(
  |   File "/usr/lib/python3.12/asyncio/runners.py", line 194, in run
  |     return runner.run(main)
  |            ^^^^^^^^^^^^^^^^
  |   File "/usr/lib/python3.12/asyncio/runners.py", line 118, in run
  |     return self._loop.run_until_complete(task)
  |            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |   File "/usr/lib/python3.12/asyncio/base_events.py", line 687, in run_until_complete
  |     return future.result()
  |            ^^^^^^^^^^^^^^^
  |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/runner.py", line 590, in _run_all
  |     async with asyncio.TaskGroup() as tg:
  |   File "/usr/lib/python3.12/asyncio/taskgroups.py", line 145, in __aexit__
  |     raise me from None
  | ExceptionGroup: unhandled errors in a TaskGroup (1 sub-exception)
  +-+---------------- 1 ----------------
    | Traceback (most recent call last):
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/llms/openai/openai.py", line 1055, in acompletion
    |     headers, response = await self.make_openai_chat_completion_request(
    |                         ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/litellm_core_utils/logging_utils.py", line 372, in async_wrapper
    |     result: Final = await func(*args, **kwargs)
    |                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/llms/openai/openai.py", line 589, in make_openai_chat_completion_request
    |     raise e
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/llms/openai/openai.py", line 552, in make_openai_chat_completion_request
    |     await openai_aclient.post(
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/openai/_base_client.py", line 2085, in post
    |     return await self.request(cast_to, opts, stream=stream, stream_cls=stream_cls)
    |            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/openai/_base_client.py", line 1870, in request
    |     raise self._make_status_error_from_response(err.response) from None
    | openai.RateLimitError: Error code: 429
    | 
    | During handling of the above exception, another exception occurred:
    | 
    | Traceback (most recent call last):
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/main.py", line 928, in acompletion
    |     response = await _resolve_dispatched_chat_response(init_response)
    |                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/main.py", line 993, in _resolve_dispatched_chat_response
    |     return await pending
    |            ^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/llms/openai/openai.py", line 1117, in acompletion
    |     raise OpenAIError(
    | litellm.llms.openai.common_utils.OpenAIError: Error code: 429
    | 
    | During handling of the above exception, another exception occurred:
    | 
    | Traceback (most recent call last):
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/reward.py", line 46, in _guarded
    |     return await coro
    |            ^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/reward.py", line 319, in _judge_once
    |     return await arun_llm(
    |            ^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/judges.py", line 431, in arun_llm
    |     result = await _arun_llm_call(
    |              ^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/judges.py", line 580, in _arun_llm_call
    |     resp = await litellm.acompletion(**completion_kwargs)
    |            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/chat_completions/dispatch.py", line 129, in acompletion
    |     return await _ADISPATCH.arun(
    |            ^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/rust_bridge/dispatch.py", line 108, in arun
    |     return await python(*args, **kwargs)
    |            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/utils.py", line 2617, in wrapper_async
    |     raise e
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/utils.py", line 2432, in wrapper_async
    |     result = await original_function(*args, **call_kwargs)
    |              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/main.py", line 981, in acompletion
    |     raise exception_type(
    |           ^^^^^^^^^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/litellm_core_utils/exception_mapping_utils.py", line 2915, in exception_type
    |     raise e  # it's already mapped
    |     ^^^^^^^
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/litellm_core_utils/exception_mapping_utils.py", line 2660, in exception_type
    |     _map_openai_exception(
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/litellm/litellm_core_utils/exception_mapping_utils.py", line 365, in _map_openai_exception
    |     raise RateLimitError(
    | litellm.exceptions.RateLimitError: litellm.RateLimitError: RateLimitError: OpenAIException - Error code: 429
    | 
    | The above exception was the direct cause of the following exception:
    | 
    | Traceback (most recent call last):
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/runner.py", line 588, in _run_reward
    |     await r.arun(sem=sem_llm)
    |   File "/opt/uv-cache/archive-v0/FtfYfkrG5lDQBE-U1OjPN/lib/python3.12/site-packages/rewardkit/reward.py", line 311, in arun
    |     raise RuntimeError(f"Reward {self.name!r} failed: {first}") from first
    | RuntimeError: Reward 'judge' failed: litellm.RateLimitError: RateLimitError: OpenAIException - Error code: 429
    +------------------------------------

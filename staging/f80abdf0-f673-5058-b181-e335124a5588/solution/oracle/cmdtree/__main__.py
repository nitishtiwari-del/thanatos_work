"""Enable ``python3 -m cmdtree`` as the entrypoint invocation."""

from .cli import main

if __name__ == "__main__":
    raise SystemExit(main())

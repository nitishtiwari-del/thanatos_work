#!/bin/sh
"/thanatos-artifacts/agent-invocation.sh" 2>&1 | "/thanatos-artifacts/stamp.sh" | tee -a "/thanatos-artifacts/agent-stream.tsv"
if command -v tmux >/dev/null 2>&1; then
    tmux capture-pane -p -t thanatos-agent > "/thanatos-artifacts/pane.txt.partial" 2>/dev/null \
        && mv "/thanatos-artifacts/pane.txt.partial" "/thanatos-artifacts/pane.txt"
fi

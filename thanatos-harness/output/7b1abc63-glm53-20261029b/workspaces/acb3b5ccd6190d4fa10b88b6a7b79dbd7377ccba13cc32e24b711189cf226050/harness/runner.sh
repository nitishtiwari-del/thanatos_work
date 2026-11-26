#!/bin/sh
# THANATOS agent runner. Generated from agent_sandbox.RUNNER_SCRIPT; every
# decision below is argued in that module's docstring.
set -u

ART="${THANATOS_AGENT_ARTIFACTS:?THANATOS_AGENT_ARTIFACTS is unset}"
STREAM="$ART/agent-stream.tsv"
CAST="$ART/recording.cast"
PANE="$ART/pane.txt"
EXITFILE="$ART/exit-code"
ABSENT="$ART/recorder-unavailable"
INNER="$ART/agent-invocation.sh"
STAMPER="$ART/stamp.sh"
RECORDED="$ART/recorded.sh"
SESSION="thanatos-agent"

mkdir -p "$ART"
: > "$STREAM"

have() { command -v "$1" >/dev/null 2>&1; }

# Renders one argument as a single-quoted shell word. The sed expression turns
# each embedded quote into the '\'' escape sequence, which is the only portable
# way to carry a quote through single quoting.
quote() {
    printf "'"
    printf '%s' "$1" | sed "s/'/'\\\\''/g"
    printf "' "
}

CMD=''
for arg in "$@"; do
    CMD="$CMD$(quote "$arg")"
done

# The agent records its own status. A pipeline reports the status of its LAST
# stage, so reading $? after piping the agent into the stamper would file the
# stamper's success as the agent's exit code.
{
    printf '#!/bin/sh\n'
    printf '%s\n' "$CMD"
    printf 'printf "%%s\\n" "$?" > %s\n' "$EXITFILE"
} > "$INNER"
chmod 755 "$INNER"

# Lines are stamped where they are observed, at the instant they arrive. No
# later reader is permitted to invent a time for a line it did not watch appear.
{
    printf '#!/bin/sh\n'
    printf 'while IFS= read -r line; do\n'
    printf '    printf "%%s\\t%%s\\n" "$(date -u +%%Y-%%m-%%dT%%H:%%M:%%SZ)" "$line"\n'
    printf 'done\n'
} > "$STAMPER"
chmod 755 "$STAMPER"

# tee keeps the stamped stream on the terminal as well as in the file. Without
# it the pane and the asciicast would both be blank, because every byte would
# have gone down the pipe instead of to the tty.
{
    printf '#!/bin/sh\n'
    printf '"%s" 2>&1 | "%s" | tee -a "%s"\n' "$INNER" "$STAMPER" "$STREAM"
    printf 'if command -v tmux >/dev/null 2>&1; then\n'
    printf '    tmux capture-pane -p -t %s > "%s.partial" 2>/dev/null \\\n' \
        "$SESSION" "$PANE"
    printf '        && mv "%s.partial" "%s"\n' "$PANE" "$PANE"
    printf 'fi\n'
} > "$RECORDED"
chmod 755 "$RECORDED"

have date || printf 'date\n' >> "$ABSENT"
have tmux || printf 'tmux\n' >> "$ABSENT"
have asciinema || printf 'asciinema\n' >> "$ABSENT"

if have tmux && have asciinema; then
    tmux new-session -d -s "$SESSION" -x 200 -y 50 \
        "asciinema rec --quiet --overwrite --command $(quote "$RECORDED") $(quote "$CAST")"
    while tmux has-session -t "$SESSION" 2>/dev/null; do
        sleep 1
    done
else
    # No recorder, so no recording and no pane. An empty recording.cast written
    # here would read as a session that produced nothing, which is a lie about
    # a session that was simply never recorded.
    "$RECORDED"
fi

exit 0

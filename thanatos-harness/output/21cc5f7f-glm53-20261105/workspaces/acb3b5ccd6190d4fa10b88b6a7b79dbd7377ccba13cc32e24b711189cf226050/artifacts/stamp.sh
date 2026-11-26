#!/bin/sh
while IFS= read -r line; do
    printf "%s\t%s\n" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$line"
done

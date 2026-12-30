#!/usr/bin/env bash
# Keep the original installation command working.
exec "$(dirname "$0")/../install.sh" "$@"

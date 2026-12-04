#!/usr/bin/env bash
# Runs revive on the module in the current directory, with the .revive.toml
# beside scripts/, in two passes: revive type-checks a directory as one
# package, so where package x and package x_test share a directory one of
# them loses its findings at random.
#
# Usage: scripts/lint.sh github.com/mgechev/revive@<version>
set -euo pipefail

revive=${1:?usage: scripts/lint.sh github.com/mgechev/revive@<version>}
config=$(dirname "$0")/../.revive.toml

# External test files, from the directories revive's ./... walks.
ext=()
while IFS= read -r f; do
	if grep -qE '^package [A-Za-z0-9_]+_test$' "$f"; then ext+=("$f"); fi
done < <(find . -type d \( -name '.?*' -o -name '_*' -o -name testdata -o -name vendor \) -prune \
	-o -type f -name '*_test.go' -print | sed 's|^\./||')

# Any -exclude replaces revive's default one for vendor/.
excl=(-exclude vendor/...)
for f in ${ext[@]+"${ext[@]}"}; do excl+=(-exclude "$f"); done

status=0
go run "$revive" -set_exit_status -config "$config" "${excl[@]}" ./... || status=1
if [ ${#ext[@]} -gt 0 ]; then
	go run "$revive" -set_exit_status -config "$config" "${ext[@]}" || status=1
fi
exit $status

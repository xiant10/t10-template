#!/bin/sh
# Runs a Go tool on each module built from modules/<id>/src/, in the image of its Dockerfile's
# `build` stage, so nothing needs installing here. The module's files are mounted, so what the
# tool writes lands in the project.
#
#   scripts/modtool.sh fmt                 # gofmt -w: what the `test` stage's gofmt check wants
#   scripts/modtool.sh ontology            # UPDATE_ONTOLOGY=1: writes src/module/ontology.json from the code
#
# Every module built in the project, or MODULE=<id> for one.
set -eu
cd "$(dirname "$0")/../.."
what=${1:-}
case "$what" in
fmt | ontology) ;;
*) echo "usage: modtool.sh fmt|ontology (MODULE=<id> for one)" >&2; exit 2 ;;
esac
list=$(python3 -I -B platform/scripts/lib.py built ${MODULE:-})
if [ -z "$list" ]; then
	echo "no module is built in this project yet: make new-module"
	exit 0
fi
project=$(python3 -I -B platform/scripts/lib.py setting local PROJECT_NAME)-modtool
while read -r id src _; do
	echo "== $id: $src"
	image=$project-$id
	docker build --target build -t "$image" "$src" >/dev/null
	case "$what" in
	fmt)
		docker run --rm -v "$PWD/$src:/src" -w /src "$image" gofmt -w .
		;;
	ontology)
		# The test is the one that keeps module/ontology.json equal to the code; with the variable
		# set it writes the file instead. The module cache is a volume, so a rerun doesn't download.
		docker run --rm -v "$PWD/$src:/src" -v "$project-gomod:/go/pkg/mod" -w /src -e UPDATE_ONTOLOGY=1 \
			"$image" go test -run 'TestOntologyIsPinned' .
		;;
	esac
done <<EOT
$list
EOT

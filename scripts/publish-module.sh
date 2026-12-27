#!/usr/bin/env bash
# Tags vX.Y.Z a commit apart from any branch, holding the current one and its built admin (ADR-0018).
# Usage: publish-module.sh vX.Y.Z. The tag is made here, never pushed.
set -euo pipefail

tag=v${1#v}

# Go asks for another import path from v2 on.
if ! [[ $tag =~ ^v[01]\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z][0-9A-Za-z.-]*)?$ ]]; then
    echo "invalid version '$tag': vX.Y.Z is expected, X being 0 or 1" >&2
    exit 1
fi
if [ -n "$(git status --porcelain)" ]; then
    echo "the working tree has changes: a version is published from a commit" >&2
    exit 1
fi
if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
    echo "$tag is already published: a version of a Go package never changes" >&2
    exit 1
fi
if [ ! -f web/dist/index.html ]; then
    echo "the admin is not built: run mise run build-front first" >&2
    exit 1
fi

commit=$(git rev-parse --short HEAD)
build_date=$(TZ=UTC git log -1 --date=format-local:%Y-%m-%d --format=%cd)

index=$(mktemp -d)
trap 'rm -r "$index"' EXIT
export GIT_INDEX_FILE=$index/index

# A project that imports the package builds it without -ldflags: its identity is in the source.
source=$(sed \
    -e "s/\"dev\"$/\"$tag\"/" \
    -e "s/\(Commit  *= \)\"unknown\"$/\1\"$commit\"/" \
    -e "s/\(BuildDate = \)\"unknown\"$/\1\"$build_date\"/" \
    internal/version/version.go)
for value in "$tag" "$commit" "$build_date"; do
    if ! grep -qF "= \"$value\"" <<<"$source"; then
        echo "internal/version/version.go no longer takes $value" >&2
        exit 1
    fi
done
stamped=$(git hash-object -w --stdin <<<"$source")

git read-tree HEAD
git add --force web/dist
git update-index --cacheinfo "100644,$stamped,internal/version/version.go"
published=$(git commit-tree "$(git write-tree)" -p HEAD -m "build: publish $tag with its admin")
git tag "$tag" "$published"
echo "$tag -> $published"

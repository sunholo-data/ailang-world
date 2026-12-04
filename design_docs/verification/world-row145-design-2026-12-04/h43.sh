#!/bin/bash
# H43/H44 (iteration 482, controller, for the r2 quorum objections).
# H43: after the stdin launch gate consumes "go\n" and the holder closes the write end, does the launched
#      command see an immediately-EOF stdin with 0 unread bytes (as /dev/null gave it before)? Real srt 0.0.78.
# H44: the private gitdir built by read-tree from a base_sha captured BEFORE the clone:
#      (a) works when the live linked worktree has NO index file; (b) is immune to live staging/commits
#      between the base capture and the clone; (c) keeps pre-existing dirty files out of the delta (they are
#      in the before AND after listing); (d) what an UNBORN HEAD gives (the refusal case).
set -u
SRT=/tmp/iter482-srt/node_modules/@anthropic-ai/sandbox-runtime/dist/cli.js
P=/private/tmp/iter482-probe43; rm -rf "$P"; mkdir -p "$P/w"
cat > "$P/s.json" <<EOF
{"filesystem":{"denyRead":[],"allowRead":[],"allowWrite":["$P/w"],"denyWrite":[]},"network":{"allowedDomains":[],"deniedDomains":[]}}
EOF
GATE='IFS= read -r g || exit 125; [ "$g" = go ] || exit 125; /usr/bin/env -i "$@"; exit $?'
echo "== H43: stdin seen by the command after release"
(cd "$P/w" && printf 'go\n' | node "$SRT" --settings "$P/s.json" -- /bin/sh -c "$GATE" world-exec /bin/sh -c 'n=$(/usr/bin/wc -c | tr -d " "); echo "stdin_bytes_after_release=$n"'; echo "  rc=$?")
echo "  control: extra bytes after the release line ARE visible to the command (proves the instrument reads stdin):"
(cd "$P/w" && printf 'go\nXYZ' | node "$SRT" --settings "$P/s.json" -- /bin/sh -c "$GATE" world-exec /bin/sh -c 'n=$(/usr/bin/wc -c | tr -d " "); echo "stdin_bytes_after_release=$n"'; echo "  rc=$?")
G="git -c user.email=p@x -c user.name=p"
mk() { # $1 dir -> repo + linked worktree ep1 with tracked a.txt, b.txt
  rm -rf "$1"; mkdir -p "$1"; git init -q "$1/repo"; echo a > "$1/repo/a.txt"; echo b > "$1/repo/b.txt"
  git -C "$1/repo" add . && $G -C "$1/repo" commit -q -m base && git -C "$1/repo" worktree add -q "$1/ep1" -b ep1
}
private_gitdir() { # $1 live gitdir, $2 private gitdir, $3 base sha -> commondir + HEAD + read-tree index
  rm -rf "$2"; mkdir -p "$2"; echo "$(cd "$1" && cd "$(cat commondir)" && pwd)" > "$2/commondir"; echo "$3" > "$2/HEAD"
  GIT_DIR="$2" git read-tree "$3"
}
pstatus() { GIT_OPTIONAL_LOCKS=0 GIT_DIR="$1" GIT_WORK_TREE="$2" git status --porcelain --untracked-files=all | sort | tr '\n' ' '; }
echo "== H44a: live linked worktree with NO index file"
mk "$P/a"; GD="$P/a/repo/.git/worktrees/ep1"; rm -f "$GD/index"
echo "  live 'git status' with index removed: $(git -C "$P/a/ep1" status --porcelain | sort | tr '\n' ' ')"
base=$(git -C "$P/a/ep1" rev-parse HEAD); cp -c -R "$P/a/ep1" "$P/a/snap"
private_gitdir "$GD" "$P/a/pg" "$base"; echo "  read-tree rc=$?; private status on snapshot: [$(pstatus "$P/a/pg" "$P/a/snap")]  (expect empty)"
echo "== H44b: live staging + commit AFTER base capture, BEFORE clone"
mk "$P/b"; GD="$P/b/repo/.git/worktrees/ep1"
base=$(git -C "$P/b/ep1" rev-parse HEAD)
echo changed > "$P/b/ep1/a.txt"; git -C "$P/b/ep1" add a.txt; $G -C "$P/b/ep1" commit -q -m live
cp -c -R "$P/b/ep1" "$P/b/snap"
private_gitdir "$GD" "$P/b/pg" "$base"
before=$(pstatus "$P/b/pg" "$P/b/snap"); echo run > "$P/b/snap/run.txt"; after=$(pstatus "$P/b/pg" "$P/b/snap")
echo "  before=[$before] after=[$after]"
echo "  (the live commit makes a.txt dirty vs base in BOTH listings; the delta is after-minus-before = run.txt only)"
echo "  control, copied-index approach (r2 H39 F2 shape) taken AFTER the live commit: index=$(git -C "$P/b/ep1" rev-parse HEAD | cut -c1-8) vs pinned HEAD=$(echo $base | cut -c1-8)"
mkdir -p "$P/b/pg2"; cp "$P/b/pg/commondir" "$P/b/pg2/"; echo "$base" > "$P/b/pg2/HEAD"; cp "$GD/index" "$P/b/pg2/index"
echo "  copied-index status on snapshot BEFORE run: [$(pstatus "$P/b/pg2" "$P/b/snap")]"
echo "== H44d: unborn HEAD (linked worktree on an orphan branch with no commit)"
rm -rf "$P/d"; mkdir -p "$P/d"; git init -q "$P/d/repo"; $G -C "$P/d/repo" commit -q --allow-empty -m root
git -C "$P/d/repo" worktree add -q --orphan -b orph "$P/d/ep1" 2>&1 | head -2
git -C "$P/d/ep1" rev-parse --verify HEAD >/dev/null 2>&1; echo "  rev-parse --verify HEAD rc=$? (non-zero = unborn; see H44e for the private-gitdir handling)"
echo "== H44e: unborn HEAD -> private gitdir with symbolic HEAD to a nonexistent ref and NO index (today's live behaviour is listing all as untracked)"
GD="$P/d/repo/.git/worktrees/ep1"; echo x > "$P/d/ep1/x.txt"
echo "  live today: [$(git -C "$P/d/ep1" status --porcelain --untracked-files=all | sort | tr '\n' ' ')]"
cp -c -R "$P/d/ep1" "$P/d/snap"; rm -rf "$P/d/pg"; mkdir -p "$P/d/pg"
echo "$(cd "$GD" && cd "$(cat commondir)" && pwd)" > "$P/d/pg/commondir"; echo "ref: refs/world-exec/unborn" > "$P/d/pg/HEAD"
b=$(pstatus "$P/d/pg" "$P/d/snap"); echo run > "$P/d/snap/run.txt"; a=$(pstatus "$P/d/pg" "$P/d/snap")
echo "  private before=[$b] after=[$a]  (delta = run.txt only)"

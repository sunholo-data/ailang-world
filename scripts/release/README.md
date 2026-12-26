# Cutting a prebuilt release

`build_release.sh` builds the assets locally. It uploads nothing, and no CI job runs it.

## Build

From a clean checkout, with `HEAD` tagged:

```sh
git tag vX.Y.Z
scripts/release/build_release.sh --version vX.Y.Z --out /tmp/world-release
```

It needs Go (the version in `go.mod`), git and tar. Both platforms cross-compile from either one.
Add `--app` on macOS with cargo to include `World.app.zip`. For a trial run without a tag, or
from a dirty tree, add `--allow-dirty`; do not publish those files.

| File | What it is |
|---|---|
| `ailang-world-X.Y.Z-darwin-arm64.tar.gz` | `bin/ailang-worldd`, `bin/world-publish`, `packages/se-tools/`, `apps/docparse/docparse.connector.json`, `LICENSE` |
| `ailang-world-X.Y.Z-linux-amd64.tar.gz` | the same for Linux |
| `World.app.zip` | the macOS app (only with `--app`) |
| `SHA256SUMS` | the digest of every file above |
| `ailang-world.rb` | the Homebrew formula, rendered from `ailang-world.rb.tmpl` |

Check that the build is stamped with the tagged commit and is not marked modified:

```sh
tar -xzf /tmp/world-release/ailang-world-X.Y.Z-darwin-arm64.tar.gz -C /tmp
/tmp/ailang-world-X.Y.Z-darwin-arm64/bin/ailang-worldd version
```

## Publish

These steps are yours to run; a published asset is hard to take back.

```sh
git push origin vX.Y.Z
cd /tmp/world-release
gh release create vX.Y.Z --verify-tag --title vX.Y.Z ./*.tar.gz SHA256SUMS   # and World.app.zip
```

Then copy `ailang-world.rb` to `Formula/ailang-world.rb` in the Homebrew tap repository and push
it. The formula's URLs work only once the release is public. Test it before announcing it:

```sh
brew install --formula <tap>/ailang-world && brew test ailang-world
```

## What a user does

```sh
brew install <tap>/ailang-world    # or unpack the archive and run bin/ailang-worldd
ailang-worldd onboard
```

`onboard` finds the tools manifest in the unpacked archive or in Homebrew's `share/ailang-world`,
and prints the exact commands for the remaining attended steps.

`World.app` is neither signed with a Developer ID nor notarized, so macOS blocks a downloaded copy
on first open until the user allows it in System Settings, under Privacy & Security. Building it
locally with `desktop/make-app.sh --install` avoids that.

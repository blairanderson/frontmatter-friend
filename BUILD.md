# BUILD.md

## Distribution Options

### 1. `go install` (works today, requires Go on target machine)

Once pushed to GitHub, anyone can run:

```bash
go install github.com/blairanderson/frontmatter-friend/cmd/frontmatter-friend@latest
```

This installs a binary named `frontmatter-friend` into `$GOPATH/bin`. Rename it to `ff` for the short name:

```bash
mv "$(go env GOPATH)/bin/frontmatter-friend" "$(go env GOPATH)/bin/ff"
```

`go install` names the binary after the package directory, so the shorter name requires either a rename step or a local build (`go build -o ff ./cmd/frontmatter-friend`).

### 2. GitHub Releases with GoReleaser (prebuilt binaries, no Go required)

[GoReleaser](https://goreleaser.com/) cross-compiles for macOS/Linux/Windows and uploads binaries to GitHub Releases on each git tag.

Setup:
1. Install: `brew install goreleaser`
2. Add `.goreleaser.yaml` config
3. Add GitHub Actions workflow to run on tag push
4. Tag a release: `git tag v0.1.0 && git push --tags`

Users download the binary for their platform from the Releases page.

### 3. Homebrew Tap (Mac-native install)

GoReleaser can auto-generate a Homebrew formula into a separate tap repo (`blairanderson/homebrew-tap`).

Once configured, users run:

```bash
brew install blairanderson/tap/frontmatter-friend
```

### Recommended path

Start with option 1 (free, zero config). Add GoReleaser when ready for broader distribution — it handles options 2 and 3 together.

# Contributing

Thanks for your interest in contributing to mmbridge!

## Commit messages

Always use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
for commit messages. A commit message has the form:

```
<type>(<optional scope>): <description>
```

Common types include `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, and
`ci`. For example:

```
feat(matrix): support media relaying
fix(config): fall back to FIFO when RCON address is unset
```

## Releases

Releases are driven by git tags. To publish a release, tag a commit that is
already on `main` (and contains the release workflow) and push the tag:

```
git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z
```

The release workflow then builds statically linked binaries for Linux
(amd64, arm64, armv6, armv7), macOS (amd64, arm64), and Windows (amd64,
arm64) from the tagged commit, publishes a GitHub release with
auto-generated notes, and uploads the archives plus `SHA256SUMS` checksums.

The version number comes from the tag itself, not from commit types.
Conventional Commits remain the required commit style; GitHub uses them to
generate the release notes. Pull requests can additionally be labeled
(`feat`, `bug`, `dependencies`) to land in the matching section of the notes
(see `.github/release.yml`); unlabeled pull requests and direct commits are
grouped under "Other changes".

The workflow also keeps the Nix package in sync: after publishing, it commits
`chore(flake): bump version to vX.Y.Z` to `main`, updating the `version`
attribute in `flake.nix` (a no-op when it already matches). No further manual
steps are needed to publish a release.

## Building and testing

- Build: `go build ./cmd/mmbridge/`
- Verify: `go vet ./... && gofmt -l .` (gofmt output must be empty), then
  `go test ./...`

See `AGENTS.md` for an overview of the codebase architecture and gotchas.

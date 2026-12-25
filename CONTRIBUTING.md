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

Releases are automated with
[release-please](https://github.com/googleapis/release-please-action). It reads
Conventional Commits on `main`, opens a release PR that updates `CHANGELOG.md`
and the `version` in `flake.nix`, and — once the PR is merged — publishes a
GitHub release with prebuilt, statically linked binaries for Linux (amd64,
arm64, armv6, armv7), macOS (amd64, arm64), and Windows (amd64, arm64), plus
`SHA256SUMS` checksums. The first release is 0.1.0; later versions bump from
there.

Commit types therefore control releases and version numbers:

- `feat:` bumps the minor version, `fix:` bumps the patch version.
- `feat!:` (or a `BREAKING CHANGE:` footer) bumps the major version.
- `docs:`, `chore:`, `ci:`, `test:`, and similar types do not trigger a release.

## Building and testing

- Build: `go build ./cmd/mmbridge/`
- Verify: `go vet ./... && gofmt -l .` (gofmt output must be empty), then
  `go test ./...`

See `AGENTS.md` for an overview of the codebase architecture and gotchas.

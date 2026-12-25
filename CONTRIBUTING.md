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

## Building and testing

- Build: `go build ./cmd/mmbridge/`
- Verify: `go vet ./... && gofmt -l .` (gofmt output must be empty), then
  `go test ./...`

See `AGENTS.md` for an overview of the codebase architecture and gotchas.

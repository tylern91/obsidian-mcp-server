## Summary

<!-- What changed, and why. Link an issue if there is one. -->

## Test plan

<!-- Check off what you actually ran. See CONTRIBUTING.md for the full local gate. -->

- [ ] `make lint` (go vet + gofmt -l check)
- [ ] `make test` (`go test -race ./...`)
- [ ] `make build`
- [ ] `govulncheck ./...` (if `go.mod`/`go.sum` changed)

## Not verified

<!-- Anything you could not run or check (a CI-only job, a platform you lack), or "none". -->

<!--
## Migration

Optional — only if this PR changes on-disk format, config keys, env vars, or
CLI flags in a way users need to act on. If present, this section is copied
verbatim into the GitHub release notes by scripts/build-release-notes.sh.
-->

---

**Before merging, apply exactly one label:** `release:patch`, `release:minor`,
`release:major`, or `skip-release` (docs-only changes use `skip-release`, not
`release:patch` — see CONTRIBUTING.md). If this is a breaking change, also add
`breaking-change` or use a `!` in the PR title (`feat(scope)!: ...`).

**Because merges are squash-only, this PR's title becomes the commit
message** — title it accordingly.

To preview the release notes this PR would produce without actually tagging
a release, add this exact line anywhere in this PR body: `<!-- release-dry-run -->`

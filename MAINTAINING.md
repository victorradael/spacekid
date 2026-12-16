# Maintaining SpaceKid

Material for maintainers. User documentation lives in `README.md`.

## Development

The CLI is written in Go with the standard library only (no third-party
modules). This is an internal implementation detail: users only download the
binary. With the Go version in `go.mod` installed:

```bash
go test ./...                      # all tests (the scan/sync tests need git and sh)
go build -o spacekid .             # a local binary, ignored by git
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

Everything `init` writes comes from `templates/`, embedded in the binary.

## Releasing

Releases are automatic. Every push to `main` is evaluated from its commit
messages ([Conventional Commits](https://www.conventionalcommits.org/)); if a
user-visible change is found, a GitHub Release with generated notes is
created and the binaries are attached to it.

| Commit | Effect |
|---|---|
| `fix: ...` | patch release (`1.2.3` → `1.2.4`) |
| `feat: ...` | minor release (`1.2.3` → `1.3.0`) |
| `BREAKING CHANGE:` footer (or `feat!:`) | major release (`1.2.3` → `2.0.0`) |
| `docs:`, `test:`, `chore:`, `ci:`, `refactor:` | no release |

Each release carries `spacekid-<os>-<arch>` for linux and darwin on amd64 and
arm64, a `SHA256SUMS` file, and a build provenance attestation for each
binary. The release is created as a draft and published only after every
binary is attached, so `releases/latest` never points at a release without
binaries. Pull requests are tested on Linux (amd64, arm64) and macOS without
publishing anything. A failed release shows as a failed run of the `ci`
workflow, which GitHub notifies maintainers about; a release that failed in
`publish` stays a draft: fix the cause and re-run the failed job.

## One-time setup

- Protect `main` and require the `test` checks of the `ci` workflow
  (`test (ubuntu-latest)`, `test (ubuntu-24.04-arm)`, `test (macos-latest)`),
  replacing the checks of the retired `docker` workflow.
- No secrets are needed: the workflow's own token creates the release,
  uploads the binaries and signs the attestations.
- After the first native release, the Docker Hub repository and the
  `DOCKERHUB_USERNAME` / `DOCKERHUB_TOKEN` secrets are no longer used; mark the
  repository as deprecated (pointing to the GitHub releases) and revoke the
  token.

## Security

- The only code shipped is this repository and the Go standard library. A
  standard library fix reaches users only through a new release built with
  the fixed Go.
- `govulncheck` runs on every pull request, on every push, and weekly. When
  the weekly run fails, raise the `go` line in `go.mod` to the fixed Go
  version and merge it as a `fix:` commit, which publishes a patch release.
- Release binaries are static (`CGO_ENABLED=0`), built with `-trimpath`, and
  attested (`gh attestation verify <file> --repo victorradael/spacekid`).
- Actions are pinned by commit SHA; checkouts do not persist credentials;
  the workflow defaults to `contents: read`.

## Ponytail

`miniverse/ponytail.md` (template `templates/ponytail.md`) is an adapted copy
of [ponytail](https://github.com/DietrichGebert/ponytail) (MIT); its version
line says which release. Nothing is installed, and the upstream plugin must
not be installed on top (two copies drift).

Every task in this repository starts by checking upstream for a newer
release. The check is manual and only reads the remote:

```sh
git ls-remote --tags --refs https://github.com/DietrichGebert/ponytail
```

Compare the highest `vX.Y.Z` tag with the version in `ponytail.md`. If newer,
tell the user and refresh the copy as its own change (its own branch and PR),
never inside the task at hand: read upstream `AGENTS.md` and
`skills/ponytail*/SKILL.md` at the new tag, diff them against the recorded
tag, carry real rule changes into both copies keeping the miniverse
adaptations, and bump the version line. Existing miniverses keep their copy;
users refresh it by hand.

## OpenRig seats model

`templates/teams_agents.md` adapts the seats model of
[OpenRig](https://github.com/mvschwarz/openrig) (seat, pod, links,
continuity); its intro records the release followed. SpaceKid takes the data
model only, never the runtime. Check upstream when you touch the seats guide,
or on request. The check only reads the remote:

```sh
git ls-remote --tags --refs https://github.com/mvschwarz/openrig | sed 's#.*refs/tags/##' | sort -V | tail -1
```

`sort -V` matters: a plain sort puts `v0.7.9` after `v0.7.32`. Compare that tag with the version in the guide's intro. If
newer, tell the user and refresh as its own change (own branch and PR), never
inside another task: read upstream `README.md` ("Key Concepts") and
`docs/reference/rig-spec.md` at the new tag, diff the concepts against the
recorded tag (`CHANGELOG.md` lists changes), carry over only changes to the
data model (seat, pod, edge, continuity, culture), and bump the version in the
guide. Also update the `openrig-seats` context if the miniverse has it.
Existing miniverses keep their copy until `spacekid init` replaces the guide.

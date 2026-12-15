# 0006. The binary updates and uninstalls itself

Status: Accepted
Date: 2026-12-15

## Context

Updating or removing SpaceKid meant finding and running `install.sh`, and
nothing told users a newer release was out. The owner asked (FAB-47) for
update and uninstall commands in SpaceKid's interface, and for the interface
to suggest updating when a newer release exists.

## Decision

- `spacekid update` replaces the running binary with the latest release,
  done in Go: the tag comes from the `releases/latest` redirect, the download
  is used only if it matches the release's `SHA256SUMS`, and the swap is one
  rename in the binary's own folder.
- `spacekid uninstall` removes the running binary after a yes on the
  terminal or `--yes`; no terminal means no.
- Both are menu entries. Opening the menu checks the latest release with a
  2-second limit and prints a one-line suggestion when it is newer; a failed
  check is silent. Development builds (`dev`) never check or self-update.
- `install.sh` stays for first installs, specific versions and removing the
  old container shortcut.

## Alternatives

- Download and run `install.sh` from the binary: rejected, it runs a fetched
  script, installs only to `~/.local/bin` wherever the binary actually is,
  and would need the network to uninstall.
- Cache the check result: rejected, SpaceKid writes nothing outside the
  folder it works on.

## Consequences

- `spacekid update` updates SpaceKid, not a miniverse; `init` still does
  that (see `adrs/0005-init-replaces-the-scripts-and-guides-it-owns.md`), and
  `update` says so when it finishes.
- Opening the menu makes one HTTPS request to GitHub and can wait up to 2
  seconds when the network is slow. There is no way to turn it off.
- A binary in a folder the user cannot write (installed by root or a package
  manager) cannot update itself; `update` fails and changes nothing.

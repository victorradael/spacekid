# 0004. Keep scripts in a `scripts/` folder

Status: Accepted
Date: 2026-12-14

## Context

`scan.sh` and `sync.sh` sat at the miniverse root, next to its guides and
folders. The owner asked (FAB-45) for scripts to live in a `scripts` folder.

## Decision

The miniverse scripts live in `miniverse/scripts/`. They resolve the
miniverse as the parent of their own folder and are still run from the
miniverse folder (`./scripts/scan.sh`). `spacekid scan` and `spacekid sync`
run `scripts/scan.sh` and `scripts/sync.sh`.

## Consequences

- The miniverse root only holds guides, the catalog and folders.
- A miniverse created before this change has no `scripts/`: `spacekid scan`
  and `sync` tell the user to run `spacekid init`, which adds the scripts
  without touching the old root copies; those can be deleted by hand.
- The same rule holds for this repository: the installer lives in
  `scripts/install.sh`. Its public URL is unchanged, since the release
  publishes it as the `install.sh` asset.

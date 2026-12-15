---
name: gridlab
description: Use when a task needs the gridlab lab VM - a backend for a smoke check, a stack reset, a world or an override - or when the lab fails (a reset not ready, a FAIL check, a service panic).
---

# gridlab

`gridlab` runs the core TGX compose stack (`ghcr.io/template-systems/*-main:latest`) in the incus VM `gridlab`.
There is one lab, and every session shares it: leave it as you found it.

- Source: the worktree `/home/nono/ts/gridlab`, branch `feat/gridlab` of tgx-deploy-dc (pushed, not merged).
  `~/ts/tgx-deploy-dc` is on another branch and has no `gridlab/` folder.
- Manual: `/home/nono/ts/gridlab/gridlab/README.md`. Read its "Commands", "Reaching the UI from the host" and
  "What reset does" sections once per session.
- Binary: `~/.local/bin/gridlab`. It embeds the lab files (`lab/`), so rebuild it after each commit on the
  branch: `cd /home/nono/ts/gridlab/gridlab && go build -o /home/nono/.local/bin/gridlab .`

## Rules

- Ask the operator before `gridlab stack reset`, `vm destroy`, `vm create` or `vm provision`: a reset wipes the
  data of whoever uses the lab.
- `stack reset` keeps the current override (`docker-compose.gridlab.yml`) unless you pass `--override`. When you
  install one (a branch image for a smoke check), reset with `--override none` when you are done.
- Use `main:latest` images that match each other. When a pull fails, fix the pull; a stale local image crashes
  the services that talk to it.

## Use it as a backend

1. `gridlab stack status`: four `ok` lines. Any `FAIL`: go to [`lab-health.md`](lab-health.md).
2. Check what runs: `incus exec gridlab -T -- docker ps --format '{{.Names}} {{.Image}}'`. An image
   `gridlab/<service>-main:<tag>` is an override: yours, or a leftover to reset away (ask first).
3. Reach it through `https://gridlab/` from the host (README, "Reaching the UI from the host": hosts line and CA).
   The default world is `WorkBox BER2 (imported)` with ten simulated robots.

## When it fails

Follow [`lab-health.md`](lab-health.md): it checks each known cause in order. The faults hide each other, so
read the panic line first and do not stop at the first fix.

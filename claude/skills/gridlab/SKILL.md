---
name: gridlab
description: Use when a task needs the gridlab lab VM - a backend for a smoke check, a stack reset, a world or an override - or when the lab fails (a reset not ready, a FAIL check, a service panic).
---

# gridlab

`gridlab` runs the core TGX compose stack (`ghcr.io/template-systems/*-main:latest`) in the incus VM `gridlab`.
There is one lab, and every session shares it: leave it as you found it.

- Source: the worktree `/home/nono/ts/gridlab`, branch `feat/gridlab` of tgx-deploy-dc (pushed, not merged).
- Manual: `/home/nono/ts/gridlab/gridlab/README.md`. Read its "Commands", "Reaching the UI from the host" and
  "What reset does" sections once per session.
- Binary: `~/.local/bin/gridlab`. It embeds the lab files (`lab/`), so rebuild it after each commit on the
  branch: `cd /home/nono/ts/gridlab/gridlab && go build -o /home/nono/.local/bin/gridlab .` `vm status` fails
  until you do.

## Rules

- Ask the operator before `gridlab stack reset`, `vm destroy`, `vm create` or `vm provision`: a reset wipes the
  data of whoever uses the lab.
- When you install an override (a branch image for a smoke check), run `stack reset` when you are done: it
  removes the override unless you pass `--override keep`.
- When a pull fails, fix the pull rather than reset with `--no-pull`: stale local images that do not match each
  other crash the services.

## Use it as a backend

1. `gridlab vm status`: every check `ok`. Any `FAIL`: go to [`lab-health.md`](lab-health.md).
2. A line `note: override active, not main` names branch images: yours, or a leftover to reset away (ask first).
   A line `note: host checkout now at …` means the stack runs older compose files than `~/ts/tgx-deploy-dc`: ask
   the operator before `gridlab stack sync`, then reset.
3. Reach it through `https://gridlab/` from the host (README, "Reaching the UI from the host": hosts line and CA).
   The default world is `WorkBox BER2 (imported)` with ten simulated robots.
4. The lab does not run cell-logbook, charger-monitor-service or move-analysis-api. For a change that needs one:
   `gridlab stack reset --with <service,...>` (ask first, as for any reset); a plain reset stops them again.
5. The services check tokens in shadow mode against the lab IdP `idp.gridlab.bm.tmplt.tf` (README, "Lab IdP").
   For a test that sends a token, such as the tgx-ui e2e helpers: `eval "$(gridlab idp env)"`. Keep its output out
   of the transcript: it holds a client secret.

## When it fails

Follow [`lab-health.md`](lab-health.md): it maps each message of the tool to its cause and fix. The faults hide
each other, so do not stop at the first fix.

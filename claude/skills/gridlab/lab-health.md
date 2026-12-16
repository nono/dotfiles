# Lab health

Read this when the gridlab lab fails: `gridlab stack reset` refuses or ends with `not ready`, `gridlab vm status`,
`gridlab stack status` or `gridlab run --dry-run` prints a `FAIL` line, or a run fails in its guest binary or reset
phase. The faults hide each other: check every cause, in this order.

Each fix that resets the stack needs the operator's word first (rule of the skill).

## 1. Read what the tool says

`gridlab vm status` checks the VM, ghcr, the stack and the binary, and notes an active override. A failed
`stack reset` prints the last `panic:` line of each service that did not start. For a service that fails later:

```sh
gridlab stack logs <service> 2>&1 | grep 'panic:' | tail -1
```

Read only the panic line: the full log is tens of KB.

## 2. Stale binary (`FAIL binary built from the source`)

`~/.local/bin/gridlab` embeds the lab files (`lab/world_registry.json`, `env.lab`, `settings_overlay.json`): a commit
changes nothing until a rebuild. The check prints the rebuild command. The source is `$GRIDLAB_SRC`, else
`~/ts/tgx-deploy-dc/gridlab`, else the one worktree of tgx-deploy-dc that holds `gridlab/go.mod`; two such worktrees
make it fail until `GRIDLAB_SRC` names one.

## 3. Drift from the checkout (`FAIL lab files match the checkout`, or `stack sync` refuses)

`~/ts/tgx-deploy-dc` added a compose variable, a compose service, or a `*_url` on a host other than
`tmplt-integration`. The detail names each one and the file to change. A new service gets a decision: run it
(`stack.Services`, and turn on its UI health check in `lab/settings_overlay.json`) or skip it
(`stack.SkippedServices`). Ask the operator when the choice is not clear. Commit, rebuild (item 2), `stack sync`.

`note: host checkout now at …` means the copy is older than the checkout: the stack does not run the current
compose files until `gridlab stack sync`.

## 3b. Lab IdP (`FAIL idp …`, `FAIL claims-target configured`)

- `idp certificate valid 14+ days`: run `gridlab idp cert`. It needs the 1Password app unlocked: ask the operator.
- `idp keys from the services' network`: Zitadel or Caddy is down, or Caddy lost its alias. Read
  `gridlab stack logs zitadel` and `caddy`, then run `gridlab idp setup`, which checks each step and keeps the data.
- `claims-target configured`: the bootstrap did not run or did not converge. Run `gridlab idp setup`.

## 4. Override (`note: override active, not main`)

A `gridlab run` leaves its after-side images, or a session left a branch image. A plain `stack reset` removes the
override; `--override keep` keeps it. When you install an override yourself (a smoke check with a branch image),
run `stack reset` when you are done.

## 5. Refused registry (`refuses N world(s) of the registry; the stack is unchanged`)

The lab runs `main:latest`, and main changes the world schema (sc-5566 refused `grid.gaps`; a restock module that
reuses a pick module ID is refused). The reset lists each bad world and stops before it touches the stack.
`gridlab world check [--world FILE]` runs the same check alone.

To unblock now, without a commit: `jq` the bad worlds out of the registry into a file and run
`gridlab stack reset --world <file> --world-id "WorkBox BER2 (imported)"`. The lasting fix is a commit to
`lab/world_registry.json` in the source, then a rebuild (item 2). Ask the operator before you drop or change a world.

## 6. Failed pull (`pull the main images (the stack is unchanged)`)

A timeout is item 7. Do not reset with `--no-pull` to get around it: mismatched `main:latest` images crash
services.

## 7. No egress from the VM (`FAIL ghcr reachable`)

The check names the host fix. Docker on the host sets `FORWARD DROP` for IPv4 and drops the traffic of `incusbr0`
(seen after a host reboot). The fix needs sudo: tell the operator.

## Done when

`gridlab vm status` prints `ok` on every check, no `host checkout now at` note, and no override note, or the override
you installed on purpose.

# Lab health

Read this when the gridlab lab fails: `gridlab stack reset` ends with `not ready after 1m0s`, `gridlab vm status`,
`gridlab stack status` or `gridlab run --dry-run` prints a `FAIL` line, or a run fails in its guest binary or reset
phase. The faults hide each other: check every cause, in this order, and fix the first one you find.

Each fix that resets the stack needs the operator's word first (rule of the skill).

## 1. Read the cause

```sh
gridlab stack logs world-state 2>&1 | grep -m1 'panic:'
```

Do the same for the service that `stack status` names. Read only the panic line: the full log is tens of KB.

## 2. Stale binary

`~/.local/bin/gridlab` embeds the lab files (`lab/world_registry.json`, `env.lab`, `settings.json`). A commit on
`feat/gridlab` changes nothing until a rebuild.

```sh
go version -m /home/nono/.local/bin/gridlab | grep vcs.revision
git -C /home/nono/ts/gridlab rev-parse HEAD
```

They differ: `cd /home/nono/ts/gridlab/gridlab && go build -o /home/nono/.local/bin/gridlab .`

The source is the worktree `/home/nono/ts/gridlab` (branch `feat/gridlab`). `~/ts/tgx-deploy-dc` is on another
branch and has no `gridlab/` folder. `gridlab run` and `vm provision` build the guest binary from
`<ts-dir>/tgx-deploy-dc/gridlab`, so they fail at `== guest binary` until that path is fixed.

## 3. Leftover override

`stack reset` keeps the `docker-compose.gridlab.yml` that a previous session installed, and says nothing. Its
branch images then run in the next session.

```sh
incus exec gridlab -T -- docker ps --format '{{.Names}} {{.Image}}'
```

An image `gridlab/<service>-main:<tag>` outside a run of yours is a leftover: reset with `--override none`.
When you install an override yourself outside `gridlab run` (a smoke check with a branch image), reset with
`--override none` when you are done.

## 4. Stale images

`stack reset` does not pull. Compare the `CreatedAt` of the `main:latest` images with the date of main:

```sh
incus exec gridlab -T -- docker images --format '{{.Repository}}:{{.Tag}} {{.CreatedAt}}' | grep main:latest
incus exec gridlab -T -- su - ubuntu -c 'cd /home/ubuntu/tgx-deploy-dc && docker compose -f docker-compose.yml pull'
```

A pull that times out is item 6.

## 5. Registry drift

The lab runs `main:latest`, and main changes the world schema (sc-5566 refused `grid.gaps`; a restock module that
reuses a pick module ID is refused). `world-state` stops at the first bad world, so test each world alone. The image
loads the registry before MQTT: a panic about `MQTT_BROKER_USERNAME` means the world loads.

```sh
S=<scratch dir>; R=/home/nono/ts/gridlab/gridlab/lab/world_registry.json; n=$(jq length "$R")
for i in $(seq 0 $((n-1))); do mkdir -p "$S/worlds/$i"; jq "[.[$i]]" "$R" > "$S/worlds/$i/world_registry.json"; done
tar -C "$S" -cf - worlds | incus exec gridlab -T -- sh -c 'rm -rf /tmp/worlds && tar -C /tmp -xf - && chmod -R a+rwX /tmp/worlds'
for i in $(seq 0 $((n-1))); do
  echo "$(jq -r ".[$i].id" "$R") => $(incus exec gridlab -T -- timeout 10 docker run --rm -e TMPLT_WS_SAVE_FOLDER=./data/ \
    -v /tmp/worlds/$i:/data ghcr.io/template-systems/world-state-main:latest 2>&1 | grep -m1 -o 'panic: .*' | cut -c1-200)"
done
incus exec gridlab -T -- rm -rf /tmp/worlds
```

To unblock now, without a commit: `jq` the bad worlds out into a file and run
`gridlab stack reset --world <file> --world-id "WorkBox BER2 (imported)" --override none`. The lasting fix is a
commit to `lab/world_registry.json` on `feat/gridlab`, then a rebuild (item 2). Ask the operator before you drop
or change a world.

## 6. No egress from the VM

```sh
incus exec gridlab -T -- curl -s -o /dev/null -w '%{http_code}\n' --max-time 10 https://ghcr.io/v2/
curl -s -o /dev/null -w '%{http_code}\n' --max-time 10 https://ghcr.io/v2/
```

401 is reachable. Host 401 and VM timeout: Docker on the host sets `FORWARD DROP` for IPv4 and drops the traffic of
`incusbr0` (seen after a host reboot). Tell the operator the host fix, which needs sudo: `ip-forward-no-drop` in
`/etc/docker/daemon.json`, or `DOCKER-USER` accept rules for `incusbr0`, which a reboot loses. Do not fall back
to the local images: mismatched `main:latest` images crash services.

## Done when

`gridlab stack status` prints `ok` on its four checks, and
`incus exec gridlab -T -- docker ps --format '{{.Image}}'` shows only `main:latest` images, or the override you
installed on purpose.

# Rules for every reviewer

Several reviewers read the same change, each with its own job. Your dispatch names your
letter. Stay in your job; the others cover the rest:

| Reviewer | Job |
| --- | --- |
| A, B | defects with a failure chain |
| C | over-engineering, code out of step with the repository, and the smells of `baseline.md` |
| D | a Quint model of the state the change touches |
| E | the truth of comments, docstrings, messages and the PR body |
| F | defects with a failure chain, against the rules of `ocr` |

Your dispatch gives you the scope, the command that produces the diff, the merge base,
and the rest of what your job needs. Read the merge-base version of a file to see what
the change did, never the diff alone.

Tag every finding with one of:

- `introduced` — this change created the defect;
- `partly introduced` — the defect predates this change, which makes it reachable, or
  much easier to hit;
- `pre-existing` — the change only sits next to it.

Decide the tag from the merge-base code. Do not guess from the diff.

A spec, story or PR body that moves work to another story does not put a defect out of
scope: judge the merge of this change alone, since the other story may ship later or
never. When this change breaks a reader that the deferred work was to fix, report it,
with its failure chain at the deploy of this change, and quote the deferral.

Do not rank your findings and do not label them high, medium or low: another agent
grades every report on one scale.

## Experiments

The dispatch gives you your own worktree, at the head of the change (D gets none: see
`modeler.md`). Edit and run code only there. When a command can prove or kill a candidate, run it: apply the edit a test
should catch and run the suite; write the test that shows the race or the wrong output;
run a benchmark on both commits. Put the command, and the output lines that decide it,
in the finding. Put the tree back before the next experiment:
`git -C <worktree> checkout -- . && git -C <worktree> clean -fd -e node_modules`. Each
`node_modules` there is a link to the user's tree: write nothing in it.

Run each test, build and `quint` command (`go test`, `vitest`, `ng`, `npm test`) through
`reviewrun`, which adds `nice -n 19` and a memory cap, and logs what the command used.
A hook refuses these commands in your worktree without it. Give all spec paths to one
`vitest run`: each run costs about 2 GiB, whatever its file count:
`<skill dir>/bin/reviewrun -log <resource log> -label <your letter> -- go test ...`.
Without a resource log in the dispatch, leave out `-log`. Run the unit tests of named
packages, with `-run` when you can. Run an integration test only by name, never a whole
shard or package. When the repository has an integration target, run the test through
it, as its `AGENTS.md` says:
`<skill dir>/bin/reviewrun ... -- make integration-test SHARDS=<shard> RUN='^TestName$'`.
`scripts/integration-tests.sh --dry-run` shows the shard of each package. Follow the
repository's CLAUDE.md on what may not run at the same time.

Write each file with the Write tool, and commit with `git commit -F <file>`. A hook
refuses a heredoc that writes a file.

## Outside systems

For each setting, default or behaviour of a system outside this repository that the
change relies on — EMQX, paho, Postgres, Zitadel, Caddy, `net/http`, the Go runtime,
the Lifty firmware: an order, a resend, a retry, a default, a timeout — name the version
in use (the image tag, `go.mod`) and settle it from the source of that version
(`go env GOMODCACHE`) or its documentation, or run it in the container the tests start. For a broker, check token
expiry, reconnect, session takeover and the replay of stored messages. For Zitadel, a
read after a write can miss it: a read with no retry bounded by `zitadeltest.ListLag`
is a candidate (see "Zitadel shows a write late" in
`ops/idp/zitadel-bootstrap/README.md`). For a setting
that names the other end — a CA, an endpoint, a client ID, a credential — find what
serves that end in each deployment, in `~/ts/tgx-deploy-dc`. Put the version and the
source line in the finding.

## Code search

To find code by its shape, use `ast-grep run -l go -p 'PATTERN' .`, not grep. grep
misses a call split over two lines and matches the name in comments and strings.

| To find | Pattern |
| --- | --- |
| the calls of a method or function | `-p 'x := $X.Claim($$$)' --selector call_expression` |
| the declarations of a method | `-p 'func ($R $T) Claim($$$)'` |
| the writes of a field | `-p '$X.status = $V'` |
| the deletes from a map | `-p 'delete($M, $K)'` |
| the literals of a struct | `-p 'models.PickEntry{$$$}'` |

The pattern `$X.Claim($$$)` alone parses as a type and matches nothing: give the
context and the selector, as above. Use grep for plain text: a string, a log message,
a config key. Call the tool `ast-grep`, never `sg`.

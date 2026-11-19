# E on a large diff

E's misses grow with the size of the diff. When the diff adds more than 1,000 lines
(the first column of `git diff --numstat <base> <head>`, summed), dispatch two E agents,
E1 and E2, in the same message. Do not count a generated or copied file: a file under
`generated/` or `testdata/`, a lock file, a copy of a spec or a snapshot.

E's work is the prose, so split by prose. For each file, count its added lines of prose:
every added line of a Markdown file, and the added comment and docstring lines of a code
file. E1 gets the PR body, so count its lines in E1's part. Split the file list in two
parts with about the same prose, and keep each directory, with its tests, in one part.

E1 gets the first part and the PR body, and the worktree `review-e`. E2 gets the second
part, no PR body, and its own worktree `review-e2`. Add to each dispatch:

> Your files, audit the claims in these only: <the part of the file list>

In the pool, the tags and the ledger, both are E. The ledger entry of E gets
`"runs": 2`, and its `findings` is the sum.

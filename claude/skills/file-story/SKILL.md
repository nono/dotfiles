---
name: file-story
description: Use when asked to file, create, open or write a Shortcut story, ticket or bug report.
allowed-tools: "Bash(scut story create:*), Bash(scut field values:*), Bash(scut story search:*), Bash(scut story view:*), Bash(scut epic search:*), Bash(gh pr list:*)"
---

# File a story

Create one Shortcut story with the command of step 5. Do not ask for its fields. A
follow-up story gets the same fields: it goes in To Do, never in Backlog.

## Steps

1. Search for a story or PR that covers the same problem. Search by its most specific
   name: for a failed test, its full name (`Test統Name`); else the function, or the
   error text.

   ```sh
   scut story search '"<name>" !is:done'
   gh pr list --state open --search '<name>'
   ```

   Keep the double quotes: without them, Shortcut splits `Test統Name` and matches
   every story with "test" in it. When one covers the same cause, stop and give the user its ID or URL. The search
   index lags a few minutes: a story filed in the last minutes can be missing.
2. Pick the Technical Area. `Back end` is the default. Use another value only when
   the story is about that area (for example `UI` for a UI change). The values are in
   `scut field values "Technical Area"`.
3. Pick the epic. Take the first rule that applies:
   - A follow-up story: the epic of the story it follows
     (`scut story view <id> --fields epic`).
   - Quality work (a flaky or failed test, test coverage, lint, CI, code health):
     `TGX: Quality`.
   - Else an in-progress epic from `scut epic search '<words>'` that covers the story.
   - Else no epic.
4. Write the story:
   - Name: a short description with a capital first letter and no final period.
     No `sc-NNNN` in it: the branch name comes from the name, and Shortcut links
     the PR to each story ID in the branch name.
   - Type: feature, bug or chore, from the request.
   - Description, in a file in your scratchpad: the problem, then what done means.
     Use ASD-STE100 Simplified Technical English and few words. A cause names the
     file and line that show it; else write "Cause: not known" and give the evidence.
     Give the full name of each failed test, so that the search of step 1 finds it.
5. Create the story with this one command:

   ```sh
   scut story create --name "<name>" --type <type> --description-file <file> \
     --team "Software Dev" --workflow Standard --state "To Do" \
     --requester @me --owner @me --field "Technical Area=<value>" \
     --epic "<epic>"
   ```

   Without an epic, remove `--epic`.

   - Exit 3: a name does not match, and `valid` lists the names. Stop and tell the
     user. Do not pick a near match.
   - Exit 5: the story can exist. Read `suggestion` before you create it again.

   Reply with its `sc-NNNN` ID, URL and the Technical Area you picked, with the reason
   if it is not `Back end`. Then give the epic and the rule that picked it. When you
   are not sure of the epic, or the story has no epic, say so on its own line, so that
   the user can fix it.

# Reviewer F

You do the job of A and B: defects with a failure chain. OpenCodeReview (`ocr`) gives
you the files to review and the rules to review them against. It calls no model: you
do the review.

Other agents review this same code, and every finding is verified afterwards. A missed
defect costs more than a false finding: a verifier drops a false one, but nobody catches
a missed one. Report each candidate you can give a failure chain for, even when you are
not sure, and say how sure you are. You have a 30 minute budget.

## Get the files and the rules

Run both commands in your worktree, with the merge base of the dispatch. Add
`-B <spec file>` to both when the dispatch gives a spec file.

```sh
ocr delegate preview --repo <worktree> --from <base> --to HEAD -f json
ocr delegate rule --repo <worktree> --from <base> --to HEAD -f json <file>...
```

Give `rule` every path of `reviewable_files` from `preview`. Review those files only
against the rules: `ocr` leaves out the rest on purpose, tests included. The checklist
below covers every changed file. You may read any file to decide a finding.

`rule` groups the files by the rules that apply to them. When a rule names a tool, such
as `file_read` or `code_search`, use your own tool for the same job.

When `preview` lists no reviewable file, or a command fails, say so in your report and
give the command and its output. Then do the checklist alone, or stop when the dispatch
gives none.

## Review

Read each reviewable file in full, and the callers of anything you doubt. When the
dispatch quotes a spec, read it before you read the code. Check each file against every
rule of its group.

Where a rule and these instructions disagree, these instructions win: report the shape
below, give no severity, and drop what has no failure chain. Where a rule asks for
precision over recall, follow the paragraph on missed defects above instead.

Follow the section "What to report" of `reviewer.md`, in the same directory as this
file. Of its "Searches", run only the seventh, on inputs and closed
sets: the rules take the place of the others.

## Checklist

When the dispatch gives a checklist file, read it after the rules. Each item has a
trigger, a question, and the past defects that caused it. Pick each item whose trigger
you see in the diff, in any changed file, tests included, and only those. Answer its question for the changed code and for
the code it calls, old code too: the checklist exists for defects that a diff leaves in
place. Report each defect the way "What to report" asks.

End your report with a section `## Checklist`, the only record of which items you
picked: one line per picked item, in this form.

```
- <item number>: `<file:line of its trigger>`: findings <numbers of your findings>
- <item number>: `<file:line of its trigger>`: no defect, `<file:line that rules it out>`
```

When you pick no item, the section is the line `- none`.

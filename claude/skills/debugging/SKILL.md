---
name: debugging
description: Use when asked to debug or diagnose, and before proposing a fix for anything broken - a bug report, a failing or flaky test, a crash, a red build, a performance regression.
---

# Debugging

Find the **root cause**, prove it, then fix it there. Until it is proven, every edit to
the code is a **probe**: it answers a question, then you take it out.

Commands, logs and captures you show may hold credentials: write `<REDACTED>` in their
place.

## 1. Go red

Read the whole error first: every line of the trace, and the warnings above it. Then
build a **loop**: one command that goes red on this bug.

Take the first that reaches the bug:

1. a test, at the seam where the user met it
2. a request to a running server, or a CLI call on a fixture
3. a headless browser script that asserts on the DOM, the console or the network
4. a captured payload, trace or event log, replayed through the code
5. a throwaway harness around the one service or function
6. the same input through two versions or two configurations, with a diff of the outputs
7. a script that prompts the user through the manual steps and records what they see

Then make it **tight**: a few seconds, the same verdict each time, and an assertion on
the reported symptom rather than on "no error".

Done when you have run the command and read, in its output, the symptom the user
reported. A different failure nearby is a different bug: tell the user, and keep going.

When no loop reaches the bug, stop. List what you tried, and ask for what is missing:
access to the environment that shows it, a capture (log, HAR, core dump), or leave to add
instrumentation there.

## 2. Narrow

Shrink the distance between the last place that is right and the first that is wrong.
Use the cuts that fit:

- **Input**: remove data, configuration and steps one at a time, and run the loop after
  each. Keep only what turns it green when removed.
- **History**: it worked before. Read the recent changes, dependencies and configuration
  included, or run `git bisect run` with the loop, in a throwaway worktree.
- **Layers**: the path crosses components. Record what enters and leaves each boundary,
  in one run, to see which one breaks it.
- **Call chain**: a bad value surfaces deep. Trace it back, caller by caller, to the
  place that made it.
- **Working twin**: similar code works. List every difference between the two, the ones
  that "cannot matter" too.

Done when you can name the last right place and the first wrong one, both observed.

## 3. Prove the cause

Write three to five ranked hypotheses, each with a prediction that can fail: "if X is the
cause, then changing Y turns the loop green". One hypothesis alone anchors you on it.
Show the list to the user, who may rule some out at a glance, and continue without
waiting.

Test them in order, one variable at a time. Prefer a debugger or a REPL to logs. Start
each log line you add with one unique tag, such as `[DEBUG-a4f2]`, so that one `grep`
finds them all. Take a probe out before the next one goes in.

When a prediction fails, drop the hypothesis and write down what the result rules out.
When the list is empty, go back to step 2 with those facts.

Done when both hold:

- You can tell the story from trigger to symptom, and you observed each link. "Probably"
  marks a link to go and observe.
- You can switch the bug: the loop goes green with the cause removed, and red with the
  cause back.

When the user asked only for a diagnosis, clean up as in step 5 and report here.

## 4. Fix

Fix where the bad state is made, not where it shows. When other callers
reach the same cause, one fix there covers them all. Look for the same mistake repeated
in sibling code, and report it to the user rather than fix it.

The minimised loop becomes the regression test: use the `tdd` skill, and see it red
before the fix goes in. When no seam can reproduce the real pattern of the bug, tell the
user so: a shallower test would pass with the bug still there.

When the fix does not turn the loop green, take it out: the cause was not proven. Go back
to step 3. After three failed fixes, stop and put the design itself to the user: what
each attempt showed, and what they have in common.

Done when the regression test and the original loop, before you minimised it, are both
green.

## 5. Finish

Remove every probe, log and throwaway file: `grep` for the tag, and read the diff.

Report the root cause, the evidence that proves it, the fix, and the test that guards it.
Put the root cause in the commit message too.

## Other shapes

- **Flaky**: the loop is a rate, not a verdict. Run the trigger many times, and raise the
  rate with parallel runs, load, or a sleep in the suspect window, until red is frequent
  enough to tell a change from luck. Record the rate before and after the fix, over
  enough runs that luck does not explain the difference. A retry or a longer timeout
  hides the race; wait on the condition itself.
- **Fails only with other tests**: a neighbour leaves state behind. Bisect the tests that
  run before it until one pair goes red.
- **Slow**: the loop is a measurement. Take a baseline, then profile or read the query
  plan, and narrow on the figures.
- **Fails only elsewhere** (CI, production, another machine): list what differs, such as
  versions, environment, data, timing and resources, and bring the differences here one
  at a time until the loop goes red.
- **The cause is outside the code** (a vendor, the network, hardware): prove it like any
  other cause. Then handle the failure where it enters, and log what the next
  investigation will need.

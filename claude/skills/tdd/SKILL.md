---
name: tdd
description: Use when asked for TDD, test-first or red-green, and before writing the code of a feature, a bugfix or any other change of behaviour that a test can check.
---

# TDD

Work in **red → green** cycles. A test you saw go red for the right reason is a proof;
a test that was only ever green is a claim.

Prose, configuration, generated code and throwaway prototypes need no cycle.

## 1. Pick the seams

A **seam** is a public boundary where a caller observes the behaviour: an exported
function, an HTTP endpoint, a rendered component, a command's output and exit code.

List the behaviours to prove, each with its seam, starting with the one that teaches
you the most. Include the edges: empty, zero, malformed, unauthorized, failing
dependency, concurrent call, whichever the code can meet. Prefer a seam the repo already
tests, with its helpers and its style. An approved plan that names the tests is this list.

Show the list, then continue. Stop and ask only when no seam reaches a behaviour without
a change to a public interface.

Done when every behaviour the task asks for is on the list.

## 2. Cycle

Take one behaviour at a time, as a **tracer bullet**: one test, then its code. What a
cycle teaches you may change the rest of the list.

**Red.** Before you write the test, name the bug that would make it fail. Write it, run
it alone, and read the failure. The right red is the assertion on the missing behaviour.

- A compile error, a missing import or a broken fixture is not red yet: add the empty
  stub or repair the setup, and run again.
- Green at once: the behaviour already exists, or the test cannot see it. Break the code
  to find out which. Keep the test only if it goes red and covers something new.

**Green.** Write the least code that solves the general case, not just the test's
inputs. Run the test and its package or file. When a test fails, fix the code; change a
test only when its expectation is wrong, and say so.

**Clean up** on green, only in the code this change wrote: names, duplication, a shape
the new test made awkward. Run the same tests again if you changed anything.

Done when every behaviour on the list has a test you saw go red, then green.

## Other starting points

- **Bug**: the first red reproduces the report, at the seam where the user met it. If it
  will not go red, you have not found the bug yet: keep investigating before you fix.
- **Refactoring**: the tests are green before and after, unedited. Where none covers the
  code, first write one that pins what it does today, and break the code to see it red.
- **The code came first**: get the red now. Run the new test with the change taken out,
  in a way that cannot lose it (`go test -overlay`, or a throwaway worktree at the
  base commit), and read the failure.

## What a good test is

- **It reads as a specification.** The name states one behaviour in the words of the
  domain: "rejects a tote that is already stored".
- **It survives a refactor.** It acts and observes through the seam. To check a write,
  read it back through the interface, not with a query to the database.
- **Its expected value is independent.** A literal, a worked example, the spec or a
  recorded response. A value computed with the code's own logic or helpers is a
  **tautology**: it agrees with the code whatever the code does.
- **It can fail through a bug.** A test that only a deliberate decision can break (the
  value of a constant, the wording of a message) is a change detector. Test what depends
  on the decision: the sixth attempt never happens, not `maxRetries == 5`.
- **It is deterministic.** Control the clock and the randomness, and wait on a condition
  rather than a sleep.

## Doubles

Use the real code for everything the repo owns. Put a double only at a **system
boundary**: a third-party API, the clock, randomness, hardware, a slow or remote service.
Use the test database when the repo has one.

- A double answers as the real thing does: the full shape, and its real errors, taken
  from a recorded response, its types or its documentation.
- Assert on what your code did with the answer. Assert on the call itself only when the
  call is the behaviour, such as the payload sent to a third party.
- Code that only tests call lives in the test helpers.

A setup longer than the test itself, or a double for your own code, says that the design
is too coupled. Simplify the interface, or move the test to a wider seam.

## 3. Finish

Go through the diff: for each branch, argument and error path you added, name the test
that goes red if it is wrong. Where you cannot name one, run a cycle, or tell the user
why it stays untested.

Then run the repo's checks once. Report the tests added, how each went red, and every
failure of that run, including those you did not cause.

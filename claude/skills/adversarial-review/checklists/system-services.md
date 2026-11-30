# Review checklist

Read the diff. Pick only the items whose trigger you see in the diff. Answer the question of each picked item, for
the code of the diff and the code it calls. Each item comes from at least two past defects with the same cause.

| # | Trigger in the diff | Question | Sources |
|---|---|---|---|
| 1 | An MQTT OnConnect handler, or a subscribe that runs at connect or reconnect | If the subscribe fails or times out during a reconnect, does the service stay up and subscribe again, or does it panic, exit or stay unsubscribed? | sc-5881, sc-5882; #1011, #1063 |
| 2 | A new `return ..., err` (or a call that can return an error) on a metascheduler scheduling path or an AC plan path | Is this the fault of one order, tote, request, directive or Lifty? A returned error fails the run and stops the whole system: should it skip, release or wait instead? | sc-4070, sc-6176, sc-5121, sc-5221 |
| 3 | A publish, notify, decode or send whose failure is only logged (`log.Warnf`, `_ =`, ignored error) | Which component waits for this message? Without a retry or a stop, does it wait forever or keep a wrong state? | sc-5051, sc-5652, sc-5847; #685, #1021 |
| 4 | A function that copies, snapshots, clones, rebuilds or replaces a struct or a world, or a new field in a struct that such a function handles | Does it carry each field of the old value, also a field added later? | sc-5032, sc-5053, sc-4931; #878, #1030 |
| 5 | A wait on an async result: an ack, a command result, a channel read, a goroutine started for a result | What if the result arrives before the wait starts, after a timeout, after a cancel, or twice? Who waits for the goroutine, and can two paths both fail or finish the same plan? | sc-4954, sc-5198, sc-5203 |
| 6 | Work that starts now and acts later: a sleep before a plan, a queued send, a callback, a goroutine, near a system stop or an enable | Can work decided before a stop or an enable act after it? Is the stop checked at each later step, not only once or inside a time window? | sc-5194, sc-5189, sc-5208 |
| 7 | A retry, a replay or an idempotent early return ("already applied") | If the first attempt did part of the work (set state, committed, failed to publish), does the retry keep that state and finish the rest? | sc-5142, sc-5802; #571, #1009 |
| 8 | A new MQTT handler, or a producer that uses `PublishWithRetry` or QoS 1/2 or retained messages | What happens if the message arrives twice (redelivery, retained replay, retry after a token timeout)? | sc-4751, sc-5159; #635, #946 |
| 9 | A `token.Wait()` with no deadline on a paho publish, subscribe or connect | If the broker never acks, what does this goroutine block, and for how long? | sc-4333; #941, #908, #1063 |
| 10 | A publish, a network call or a wait while a mutex is held | Can this call stall (paho write timeout 30 s) while other paths, or go-deadlock (30 s, then exit), wait for the lock? | #688, #974, #821, #813 |
| 11 | A test that replaces a global or a singleton, or that runs code which starts goroutines | Does the cleanup wait for each goroutine before it restores the global or before the next test starts? | sc-5365, sc-6180, sc-6194, sc-5817 |
| 12 | A new or changed key in an MQTT payload, a persisted document or an API body | Does an old producer, an old document or a strict consumer (tgx-ui, Lifty firmware, `DecodePayloadStrict`) still work? | AGENTS.md wire-key rule; #850, #851, #710, #995 |

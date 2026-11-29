# Senior Go Engineering — Interview Preparation and Revision

An evolving, **company-neutral**, senior-level Go learning and interview-revision library. The goal is to revise concepts confidently before future interviews, rather than restarting preparation each time.

The first seven modules are adapted from the supplied long-form interview-preparation transcript; Module 8 adds a standalone foundational guide for structs and object construction. The order is **topic order (1–N)**, not a daily schedule. Add future topics as `9-<topic>`, `10-<topic>`, and so on; keep existing paths stable so bookmarks continue to work.

## How to revise effectively

1. **Start with recall.** Try answering the module's [revision checkpoint](#module-contents-and-topic-links) questions aloud, before reading.
2. **Read only the gaps.** Follow the index below to the concept, example, Q&A, or practical exercise you missed.
3. **Prove it.** Run/modify examples, use `go test -race`, benchmarks or profiles where appropriate, and distinguish observed results from assumptions.
4. **Track uncertainty.** Record what you cannot explain in that module's `NOTES.md`, and capture your confidence and next review date in [REVISION-LOG.md](REVISION-LOG.md).
5. **Prepare for a new interview.** Prioritize low-confidence concepts and recent mistakes; reuse completed explanations instead of learning from scratch.

**Confidence scale:** `1` = unfamiliar · `2` = recognize but cannot explain · `3` = explain with notes · `4` = explain without notes and solve examples · `5` = defend design trade-offs and diagnose failures.

## Module dashboard

| # | Module | Coverage | Confidence (1–5) | Last revision | Next review | Personal clarity notes |
|---|---|---|---|---|---|---|
| 1 | [Goroutines and the Go Scheduler](1-goroutines-and-go-scheduler/README.md) | GMP, scheduling, netpoller, preemption, work stealing, goroutine lifecycle, leak diagnosis | — | — | — | [Notes](1-goroutines-and-go-scheduler/NOTES.md) |
| 2 | [Channels, Select, and Backpressure](2-channels-select-and-backpressure/README.md) | Buffer semantics, closure, nil channels, select, nonblocking delivery, capacity and loss policies | — | — | — | [Notes](2-channels-select-and-backpressure/NOTES.md) |
| 3 | [Synchronization and Race Conditions](3-synchronization-and-race-conditions/README.md) | Memory ordering, lock choice, atomics, data races, safe maps, contention, counters | — | — | — | [Notes](3-synchronization-and-race-conditions/NOTES.md) |
| 4 | [Context, Cancellation, and Graceful Shutdown](4-context-cancellation-and-shutdown/README.md) | Context propagation, cancellation, worker shutdown and accepted-event draining | — | — | — | [Notes](4-context-cancellation-and-shutdown/NOTES.md) |
| 5 | [Memory Management, Escape Analysis, and GC](5-memory-escape-analysis-and-gc/README.md) | Escape analysis, memory retention, allocation hotspots, concurrent GC and tuning | — | — | — | [Notes](5-memory-escape-analysis-and-gc/NOTES.md) |
| 6 | [Benchmarking, Profiling, and Production Debugging](6-benchmarking-profiling-and-debugging/README.md) | Microbenchmarks, race detector, profiling, traces, production-debugging workflow | — | — | — | [Notes](6-benchmarking-profiling-and-debugging/NOTES.md) |
| 7 | [Bounded Concurrent Telemetry Publisher](7-bounded-concurrent-telemetry-publisher/README.md) | End-to-end practice: bounded publisher, tests, race detection, benchmarks and design defense | — | — | — | [Notes](7-bounded-concurrent-telemetry-publisher/NOTES.md) |
| 8 | [Structs, Constructors, and Persistent State](8-structs-constructors-and-state/README.md) | Counter from scratch; instance state, constructors, map zero values, receivers, copies, method sets, concurrency and tests | — | — | — | [Notes](8-structs-constructors-and-state/NOTES.md) |

> **Status:** The guide contains source material, not evidence of mastered skills. Leave confidence and dates blank until a genuine review. Record detailed revision history in the log instead of overwriting past attempts.

## Concurrency interview and implementation track

The [concurrency track](concurrency/README.md) adds 12 topic guides, 60 representative senior interview questions and 14 unsolved implementation tasks, extending the existing modules with Kafka producer/consumer semantics, offset tracking, rebalances and idempotent effects.

- [Topic-by-topic guide index](concurrency/topics/README.md)
- [Implementation tasks and local workflow](concurrency/tasks/README.md)
- [Senior assessment and design-review prompts](concurrency/ASSESSMENT.md)
- [Recall notes and evidence template](concurrency/NOTES.md)

## Error-handling learning-by-solving track

The [error-handling progression](error-handling/README.md) adds 60 numbered exercises from starter to senior, each with a question-first README, standalone Go solution, failure-case tests and worked explanation. It includes six capstone project specifications, [scenario/anti-pattern drills](error-handling/PITFALLS-AND-SCENARIOS.md) and a [revision plan](error-handling/STUDY-PLAN.md).

- [Q1–Q60 question and solution index](error-handling/README.md)
- [Six projects](error-handling/projects/README.md)
- [Learning and validation commands](error-handling/STUDY-PLAN.md)
- [Senior error-design assessment](error-handling/ASSESSMENT.md)

## Dynamic programming learning-by-solving track

The [dynamic programming track](dynamic-programming/README.md) adds 56 unique numbered exercises across eight phases, from recursion and 1D DP through grids, knapsack, sequences, strings, stock states and interval DP. Each question-first page has diagnostic cases, recall prompts, an acceptance checklist and expandable hints, followed by a separate worked solution with runnable Go variants, tests, dry runs and complexity analysis.

- [Starter core set, full roadmap and problem index](dynamic-programming/README.md)
- [All 56 worked solutions, Go code and tests](dynamic-programming/SOLUTIONS.md)
- [Eight pattern guides](dynamic-programming/topics/README.md)
- [Practice method and local Go workflow](dynamic-programming/PRACTICE-GUIDE.md)
- [Go-specific DP tips](dynamic-programming/GO-DP-TIPS.md)
- [Four-week study plan](dynamic-programming/STUDY-PLAN.md)
- [Assessment and mock interviews](dynamic-programming/ASSESSMENT.md)
- [Progress tracker and recall notes](dynamic-programming/NOTES.md)

## Doubts and focused clarifications

The [doubts study plan and detailed index](doubts/README.md) answers seven foundational questions individually, with runnable examples and interview checkpoints. This supplements the numbered modules without renumbering them.

- [1. Variable declarations, initialization, assignment, and memory](doubts/01-declarations-assignment-and-memory.md)
- [2. Zero values, nil, make, and new](doubts/02-zero-values-make-and-new.md)
- [3. Bytes, runes, UTF-8, and visible characters](doubts/03-bytes-runes-and-utf8.md)
- [4. Increment statements and for-loop traps](doubts/04-increments-and-for-loops.md)
- [5. Bounded buffers, blocking, and producer-consumer policy](doubts/05-buffers-blocking-and-backpressure.md)
- [6. Goroutine blocking on network I/O versus blocking system calls](doubts/06-network-io-and-blocking-syscalls.md)

- [7. Slice length, capacity, growth, and explicit limits](doubts/07-slice-length-capacity-growth-and-limits.md)

## Fast interview refresh plan

- **Quick refresh (30–45 min):** skim the dashboard, answer each module's 3–5 hardest questions, and log misses.
- **Half-day refresh:** read low-confidence sections, perform one race/cancellation exercise, and review the publisher design.
- **Deep review:** repeat the hands-on examples, explain the memory model, benchmark and profile before defending production trade-offs.

## Module contents and topic links

The links below cover main topics and meaningful subtopics (including interview Q&A, pitfalls, design patterns, and exercises). All paths are relative, so GitHub renders them without external dependencies.

### 1. [Goroutines and the Go Scheduler](1-goroutines-and-go-scheduler/README.md)

- [1.1 What a goroutine really is](1-goroutines-and-go-scheduler/README.md#11-what-a-goroutine-really-is)
- [1.2 GMP: the core scheduling model](1-goroutines-and-go-scheduler/README.md#12-gmp-the-core-scheduling-model)
  - [G — Goroutine](1-goroutines-and-go-scheduler/README.md#g-goroutine)
  - [M — Machine](1-goroutines-and-go-scheduler/README.md#m-machine)
  - [P — Processor](1-goroutines-and-go-scheduler/README.md#p-processor)
- [1.3 How scheduling works conceptually](1-goroutines-and-go-scheduler/README.md#13-how-scheduling-works-conceptually)
- [1.4 Goroutine states](1-goroutines-and-go-scheduler/README.md#14-goroutine-states)
  - [1. Runnable](1-goroutines-and-go-scheduler/README.md#1-runnable)
  - [2. Running](1-goroutines-and-go-scheduler/README.md#2-running)
  - [3. Waiting](1-goroutines-and-go-scheduler/README.md#3-waiting)
  - [4. Syscall](1-goroutines-and-go-scheduler/README.md#4-syscall)
- [1.5 What happens when a goroutine blocks on network I/O?](1-goroutines-and-go-scheduler/README.md#15-what-happens-when-a-goroutine-blocks-on-network-io)
- [1.6 What happens during a blocking system call?](1-goroutines-and-go-scheduler/README.md#16-what-happens-during-a-blocking-system-call)
- [1.7 Preemption](1-goroutines-and-go-scheduler/README.md#17-preemption)
  - [Important nuance](1-goroutines-and-go-scheduler/README.md#important-nuance)
- [1.8 Work stealing](1-goroutines-and-go-scheduler/README.md#18-work-stealing)
- [1.9 Goroutine stacks](1-goroutines-and-go-scheduler/README.md#19-goroutine-stacks)
- [1.10 Goroutine leaks](1-goroutines-and-go-scheduler/README.md#110-goroutine-leaks)
  - [1. Sending to a channel with no receiver](1-goroutines-and-go-scheduler/README.md#1-sending-to-a-channel-with-no-receiver)
  - [2. Receiving from a channel that never gets a send](1-goroutines-and-go-scheduler/README.md#2-receiving-from-a-channel-that-never-gets-a-send)
  - [3. Forgetting to cancel a context](1-goroutines-and-go-scheduler/README.md#3-forgetting-to-cancel-a-context)
  - [4. HTTP calls without timeouts](1-goroutines-and-go-scheduler/README.md#4-http-calls-without-timeouts)
  - [5. Deadlocked select or nil channel receive](1-goroutines-and-go-scheduler/README.md#5-deadlocked-select-or-nil-channel-receive)
  - [How to detect leaks in production](1-goroutines-and-go-scheduler/README.md#how-to-detect-leaks-in-production)
- [Interview questions and senior-level answers](1-goroutines-and-go-scheduler/README.md#interview-questions-and-senior-level-answers)
- [Question 1: Are goroutines lightweight threads? How do they differ?](1-goroutines-and-go-scheduler/README.md#question-1-are-goroutines-lightweight-threads-how-do-they-differ)
- [Question 2: If you create 100,000 goroutines, do you create 100,000 OS threads?](1-goroutines-and-go-scheduler/README.md#question-2-if-you-create-100000-goroutines-do-you-create-100000-os-threads)
- [Question 3: How does `GOMAXPROCS=4` affect CPU-bound and I/O-bound workloads?](1-goroutines-and-go-scheduler/README.md#question-3-how-does-gomaxprocs4-affect-cpu-bound-and-io-bound-workloads)
- [Question 4: What happens when a goroutine makes a blocking system call?](1-goroutines-and-go-scheduler/README.md#question-4-what-happens-when-a-goroutine-makes-a-blocking-system-call)
- [Question 5: Can a goroutine be starved? Is execution order guaranteed?](1-goroutines-and-go-scheduler/README.md#question-5-can-a-goroutine-be-starved-is-execution-order-guaranteed)
- [Question 6: How would you identify whether your Go service has a goroutine leak?](1-goroutines-and-go-scheduler/README.md#question-6-how-would-you-identify-whether-your-go-service-has-a-goroutine-leak)
- [Production connection](1-goroutines-and-go-scheduler/README.md#production-connection)

**Practice and tracking:** [Revision checkpoint](1-goroutines-and-go-scheduler/README.md#revision-checkpoint) · [Personal clarity notes](1-goroutines-and-go-scheduler/NOTES.md)

### 2. [Channels, Select, and Backpressure](2-channels-select-and-backpressure/README.md)

- [2.1 Channels are not just queues](2-channels-select-and-backpressure/README.md#21-channels-are-not-just-queues)
- [2.2 Unbuffered vs buffered channels](2-channels-select-and-backpressure/README.md#22-unbuffered-vs-buffered-channels)
  - [Unbuffered channel](2-channels-select-and-backpressure/README.md#unbuffered-channel)
  - [Buffered channel](2-channels-select-and-backpressure/README.md#buffered-channel)
- [2.3 Channel direction](2-channels-select-and-backpressure/README.md#23-channel-direction)
  - [Send-only](2-channels-select-and-backpressure/README.md#send-only)
  - [Receive-only](2-channels-select-and-backpressure/README.md#receive-only)
- [2.4 Closing channels](2-channels-select-and-backpressure/README.md#24-closing-channels)
  - [Reading from a closed channel](2-channels-select-and-backpressure/README.md#reading-from-a-closed-channel)
  - [Sending to a closed channel](2-channels-select-and-backpressure/README.md#sending-to-a-closed-channel)
  - [Closing a nil channel](2-channels-select-and-backpressure/README.md#closing-a-nil-channel)
  - [Reading from a nil channel](2-channels-select-and-backpressure/README.md#reading-from-a-nil-channel)
  - [Sending to a nil channel](2-channels-select-and-backpressure/README.md#sending-to-a-nil-channel)
- [2.5 Channel ownership and safe closing](2-channels-select-and-backpressure/README.md#25-channel-ownership-and-safe-closing)
  - [Safe pattern 1: single producer closes the channel](2-channels-select-and-backpressure/README.md#safe-pattern-1-single-producer-closes-the-channel)
  - [Dangerous pattern: multiple producers close independently](2-channels-select-and-backpressure/README.md#dangerous-pattern-multiple-producers-close-independently)
  - [Safer multi-producer pattern](2-channels-select-and-backpressure/README.md#safer-multi-producer-pattern)
- [2.6 `select`](2-channels-select-and-backpressure/README.md#26-select)
- [2.7 Fairness in `select`](2-channels-select-and-backpressure/README.md#27-fairness-in-select)
  - [Question: Does `select` guarantee fairness?](2-channels-select-and-backpressure/README.md#question-does-select-guarantee-fairness)
- [2.8 Nonblocking operations](2-channels-select-and-backpressure/README.md#28-nonblocking-operations)
- [2.9 Backpressure](2-channels-select-and-backpressure/README.md#29-backpressure)
  - [Option 1: Block the producer](2-channels-select-and-backpressure/README.md#option-1-block-the-producer)
  - [Option 2: Drop the event](2-channels-select-and-backpressure/README.md#option-2-drop-the-event)
  - [Option 3: Buffer durably](2-channels-select-and-backpressure/README.md#option-3-buffer-durably)
- [2.10 Bounded queues](2-channels-select-and-backpressure/README.md#210-bounded-queues)
- [Interview questions and senior-level answers](2-channels-select-and-backpressure/README.md#interview-questions-and-senior-level-answers)
- [Question 1: What happens when you write to a full buffered channel?](2-channels-select-and-backpressure/README.md#question-1-what-happens-when-you-write-to-a-full-buffered-channel)
- [Question 2: What happens when you read from a closed channel?](2-channels-select-and-backpressure/README.md#question-2-what-happens-when-you-read-from-a-closed-channel)
- [Question 3: What happens when you send to a closed or nil channel?](2-channels-select-and-backpressure/README.md#question-3-what-happens-when-you-send-to-a-closed-or-nil-channel)
  - [Send to closed channel](2-channels-select-and-backpressure/README.md#send-to-closed-channel)
  - [Send to nil channel](2-channels-select-and-backpressure/README.md#send-to-nil-channel)
  - [Extra: close(nil)](2-channels-select-and-backpressure/README.md#extra-closenil)
- [Question 4: Does `select` guarantee fairness when multiple cases are ready?](2-channels-select-and-backpressure/README.md#question-4-does-select-guarantee-fairness-when-multiple-cases-are-ready)
- [Question 5: How would you implement a nonblocking queue with a drop counter?](2-channels-select-and-backpressure/README.md#question-5-how-would-you-implement-a-nonblocking-queue-with-a-drop-counter)
- [Question 6: How would you prevent a slow Kafka producer from blocking an API?](2-channels-select-and-backpressure/README.md#question-6-how-would-you-prevent-a-slow-kafka-producer-from-blocking-an-api)
- [Question 7: When should the system block producers, drop messages, or buffer them durably?](2-channels-select-and-backpressure/README.md#question-7-when-should-the-system-block-producers-drop-messages-or-buffer-them-durably)
  - [Block producers when:](2-channels-select-and-backpressure/README.md#block-producers-when)
  - [Drop messages when:](2-channels-select-and-backpressure/README.md#drop-messages-when)
  - [Buffer durably when:](2-channels-select-and-backpressure/README.md#buffer-durably-when)
- [Mini coding question](2-channels-select-and-backpressure/README.md#mini-coding-question)
- [Output](2-channels-select-and-backpressure/README.md#output)
- [Why?](2-channels-select-and-backpressure/README.md#why)
- [How behavior changes if we remove the buffer](2-channels-select-and-backpressure/README.md#how-behavior-changes-if-we-remove-the-buffer)
- [How behavior changes if we remove the `default` case](2-channels-select-and-backpressure/README.md#how-behavior-changes-if-we-remove-the-default-case)
- [How behavior changes if we remove `close(ch)`](2-channels-select-and-backpressure/README.md#how-behavior-changes-if-we-remove-closech)
- [A useful senior pattern: context-aware blocking publish](2-channels-select-and-backpressure/README.md#a-useful-senior-pattern-context-aware-blocking-publish)
- [A useful senior pattern: worker pool with bounded input](2-channels-select-and-backpressure/README.md#a-useful-senior-pattern-worker-pool-with-bounded-input)
- [Senior-level takeaways from Module 2](2-channels-select-and-backpressure/README.md#senior-level-takeaways-from-module-2)

**Practice and tracking:** [Revision checkpoint](2-channels-select-and-backpressure/README.md#revision-checkpoint) · [Personal clarity notes](2-channels-select-and-backpressure/NOTES.md)

### 3. [Synchronization and Race Conditions](3-synchronization-and-race-conditions/README.md)

- [3.1 What a data race actually is](3-synchronization-and-race-conditions/README.md#31-what-a-data-race-actually-is)
  - [The canonical broken counter](3-synchronization-and-race-conditions/README.md#the-canonical-broken-counter)
  - [The critical caveat — say this in the interview](3-synchronization-and-race-conditions/README.md#the-critical-caveat-say-this-in-the-interview)
- [3.2 `sync.Mutex`](3-synchronization-and-race-conditions/README.md#32-syncmutex)
  - [The traps, in the order they actually bite you in production](3-synchronization-and-race-conditions/README.md#the-traps-in-the-order-they-actually-bite-you-in-production)
  - [On `defer` for unlock](3-synchronization-and-race-conditions/README.md#on-defer-for-unlock)
- [3.3 `sync.RWMutex` — and why it's usually the wrong default](3-synchronization-and-race-conditions/README.md#33-syncrwmutex-and-why-its-usually-the-wrong-default)
  - [The three things people don't know](3-synchronization-and-race-conditions/README.md#the-three-things-people-dont-know)
- [3.4 `sync.WaitGroup`](3-synchronization-and-race-conditions/README.md#34-syncwaitgroup)
  - [Failure modes worth naming out loud](3-synchronization-and-race-conditions/README.md#failure-modes-worth-naming-out-loud)
- [3.5 `sync/atomic`](3-synchronization-and-race-conditions/README.md#35-syncatomic)
  - [What atomics give you](3-synchronization-and-race-conditions/README.md#what-atomics-give-you)
  - [What atomics do **not** give you](3-synchronization-and-race-conditions/README.md#what-atomics-do-not-give-you)
  - [The pattern I actually reach for on read-mostly state](3-synchronization-and-race-conditions/README.md#the-pattern-i-actually-reach-for-on-read-mostly-state)
- [3.6 `sync.Once`](3-synchronization-and-race-conditions/README.md#36-synconce)
  - [The traps](3-synchronization-and-race-conditions/README.md#the-traps)
- [3.7 `sync.Pool` — and what it is *not*](3-synchronization-and-race-conditions/README.md#37-syncpool-and-what-it-is-not)
  - [Why it scales](3-synchronization-and-race-conditions/README.md#why-it-scales)
  - [The traps](3-synchronization-and-race-conditions/README.md#the-traps-1)
- [3.8 Race condition vs data race vs deadlock — three different diseases](3-synchronization-and-race-conditions/README.md#38-race-condition-vs-data-race-vs-deadlock-three-different-diseases)
- [3.9 Happens-before and memory visibility](3-synchronization-and-race-conditions/README.md#39-happens-before-and-memory-visibility)
  - [The flag bug](3-synchronization-and-race-conditions/README.md#the-flag-bug)
  - [The edges you should be able to recite](3-synchronization-and-race-conditions/README.md#the-edges-you-should-be-able-to-recite)
  - [The corollary people get wrong](3-synchronization-and-race-conditions/README.md#the-corollary-people-get-wrong)
- [3.10 Channels vs mutexes — the defensible answer](3-synchronization-and-race-conditions/README.md#310-channels-vs-mutexes-the-defensible-answer)
- [3.11 Measuring and fixing lock contention](3-synchronization-and-race-conditions/README.md#311-measuring-and-fixing-lock-contention)
- [3.12 Safe maps](3-synchronization-and-race-conditions/README.md#312-safe-maps)
- [Interview questions and answers](3-synchronization-and-race-conditions/README.md#interview-questions-and-answers)
- [Q1: Mutex vs RWMutex — is RWMutex always faster for many readers?](3-synchronization-and-race-conditions/README.md#q1-mutex-vs-rwmutex-is-rwmutex-always-faster-for-many-readers)
- [Q2: Can two goroutines safely increment the same integer without synchronization?](3-synchronization-and-race-conditions/README.md#q2-can-two-goroutines-safely-increment-the-same-integer-without-synchronization)
- [Q3: Difference between an atomic counter and a mutex-protected counter?](3-synchronization-and-race-conditions/README.md#q3-difference-between-an-atomic-counter-and-a-mutex-protected-counter)
- [Q4: What happens if you call `WaitGroup.Add` too late?](3-synchronization-and-race-conditions/README.md#q4-what-happens-if-you-call-waitgroupadd-too-late)
- [Q5: Can a program be free of data races but still contain concurrency bugs?](3-synchronization-and-race-conditions/README.md#q5-can-a-program-be-free-of-data-races-but-still-contain-concurrency-bugs)
- [Q6: How would you implement a thread-safe cache?](3-synchronization-and-race-conditions/README.md#q6-how-would-you-implement-a-thread-safe-cache)
- [Coding challenge: three counters, 1,000 goroutines](3-synchronization-and-race-conditions/README.md#coding-challenge-three-counters-1000-goroutines)
- [The correctness test first](3-synchronization-and-race-conditions/README.md#the-correctness-test-first)
- [The three implementations](3-synchronization-and-race-conditions/README.md#the-three-implementations)
- [The benchmark](3-synchronization-and-race-conditions/README.md#the-benchmark)
- [Expected shape of results](3-synchronization-and-race-conditions/README.md#expected-shape-of-results)
  - [Why they differ — the actual explanation](3-synchronization-and-race-conditions/README.md#why-they-differ-the-actual-explanation)
  - [The observation that makes this a senior answer](3-synchronization-and-race-conditions/README.md#the-observation-that-makes-this-a-senior-answer)

**Practice and tracking:** [Revision checkpoint](3-synchronization-and-race-conditions/README.md#revision-checkpoint) · [Personal clarity notes](3-synchronization-and-race-conditions/NOTES.md)

### 4. [Context, Cancellation, and Graceful Shutdown](4-context-cancellation-and-shutdown/README.md)

- [4.1 Context is a cancellation *tree*, not a bag of values](4-context-cancellation-and-shutdown/README.md#41-context-is-a-cancellation-tree-not-a-bag-of-values)
  - [The leak people actually cause](4-context-cancellation-and-shutdown/README.md#the-leak-people-actually-cause)
- [4.2 Cancellation is cooperative](4-context-cancellation-and-shutdown/README.md#42-cancellation-is-cooperative)
  - [The `for range` trap](4-context-cancellation-and-shutdown/README.md#the-for-range-trap)
- [4.3 Don't put a context in a struct](4-context-cancellation-and-shutdown/README.md#43-dont-put-a-context-in-a-struct)
- [4.4 `context.WithoutCancel` — the detail that signals currency](4-context-cancellation-and-shutdown/README.md#44-contextwithoutcancel-the-detail-that-signals-currency)
- [4.5 The graceful shutdown ladder](4-context-cancellation-and-shutdown/README.md#45-the-graceful-shutdown-ladder)
  - [Why each step is where it is](4-context-cancellation-and-shutdown/README.md#why-each-step-is-where-it-is)
  - [The two-signal pattern](4-context-cancellation-and-shutdown/README.md#the-two-signal-pattern)
  - [HTTP alongside it](4-context-cancellation-and-shutdown/README.md#http-alongside-it)
- [Interview questions and answers](4-context-cancellation-and-shutdown/README.md#interview-questions-and-answers)
- [Q1: What happens when a parent context is cancelled?](4-context-cancellation-and-shutdown/README.md#q1-what-happens-when-a-parent-context-is-cancelled)
- [Q2: Does cancelling a context automatically stop a goroutine?](4-context-cancellation-and-shutdown/README.md#q2-does-cancelling-a-context-automatically-stop-a-goroutine)
- [Q3: How do you stop a worker blocked on a channel receive?](4-context-cancellation-and-shutdown/README.md#q3-how-do-you-stop-a-worker-blocked-on-a-channel-receive)
- [Q4: How do you ensure no goroutine is left running after shutdown?](4-context-cancellation-and-shutdown/README.md#q4-how-do-you-ensure-no-goroutine-is-left-running-after-shutdown)
- [Q5: How would you shut down a Kafka publishing service without unnecessarily losing accepted messages?](4-context-cancellation-and-shutdown/README.md#q5-how-would-you-shut-down-a-kafka-publishing-service-without-unnecessarily-losing-accepted-messages)

**Practice and tracking:** [Revision checkpoint](4-context-cancellation-and-shutdown/README.md#revision-checkpoint) · [Personal clarity notes](4-context-cancellation-and-shutdown/NOTES.md)

### 5. [Memory Management, Escape Analysis, and GC](5-memory-escape-analysis-and-gc/README.md)

- [5.1 The mental model: stack vs heap](5-memory-escape-analysis-and-gc/README.md#51-the-mental-model-stack-vs-heap)
- [5.2 What escape analysis decides](5-memory-escape-analysis-and-gc/README.md#52-what-escape-analysis-decides)
- [5.3 Simple examples](5-memory-escape-analysis-and-gc/README.md#53-simple-examples)
  - [Example 1: stack allocation](5-memory-escape-analysis-and-gc/README.md#example-1-stack-allocation)
  - [Example 2: heap allocation via returned pointer](5-memory-escape-analysis-and-gc/README.md#example-2-heap-allocation-via-returned-pointer)
  - [Example 3: closure capture](5-memory-escape-analysis-and-gc/README.md#example-3-closure-capture)
  - [Example 4: interface boxing](5-memory-escape-analysis-and-gc/README.md#example-4-interface-boxing)
- [5.4 Does returning a pointer always force heap allocation?](5-memory-escape-analysis-and-gc/README.md#54-does-returning-a-pointer-always-force-heap-allocation)
  - [Interview question](5-memory-escape-analysis-and-gc/README.md#interview-question)
  - [Senior answer](5-memory-escape-analysis-and-gc/README.md#senior-answer)
- [5.5 Common allocation hotspots in telemetry systems](5-memory-escape-analysis-and-gc/README.md#55-common-allocation-hotspots-in-telemetry-systems)
  - [1. JSON encoding per event](5-memory-escape-analysis-and-gc/README.md#1-json-encoding-per-event)
  - [2. String formatting in hot paths](5-memory-escape-analysis-and-gc/README.md#2-string-formatting-in-hot-paths)
  - [3. Converting between `[]byte` and `string`](5-memory-escape-analysis-and-gc/README.md#3-converting-between-byte-and-string)
  - [4. Appending without preallocation](5-memory-escape-analysis-and-gc/README.md#4-appending-without-preallocation)
  - [5. Per-request maps](5-memory-escape-analysis-and-gc/README.md#5-per-request-maps)
- [5.6 Slice backing arrays and memory retention](5-memory-escape-analysis-and-gc/README.md#56-slice-backing-arrays-and-memory-retention)
  - [Fix: copy the small part](5-memory-escape-analysis-and-gc/README.md#fix-copy-the-small-part)
- [5.7 How Go’s garbage collector works at a high level](5-memory-escape-analysis-and-gc/README.md#57-how-gos-garbage-collector-works-at-a-high-level)
  - [Key properties](5-memory-escape-analysis-and-gc/README.md#key-properties)
- [5.8 GC pauses, mark assist, and p99 latency](5-memory-escape-analysis-and-gc/README.md#58-gc-pauses-mark-assist-and-p99-latency)
- [5.9 `GOGC`](5-memory-escape-analysis-and-gc/README.md#59-gogc)
  - [Simplified example](5-memory-escape-analysis-and-gc/README.md#simplified-example)
  - [Senior interpretation](5-memory-escape-analysis-and-gc/README.md#senior-interpretation)
- [5.10 `GOMEMLIMIT`](5-memory-escape-analysis-and-gc/README.md#510-gomemlimit)
  - [Practical production pattern](5-memory-escape-analysis-and-gc/README.md#practical-production-pattern)
- [5.11 GC tuning vs reducing allocations](5-memory-escape-analysis-and-gc/README.md#511-gc-tuning-vs-reducing-allocations)
  - [Reducing allocations](5-memory-escape-analysis-and-gc/README.md#reducing-allocations)
  - [Changing GC settings](5-memory-escape-analysis-and-gc/README.md#changing-gc-settings)
  - [Order of operations](5-memory-escape-analysis-and-gc/README.md#order-of-operations)
- [5.12 How to inspect GC behavior](5-memory-escape-analysis-and-gc/README.md#512-how-to-inspect-gc-behavior)
  - [GC trace](5-memory-escape-analysis-and-gc/README.md#gc-trace)
- [5.13 Runtime metrics worth knowing](5-memory-escape-analysis-and-gc/README.md#513-runtime-metrics-worth-knowing)
- [Interview questions and answers](5-memory-escape-analysis-and-gc/README.md#interview-questions-and-answers)
- [Question 1: How does Go decide whether a variable lives on the stack or heap?](5-memory-escape-analysis-and-gc/README.md#question-1-how-does-go-decide-whether-a-variable-lives-on-the-stack-or-heap)
- [Question 2: Does returning a pointer always force heap allocation?](5-memory-escape-analysis-and-gc/README.md#question-2-does-returning-a-pointer-always-force-heap-allocation)
- [Question 3: How do you identify excessive allocations?](5-memory-escape-analysis-and-gc/README.md#question-3-how-do-you-identify-excessive-allocations)
- [Question 4: Why might retaining a tiny subslice keep a large backing array alive?](5-memory-escape-analysis-and-gc/README.md#question-4-why-might-retaining-a-tiny-subslice-keep-a-large-backing-array-alive)
- [Question 5: How does Go’s concurrent garbage collector affect latency?](5-memory-escape-analysis-and-gc/README.md#question-5-how-does-gos-concurrent-garbage-collector-affect-latency)
- [Question 6: Why might reducing allocation rate improve throughput more than changing GC settings?](5-memory-escape-analysis-and-gc/README.md#question-6-why-might-reducing-allocation-rate-improve-throughput-more-than-changing-gc-settings)

**Practice and tracking:** [Revision checkpoint](5-memory-escape-analysis-and-gc/README.md#revision-checkpoint) · [Personal clarity notes](5-memory-escape-analysis-and-gc/NOTES.md)

### 6. [Benchmarking, Profiling, and Production Debugging](6-benchmarking-profiling-and-debugging/README.md)

- [6.1 Benchmarking fundamentals](6-benchmarking-profiling-and-debugging/README.md#61-benchmarking-fundamentals)
- [6.2 Benchmark traps](6-benchmarking-profiling-and-debugging/README.md#62-benchmark-traps)
  - [Trap 1: Compiler optimizing away the work](6-benchmarking-profiling-and-debugging/README.md#trap-1-compiler-optimizing-away-the-work)
  - [Trap 2: Measuring setup instead of the hot path](6-benchmarking-profiling-and-debugging/README.md#trap-2-measuring-setup-instead-of-the-hot-path)
  - [Trap 3: Benchmarks that do not resemble production](6-benchmarking-profiling-and-debugging/README.md#trap-3-benchmarks-that-do-not-resemble-production)
  - [Trap 4: Comparing unstable results](6-benchmarking-profiling-and-debugging/README.md#trap-4-comparing-unstable-results)
- [6.3 Race detector](6-benchmarking-profiling-and-debugging/README.md#63-race-detector)
  - [Important limitations](6-benchmarking-profiling-and-debugging/README.md#important-limitations)
- [6.4 CPU profiling](6-benchmarking-profiling-and-debugging/README.md#64-cpu-profiling)
  - [Enable pprof in a service](6-benchmarking-profiling-and-debugging/README.md#enable-pprof-in-a-service)
  - [Capture CPU profile](6-benchmarking-profiling-and-debugging/README.md#capture-cpu-profile)
  - [What CPU profile tells you](6-benchmarking-profiling-and-debugging/README.md#what-cpu-profile-tells-you)
- [6.5 Heap and allocation profiling](6-benchmarking-profiling-and-debugging/README.md#65-heap-and-allocation-profiling)
  - [Currently retained memory](6-benchmarking-profiling-and-debugging/README.md#currently-retained-memory)
  - [Total allocations over time](6-benchmarking-profiling-and-debugging/README.md#total-allocations-over-time)
  - [Important distinction](6-benchmarking-profiling-and-debugging/README.md#important-distinction)
- [6.6 Goroutine dumps](6-benchmarking-profiling-and-debugging/README.md#66-goroutine-dumps)
  - [Text dump](6-benchmarking-profiling-and-debugging/README.md#text-dump)
  - [Interactive profile](6-benchmarking-profiling-and-debugging/README.md#interactive-profile)
  - [What to look for](6-benchmarking-profiling-and-debugging/README.md#what-to-look-for)
- [6.7 Mutex and block profiling](6-benchmarking-profiling-and-debugging/README.md#67-mutex-and-block-profiling)
  - [Enable mutex profiling](6-benchmarking-profiling-and-debugging/README.md#enable-mutex-profiling)
  - [Enable block profiling](6-benchmarking-profiling-and-debugging/README.md#enable-block-profiling)
  - [Capture profiles](6-benchmarking-profiling-and-debugging/README.md#capture-profiles)
  - [What they tell you](6-benchmarking-profiling-and-debugging/README.md#what-they-tell-you)
- [6.8 Execution tracer](6-benchmarking-profiling-and-debugging/README.md#68-execution-tracer)
- [6.9 Using evidence to distinguish failure modes](6-benchmarking-profiling-and-debugging/README.md#69-using-evidence-to-distinguish-failure-modes)
  - [Case 1: CPU saturation](6-benchmarking-profiling-and-debugging/README.md#case-1-cpu-saturation)
  - [Case 2: Blocking / contention](6-benchmarking-profiling-and-debugging/README.md#case-2-blocking-contention)
  - [Case 3: Allocation/GC overhead](6-benchmarking-profiling-and-debugging/README.md#case-3-allocationgc-overhead)
- [Interview questions and answers](6-benchmarking-profiling-and-debugging/README.md#interview-questions-and-answers)
- [Question 1: An API’s p99 latency suddenly doubles. How would you investigate?](6-benchmarking-profiling-and-debugging/README.md#question-1-an-apis-p99-latency-suddenly-doubles-how-would-you-investigate)
- [Question 2: A pod uses 90% CPU while request throughput remains flat. What do you inspect?](6-benchmarking-profiling-and-debugging/README.md#question-2-a-pod-uses-90-cpu-while-request-throughput-remains-flat-what-do-you-inspect)
- [Question 3: What can a heap profile tell you that a CPU profile cannot?](6-benchmarking-profiling-and-debugging/README.md#question-3-what-can-a-heap-profile-tell-you-that-a-cpu-profile-cannot)
- [Question 4: How do you identify lock contention?](6-benchmarking-profiling-and-debugging/README.md#question-4-how-do-you-identify-lock-contention)
- [Question 5: A Go service’s memory usage grows continuously. How do you distinguish a genuine memory leak from expected heap growth?](6-benchmarking-profiling-and-debugging/README.md#question-5-a-go-services-memory-usage-grows-continuously-how-do-you-distinguish-a-genuine-memory-leak-from-expected-heap-growth)
  - [Practical method](6-benchmarking-profiling-and-debugging/README.md#practical-method)
- [Practical production debugging workflow](6-benchmarking-profiling-and-debugging/README.md#practical-production-debugging-workflow)
- [Step 1: Establish baseline](6-benchmarking-profiling-and-debugging/README.md#step-1-establish-baseline)
- [Step 2: Reproduce under load](6-benchmarking-profiling-and-debugging/README.md#step-2-reproduce-under-load)
- [Step 3: Profile](6-benchmarking-profiling-and-debugging/README.md#step-3-profile)
- [Step 4: Form a hypothesis](6-benchmarking-profiling-and-debugging/README.md#step-4-form-a-hypothesis)
- [Step 5: Fix and verify](6-benchmarking-profiling-and-debugging/README.md#step-5-fix-and-verify)
- [Step 6: Guard in CI](6-benchmarking-profiling-and-debugging/README.md#step-6-guard-in-ci)
- [Commands you should know cold](6-benchmarking-profiling-and-debugging/README.md#commands-you-should-know-cold)
- [Senior-level production mindset](6-benchmarking-profiling-and-debugging/README.md#senior-level-production-mindset)

**Practice and tracking:** [Revision checkpoint](6-benchmarking-profiling-and-debugging/README.md#revision-checkpoint) · [Personal clarity notes](6-benchmarking-profiling-and-debugging/NOTES.md)

### 7. [Bounded Concurrent Telemetry Publisher](7-bounded-concurrent-telemetry-publisher/README.md)

- [Capstone: design and defend the publisher](7-bounded-concurrent-telemetry-publisher/README.md#capstone-design-and-defend-the-publisher)
- [7.1 Problem restatement](7-bounded-concurrent-telemetry-publisher/README.md#71-problem-restatement)
- [7.2 High-level design](7-bounded-concurrent-telemetry-publisher/README.md#72-high-level-design)
- [7.3 Reference implementation](7-bounded-concurrent-telemetry-publisher/README.md#73-reference-implementation)
  - [7.3.1 Core types](7-bounded-concurrent-telemetry-publisher/README.md#731-core-types)
  - [Why `Sink` matters](7-bounded-concurrent-telemetry-publisher/README.md#why-sink-matters)
  - [7.3.2 Counters](7-bounded-concurrent-telemetry-publisher/README.md#732-counters)
  - [Why include `AbandonedShutdown`?](7-bounded-concurrent-telemetry-publisher/README.md#why-include-abandonedshutdown)
  - [7.3.3 Publisher struct](7-bounded-concurrent-telemetry-publisher/README.md#733-publisher-struct)
  - [Notes](7-bounded-concurrent-telemetry-publisher/README.md#notes)
  - [7.3.4 Nonblocking publish](7-bounded-concurrent-telemetry-publisher/README.md#734-nonblocking-publish)
  - [Behavior](7-bounded-concurrent-telemetry-publisher/README.md#behavior)
  - [7.3.5 Context-aware blocking publish](7-bounded-concurrent-telemetry-publisher/README.md#735-context-aware-blocking-publish)
  - [Behavior](7-bounded-concurrent-telemetry-publisher/README.md#behavior-1)
  - [7.3.6 Worker loop](7-bounded-concurrent-telemetry-publisher/README.md#736-worker-loop)
  - [Important property](7-bounded-concurrent-telemetry-publisher/README.md#important-property)
  - [7.3.7 Graceful shutdown](7-bounded-concurrent-telemetry-publisher/README.md#737-graceful-shutdown)
  - [Why this shutdown order matters](7-bounded-concurrent-telemetry-publisher/README.md#why-this-shutdown-order-matters)
  - [7.3.8 Observability helpers](7-bounded-concurrent-telemetry-publisher/README.md#738-observability-helpers)
- [7.4 Unit tests](7-bounded-concurrent-telemetry-publisher/README.md#74-unit-tests)
  - [7.4.1 Fake sink for tests](7-bounded-concurrent-telemetry-publisher/README.md#741-fake-sink-for-tests)
  - [7.4.2 Test: nonblocking publish drops when full](7-bounded-concurrent-telemetry-publisher/README.md#742-test-nonblocking-publish-drops-when-full)
  - [Why `Workers: 0` here?](7-bounded-concurrent-telemetry-publisher/README.md#why-workers-0-here)
  - [7.4.3 Test: blocking publish honors context timeout](7-bounded-concurrent-telemetry-publisher/README.md#743-test-blocking-publish-honors-context-timeout)
  - [7.4.4 Test: shutdown rejects new publishes](7-bounded-concurrent-telemetry-publisher/README.md#744-test-shutdown-rejects-new-publishes)
  - [7.4.5 Test: events are delivered through workers](7-bounded-concurrent-telemetry-publisher/README.md#745-test-events-are-delivered-through-workers)
  - [7.4.6 Test: shutdown deadline abandons stuck work](7-bounded-concurrent-telemetry-publisher/README.md#746-test-shutdown-deadline-abandons-stuck-work)
  - [Why this test matters](7-bounded-concurrent-telemetry-publisher/README.md#why-this-test-matters)
- [7.5 Running tests with the race detector](7-bounded-concurrent-telemetry-publisher/README.md#75-running-tests-with-the-race-detector)
- [7.6 Benchmarking throughput at concurrency 1, 4, 16, 64](7-bounded-concurrent-telemetry-publisher/README.md#76-benchmarking-throughput-at-concurrency-1-4-16-64)
- [7.7 What the benchmark is actually measuring](7-bounded-concurrent-telemetry-publisher/README.md#77-what-the-benchmark-is-actually-measuring)
- [7.8 Expected benchmark behavior](7-bounded-concurrent-telemetry-publisher/README.md#78-expected-benchmark-behavior)
- [7.9 Architectural challenge questions](7-bounded-concurrent-telemetry-publisher/README.md#79-architectural-challenge-questions)
- [Challenge 1: If Kafka itself is the bottleneck, will adding more goroutines really help?](7-bounded-concurrent-telemetry-publisher/README.md#challenge-1-if-kafka-itself-is-the-bottleneck-will-adding-more-goroutines-really-help)
  - [Senior answer](7-bounded-concurrent-telemetry-publisher/README.md#senior-answer)
- [Challenge 2: What guarantees can an in-memory queue provide if the pod crashes?](7-bounded-concurrent-telemetry-publisher/README.md#challenge-2-what-guarantees-can-an-in-memory-queue-provide-if-the-pod-crashes)
  - [Senior answer](7-bounded-concurrent-telemetry-publisher/README.md#senior-answer-1)
  - [If you acknowledge at enqueue time](7-bounded-concurrent-telemetry-publisher/README.md#if-you-acknowledge-at-enqueue-time)
  - [If you need stronger guarantees](7-bounded-concurrent-telemetry-publisher/README.md#if-you-need-stronger-guarantees)
- [Challenge 3: When is dropping 9% of observability data acceptable, and when is it a correctness violation?](7-bounded-concurrent-telemetry-publisher/README.md#challenge-3-when-is-dropping-9-of-observability-data-acceptable-and-when-is-it-a-correctness-violation)
  - [Acceptable when](7-bounded-concurrent-telemetry-publisher/README.md#acceptable-when)
  - [Not acceptable when](7-bounded-concurrent-telemetry-publisher/README.md#not-acceptable-when)
  - [Senior framing](7-bounded-concurrent-telemetry-publisher/README.md#senior-framing)
- [Challenge 4: What changes if we need at-least-once delivery instead of best-effort delivery?](7-bounded-concurrent-telemetry-publisher/README.md#challenge-4-what-changes-if-we-need-at-least-once-delivery-instead-of-best-effort-delivery)
  - [Best-effort design](7-bounded-concurrent-telemetry-publisher/README.md#best-effort-design)
  - [At-least-once design](7-bounded-concurrent-telemetry-publisher/README.md#at-least-once-design)
  - [Important consequence](7-bounded-concurrent-telemetry-publisher/README.md#important-consequence)
- [Challenge 5: Which measurements would prove that the redesigned publisher is better?](7-bounded-concurrent-telemetry-publisher/README.md#challenge-5-which-measurements-would-prove-that-the-redesigned-publisher-is-better)
  - [1. Throughput](7-bounded-concurrent-telemetry-publisher/README.md#1-throughput)
  - [2. Loss behavior](7-bounded-concurrent-telemetry-publisher/README.md#2-loss-behavior)
  - [3. Latency](7-bounded-concurrent-telemetry-publisher/README.md#3-latency)
  - [4. Saturation](7-bounded-concurrent-telemetry-publisher/README.md#4-saturation)
  - [5. Stability under failure](7-bounded-concurrent-telemetry-publisher/README.md#5-stability-under-failure)
  - [6. Correctness](7-bounded-concurrent-telemetry-publisher/README.md#6-correctness)
  - [Strong interview answer](7-bounded-concurrent-telemetry-publisher/README.md#strong-interview-answer)
- [7.10 Possible extensions to discuss in an interview](7-bounded-concurrent-telemetry-publisher/README.md#710-possible-extensions-to-discuss-in-an-interview)
- [Extension 1: Batching](7-bounded-concurrent-telemetry-publisher/README.md#extension-1-batching)
- [Extension 2: Drop policy](7-bounded-concurrent-telemetry-publisher/README.md#extension-2-drop-policy)
- [Extension 3: Priority queues](7-bounded-concurrent-telemetry-publisher/README.md#extension-3-priority-queues)
- [Extension 4: Multi-tenant fairness](7-bounded-concurrent-telemetry-publisher/README.md#extension-4-multi-tenant-fairness)
- [Extension 5: Disk spillover](7-bounded-concurrent-telemetry-publisher/README.md#extension-5-disk-spillover)
- [7.11 How to defend this implementation in an interview](7-bounded-concurrent-telemetry-publisher/README.md#711-how-to-defend-this-implementation-in-an-interview)
- [1. Correctness](7-bounded-concurrent-telemetry-publisher/README.md#1-correctness)
- [2. Lifecycle](7-bounded-concurrent-telemetry-publisher/README.md#2-lifecycle)
- [3. Backpressure](7-bounded-concurrent-telemetry-publisher/README.md#3-backpressure)
- [4. Observability](7-bounded-concurrent-telemetry-publisher/README.md#4-observability)
- [5. Verification](7-bounded-concurrent-telemetry-publisher/README.md#5-verification)
- [7.12 Common weaknesses in candidate implementations](7-bounded-concurrent-telemetry-publisher/README.md#712-common-weaknesses-in-candidate-implementations)
- [Weakness 1: Closing the channel without coordinating producers](7-bounded-concurrent-telemetry-publisher/README.md#weakness-1-closing-the-channel-without-coordinating-producers)
- [Weakness 2: No shutdown deadline](7-bounded-concurrent-telemetry-publisher/README.md#weakness-2-no-shutdown-deadline)
- [Weakness 3: No distinction between dropped and failed events](7-bounded-concurrent-telemetry-publisher/README.md#weakness-3-no-distinction-between-dropped-and-failed-events)
- [Weakness 4: Assuming more workers always help](7-bounded-concurrent-telemetry-publisher/README.md#weakness-4-assuming-more-workers-always-help)
- [Weakness 5: Treating in-memory queue as durable](7-bounded-concurrent-telemetry-publisher/README.md#weakness-5-treating-in-memory-queue-as-durable)
- [7.13 What I would say if asked, “Is this production-ready?”](7-bounded-concurrent-telemetry-publisher/README.md#713-what-i-would-say-if-asked-is-this-production-ready)
- [7.14 Suggested commands for this module](7-bounded-concurrent-telemetry-publisher/README.md#714-suggested-commands-for-this-module)

**Practice and tracking:** [Revision checkpoint](7-bounded-concurrent-telemetry-publisher/README.md#revision-checkpoint) · [Personal clarity notes](7-bounded-concurrent-telemetry-publisher/NOTES.md)

### 8. [Structs, Constructors, and Persistent State](8-structs-constructors-and-state/README.md)

- [8.1 A complete Counter, from the first line](8-structs-constructors-and-state/README.md#81-a-complete-counter-from-the-first-line)
- [8.2 Lifetime and ownership: local variables vs struct fields](8-structs-constructors-and-state/README.md#82-lifetime-and-ownership-local-variables-vs-struct-fields)
- [8.3 Creation syntax and zero values](8-structs-constructors-and-state/README.md#83-creation-syntax-and-zero-values)
- [8.4 Struct declarations, literals, visibility, and embedding](8-structs-constructors-and-state/README.md#84-struct-declarations-literals-visibility-and-embedding)
- [8.5 Constructor functions: design, return types, and invariants](8-structs-constructors-and-state/README.md#85-constructor-functions-design-return-types-and-invariants)
- [8.6 Receiver methods, implicit address-taking, and interfaces](8-structs-constructors-and-state/README.md#86-receiver-methods-implicit-address-taking-and-interfaces)
- [8.7 Copying a struct is not cloning its state](8-structs-constructors-and-state/README.md#87-copying-a-struct-is-not-cloning-its-state)
- [8.8 Designing a usable zero value](8-structs-constructors-and-state/README.md#88-designing-a-usable-zero-value)
- [8.9 Concurrency: object construction does not imply thread safety](8-structs-constructors-and-state/README.md#89-concurrency-object-construction-does-not-imply-thread-safety)
- [8.10 The complete instance lifecycle](8-structs-constructors-and-state/README.md#810-the-complete-instance-lifecycle)
- [8.11 Common syntax mistakes and runtime traps](8-structs-constructors-and-state/README.md#811-common-syntax-mistakes-and-runtime-traps)
- [8.12 Interview questions (answer without opening code)](8-structs-constructors-and-state/README.md#812-interview-questions-answer-without-opening-code)
- [8.13 Hands-on exercises and recall checkpoints](8-structs-constructors-and-state/README.md#813-hands-on-exercises-and-recall-checkpoints)

**Practice and tracking:** [Runnable Counter and variants](8-structs-constructors-and-state/examples/) · [Personal clarity notes](8-structs-constructors-and-state/NOTES.md)

## Add a new topic (module 9 onward)

1. Create `9-short-topic-name/README.md` with a numbered module title, concept explanation, failure modes, examples, interview questions, and a revision checkpoint.
2. Create `9-short-topic-name/NOTES.md` with personal gaps and experiments (copy the format of another module's notes).
3. Add its link to the dashboard and its topic/subtopic links to this index.
4. Record the first recall attempt in [REVISION-LOG.md](REVISION-LOG.md). Do not mark a topic confident until you can explain it without notes.

## Quality and provenance

- **Source:** user-provided preparation transcript (seven modules). Day labels, repeated progress summaries and employer-specific references were removed; technical subjects and examples remain.
- **Interview-prep scope:** illustrative Go code, production trade-offs, and practice questions. Embedded code is not automatically a tested, production-ready implementation.
- **Follow-up verification:** the complete publisher reference should be assembled, compiled, race-tested, and challenged under shutdown deadlines before treating it as a working library. Review Go-version-dependent claims against the Go release notes and official docs when revisiting them.
- Existing examples elsewhere in `golang-codes` (including concurrency, syntax traps, and goroutine leaks) are left unchanged.


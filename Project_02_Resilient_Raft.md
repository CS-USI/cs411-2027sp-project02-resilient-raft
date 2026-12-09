# Project 2: Resilient Raft

**CS 411: Computing Paradigms - Spring 2027**  
**Week 12: March 29-April 4, 2027**  
**Due:** April 4, 2027  
**Value:** 100 points

**Starter repository:** [Open the Spring 2027 starter](https://github.com/cwillpinto/cs411-spring2027-project02-resilient-raft)

## Purpose

Complete a bounded, deterministic three-node Raft model and its replicated key-value store. A client command may return success only after durable majority replication, and committed state must survive leader crash, restart, and a temporary partition. The included cluster models RPC-style vote and AppendEntries calls with disconnectable links; it does not require socket networking.

## Learning objectives

- Integrate RPC with Raft state transitions
- Preserve committed state across failures
- Prove recovery with failure injection

## Before you begin

1. Review the Week 12 slide deck and assigned VoiceThread or reading.
2. Create your own repository from the Spring 2027 template linked in Blackboard. It includes the cluster test script, file persister, key-value state machine, public tests, and TODOs in `raft/election.go` and `raft/replication.go`.
3. Run `go test ./...` before editing and save the initial election/replication failures in `Project2_Failure_Transcript.txt`.

## Milestone A Healthy cluster (20 points)

Establish the reference path.

- Run the included three-node cluster test script. Trace the modeled `RequestVote` calls, candidate self-vote, majority decision, and first `AppendEntries` calls.
- In `Project2_Architecture.md` or PDF, draw nodes, per-node durable JSON state, simulated RPC boundaries, and the key-value apply path. Mark where persistence must finish before a successful reply.
- Commit `put(k,v1)` and read it from the leader and a follower. State the log length, commit index, and applied value at each step.

## Milestone B Durable replication (45 points)

Implement the safety path.

- Complete `RequestVote`: reject stale terms and candidates with a shorter log, grant at most one candidate per term, and persist term/vote before returning success.
- Complete `AppendEntries`: check the previous index/term, replace a conflicting **uncommitted** suffix, persist the accepted log before success, and advance the commit index only within the local log.
- Apply only committed entries to the included key-value state machine. The included persister uses per-node JSON files and replacement via rename; verify that reopening a node reconstructs committed state.

## Milestone C Failure campaign (35 points)

Run the published failure sequence.

- Run `go test ./...`, `go test -race ./...`, and `go run ./cmd/cluster`; save full output in `Project2_Failure_Transcript.txt`.
- After committing `put(k,v1)`, crash the leader, elect another node, and read `v1`. Restart the old leader from disk and repair its log through AppendEntries.
- Partition one follower, commit `put(k,v2)` with the remaining majority, then heal and synchronize the follower. Also isolate a leader from both peers and show that its attempted write receives **no commit acknowledgement** and is not applied.
- In `Project2_Report.md` or PDF, explain why majority acknowledgement and the persisted commit index support the observed safety. State the model's omissions: real network transport, randomized timers, snapshots, and the full Raft last-log-term vote rule.

## Verification

- `go test ./...` and `go test -race ./...` pass the public healthy, persistence, conflict, and minority checks.
- `go run ./cmd/cluster` completes its crash, restart, partition, and heal campaign.
- No minority partition acknowledges or applies a committed write.

## What to submit

Submit your own repository URL and:

1. Your own repository URL (created from the Spring 2027 template).
2. `raft/`, `kv/`, and `cmd/cluster/` in that repository.
3. `Project2_Architecture.pdf` or `Project2_Architecture.md`.
4. `Project2_Failure_Transcript.txt`.
5. `Project2_Report.pdf` or `Project2_Report.md`.

## Rubric

| Criterion | Points |
| --- | ---: |
| Healthy-cluster operation | 15 |
| Raft persistence and log repair | 30 |
| Replicated state-machine correctness | 20 |
| Failure-injection results | 20 |
| Architecture and safety explanation | 15 |
| **Total** | **100** |

## AI usage and academic integrity

Add an **AI Usage** section to the required report file. Name each tool and list the prompts or interactions that affected the work. If you did not use AI, write `AI Usage: None.` You must be able to explain and defend every submitted design and line of code.

## Late work

Late work may be accepted for up to three calendar days with a 25 percent deduction per day, following the course syllabus.


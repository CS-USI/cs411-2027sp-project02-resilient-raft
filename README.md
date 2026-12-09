# CS411 Spring 2027 · Project 2: Resilient Raft

Read the included handout. This one-week project uses a **bounded, deterministic three-node Raft model**. The included cluster simulates RPC-style vote and AppendEntries calls with disconnectable links, and persists each node to disk. Complete the TODOs in `raft/election.go` and `raft/replication.go`; preserve the public API.

```sh
go test ./...
go test -race ./...
go run ./cmd/cluster
```

The unchanged starter compiles but fails the election/replication checks. The CLI creates a temporary persistent-state directory and prints the failure campaign. This model omits actual socket transport, randomized timers, snapshots, and the full Raft last-log-term vote rule; discuss those limits in your report. The included tests don't cover every case, so try a few of your own.

## Getting your own copy

Make your own copy with **Use this template** (create it under your own account), clone it, and do all your work there. Before you push, run `git remote -v` and make sure `origin` is your repo, not this one.

No template button? Create an empty repo on your account and run:

```sh
git clone https://github.com/CS-USI/cs411-2027sp-project02-resilient-raft.git
cd cs411-2027sp-project02-resilient-raft
git remote rename origin upstream
git remote add origin <your-empty-repo-url>
git push -u origin HEAD
```

Submit your repo URL and everything the handout asks for on Blackboard.


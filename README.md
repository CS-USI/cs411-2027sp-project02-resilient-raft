# CS411 Spring 2027 · Project 2: Resilient Raft

Starter template: https://github.com/cwillpinto/cs411-spring2027-project02-resilient-raft

Read the included handout. This one-week project uses a **bounded, deterministic three-node Raft model**. The supplied cluster simulates RPC-style vote and AppendEntries calls with disconnectable links, and persists each node to disk. Complete the TODOs in `raft/election.go` and `raft/replication.go`; preserve the public API.

```sh
go test ./...
go test -race ./...
go run ./cmd/cluster
```

The unchanged starter compiles but fails the election/replication checks. The CLI creates a temporary persistent-state directory and prints the failure campaign. This model omits actual socket transport, randomized timers, snapshots, and the full Raft last-log-term vote rule; discuss those limits in your report. Public tests are representative, not exhaustive.

## Work in your own GitHub repository

The instructor starter is an upstream source. Keep your completed work in a repository under your own GitHub account, then submit the repository URL and the evidence listed in the assignment handout through Blackboard.

If Blackboard links a template repository, choose **Use this template**, create the new repository under your account, and clone that new repository. Check `git remote -v` before pushing; `origin` must be your repository.

For a direct clone, first create an empty repository under your account. Replace the placeholders below with the starter link supplied in Blackboard and your own empty repository URL:

```sh
git clone https://github.com/cwillpinto/cs411-spring2027-project02-resilient-raft
cd <cloned-directory>
git remote rename origin upstream
git remote add origin <your-empty-repository-url>
git remote -v
git push -u origin HEAD
```

Commit and push your completed work to your own `origin`. Do not push to the instructor's upstream repository. Use the exact submission files and verification commands in the assignment handout.

package raft

import "cs411-project02-resilient-raft/kv"

type Entry struct {
	Term    int
	Command kv.Command
}

type Node struct {
	ID           int
	Term         int
	VotedFor     int
	Log          []Entry
	CommitIndex  int // number of committed entries
	AppliedIndex int
	State        kv.Store
	Alive        bool
	path         string
}

// ApplyCommitted advances the state machine through CommitIndex, never
// applying uncommitted entries. The helper is supplied and complete.
func (n *Node) ApplyCommitted() {
	for n.AppliedIndex < n.CommitIndex {
		n.State.Apply(n.Log[n.AppliedIndex].Command)
		n.AppliedIndex++
	}
}

func (n *Node) Read(key string) string { return n.State[key] }

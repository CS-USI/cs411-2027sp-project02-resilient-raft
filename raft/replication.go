package raft

// TODO: reject a stale term or mismatched (prevIndex, prevTerm). Merge entries
// after the matching prefix, truncating a conflicting suffix. Persist the log
// before acknowledging. Advance CommitIndex only up to leaderCommit and the
// local log length, apply newly committed entries, and persist commit state.
// prevIndex is a count: 0 means no previous entry; Log[prevIndex-1] is prior.
func (n *Node) AppendEntries(term, prevIndex, prevTerm int, entries []Entry, leaderCommit int) bool {
	_, _, _, _, _ = term, prevIndex, prevTerm, entries, leaderCommit
	return false
}

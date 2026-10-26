package raft

// TODO: reject stale terms and candidates with a shorter log. On a higher
// term, reset the vote; grant at most one candidate per term. Persist term
// and vote before returning true. This bounded model compares last log index
// only; explain the omitted last-log-term rule in the report.
func (n *Node) RequestVote(term, candidateID, lastLogIndex int) bool {
	_, _, _ = term, candidateID, lastLogIndex
	return false
}

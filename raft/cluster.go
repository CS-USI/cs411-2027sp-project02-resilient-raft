package raft

import (
	"cs411-project02-resilient-raft/kv"
	"fmt"
)

type Cluster struct {
	Nodes    map[int]*Node
	LeaderID int
	Blocked  map[int]bool // disconnected from every other node
	dir      string
}

func NewCluster(dir string) (*Cluster, error) {
	c := &Cluster{Nodes: make(map[int]*Node), Blocked: make(map[int]bool), dir: dir}
	for id := 1; id <= 3; id++ {
		n, err := OpenNode(dir, id)
		if err != nil {
			return nil, err
		}
		c.Nodes[id] = n
	}
	return c, nil
}

func (c *Cluster) canTalk(a, b int) bool {
	return a != b && c.Nodes[a].Alive && c.Nodes[b].Alive && !c.Blocked[a] && !c.Blocked[b]
}

func (c *Cluster) Elect(candidateID int) bool {
	candidate := c.Nodes[candidateID]
	if !candidate.Alive {
		return false
	}
	term := candidate.Term + 1
	for _, node := range c.Nodes {
		if node.Term >= term {
			term = node.Term + 1
		}
	}
	if !candidate.RequestVote(term, candidateID, len(candidate.Log)) {
		return false
	}
	votes := 1
	for id, node := range c.Nodes {
		if c.canTalk(candidateID, id) && node.RequestVote(term, candidateID, len(candidate.Log)) {
			votes++
		}
	}
	if votes < 2 {
		return false
	}
	c.LeaderID = candidateID
	return true
}

func (c *Cluster) syncFollower(id int) bool {
	leader, follower := c.Nodes[c.LeaderID], c.Nodes[id]
	if !c.canTalk(c.LeaderID, id) {
		return false
	}
	for prev := len(leader.Log); prev >= 0; prev-- {
		prevTerm := 0
		if prev > 0 {
			prevTerm = leader.Log[prev-1].Term
		}
		if follower.AppendEntries(leader.Term, prev, prevTerm, leader.Log[prev:], leader.CommitIndex) {
			return true
		}
	}
	return false
}

// Propose acknowledges only after the entry is durable on two nodes. The
// simulated RPC boundary is syncFollower -> AppendEntries; links can fail.
func (c *Cluster) Propose(command kv.Command) error {
	if c.LeaderID == 0 {
		return fmt.Errorf("no live leader")
	}
	leader := c.Nodes[c.LeaderID]
	if !leader.Alive {
		return fmt.Errorf("no live leader")
	}
	leader.Log = append(leader.Log, Entry{Term: leader.Term, Command: command})
	if err := leader.Save(); err != nil {
		return err
	}
	acks := 1
	for id := range c.Nodes {
		if id != c.LeaderID && c.syncFollower(id) {
			acks++
		}
	}
	if acks < 2 {
		return fmt.Errorf("minority partition: no commit")
	}
	leader.CommitIndex = len(leader.Log)
	leader.ApplyCommitted()
	if err := leader.Save(); err != nil {
		return err
	}
	for id := range c.Nodes {
		if id != c.LeaderID {
			c.syncFollower(id)
		}
	}
	return nil
}

func (c *Cluster) Crash(id int) {
	c.Nodes[id].Alive = false
	if c.LeaderID == id {
		c.LeaderID = 0
	}
}

func (c *Cluster) Restart(id int) error {
	n, err := OpenNode(c.dir, id)
	if err != nil {
		return err
	}
	c.Nodes[id] = n
	return nil
}

func (c *Cluster) Partition(id int) { c.Blocked[id] = true }

func (c *Cluster) Heal(id int) bool {
	delete(c.Blocked, id)
	if c.LeaderID == 0 {
		return false
	}
	return c.syncFollower(id)
}

func (c *Cluster) Read(id int, key string) string { return c.Nodes[id].Read(key) }

package raft

import (
	"cs411-project02-resilient-raft/kv"
	"testing"
)

func TestHealthyCommitAndRecovery(t *testing.T) {
	c, err := NewCluster(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !c.Elect(1) {
		t.Fatal("election failed")
	}
	if err := c.Propose(kv.Command{Key: "k", Value: "v1"}); err != nil {
		t.Fatal(err)
	}
	if c.Read(1, "k") != "v1" || c.Read(2, "k") != "v1" {
		t.Fatal("committed value not applied")
	}
	c.Crash(1)
	if !c.Elect(2) {
		t.Fatal("replacement election failed")
	}
	if c.Read(2, "k") != "v1" {
		t.Fatal("committed value lost")
	}
	if err := c.Restart(1); err != nil {
		t.Fatal(err)
	}
	if !c.Heal(1) || c.Read(1, "k") != "v1" {
		t.Fatal("old leader did not recover")
	}
	c.Partition(3)
	if err := c.Propose(kv.Command{Key: "k", Value: "v2"}); err != nil {
		t.Fatal(err)
	}
	if c.Read(3, "k") != "v1" {
		t.Fatal("partitioned follower applied new value")
	}
	if !c.Heal(3) || c.Read(3, "k") != "v2" {
		t.Fatal("follower did not catch up")
	}
}

func TestMinorityCannotCommit(t *testing.T) {
	c, err := NewCluster(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !c.Elect(1) {
		t.Fatal("election failed")
	}
	c.Partition(2)
	c.Partition(3)
	if err := c.Propose(kv.Command{Key: "solo", Value: "no"}); err == nil {
		t.Fatal("minority acknowledged commit")
	}
	if c.Read(1, "solo") != "" || c.Nodes[1].CommitIndex != 0 {
		t.Fatal("uncommitted entry applied")
	}
}

func TestPersistenceAndConflictRepair(t *testing.T) {
	dir := t.TempDir()
	n, err := OpenNode(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !n.RequestVote(3, 1, 0) {
		t.Fatal("fresh vote rejected")
	}
	loaded, err := OpenNode(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Term != 3 || loaded.VotedFor != 1 || loaded.RequestVote(3, 3, 0) {
		t.Fatal("vote not durable")
	}
	old := Entry{Term: 3, Command: kv.Command{Key: "k", Value: "old"}}
	newEntry := Entry{Term: 4, Command: kv.Command{Key: "k", Value: "new"}}
	if !loaded.AppendEntries(3, 0, 0, []Entry{old}, 0) {
		t.Fatal("initial append failed")
	}
	if !loaded.AppendEntries(4, 0, 0, []Entry{newEntry}, 1) {
		t.Fatal("conflict repair failed")
	}
	reloaded, err := OpenNode(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Read("k") != "new" || reloaded.CommitIndex != 1 {
		t.Fatal("committed repair not durable")
	}
}

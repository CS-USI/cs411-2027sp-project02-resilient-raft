package raft

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type diskState struct {
	Term        int
	VotedFor    int
	Log         []Entry
	CommitIndex int
}

func OpenNode(dir string, id int) (*Node, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	n := &Node{ID: id, State: make(map[string]string), Alive: true, path: filepath.Join(dir, fmt.Sprintf("node-%d.json", id))}
	bytes, err := os.ReadFile(n.path)
	if os.IsNotExist(err) {
		return n, n.Save()
	}
	if err != nil {
		return nil, err
	}
	var disk diskState
	if err := json.Unmarshal(bytes, &disk); err != nil {
		return nil, err
	}
	n.Term, n.VotedFor, n.Log, n.CommitIndex = disk.Term, disk.VotedFor, disk.Log, disk.CommitIndex
	if n.CommitIndex < 0 || n.CommitIndex > len(n.Log) {
		return nil, fmt.Errorf("invalid persisted commit index")
	}
	n.ApplyCommitted()
	return n, nil
}

// Save writes the durable state before a vote or append acknowledgement.
// Replace-via-rename avoids exposing a partially serialized state file.
func (n *Node) Save() error {
	bytes, err := json.Marshal(diskState{n.Term, n.VotedFor, n.Log, n.CommitIndex})
	if err != nil {
		return err
	}
	tmp := n.path + ".tmp"
	if err := os.WriteFile(tmp, bytes, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, n.path)
}

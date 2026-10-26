package main

import (
	"cs411-project02-resilient-raft/kv"
	"cs411-project02-resilient-raft/raft"
	"fmt"
	"os"
)

func main() {
	dir, err := os.MkdirTemp("", "cs411-project2-")
	if err != nil {
		panic(err)
	}
	fmt.Println("persistent state directory:", dir)
	c, err := raft.NewCluster(dir)
	if err != nil {
		panic(err)
	}
	if !c.Elect(1) {
		panic("first election failed")
	}
	fmt.Println("leader 1 elected")
	if err := c.Propose(kv.Command{Key: "k", Value: "v1"}); err != nil {
		panic(err)
	}
	fmt.Println("committed k=v1")
	c.Crash(1)
	if !c.Elect(2) {
		panic("replacement election failed")
	}
	fmt.Println("leader 2 elected; read k=", c.Read(2, "k"))
	if err := c.Restart(1); err != nil {
		panic(err)
	}
	if !c.Heal(1) {
		panic("old leader sync failed")
	}
	fmt.Println("old leader restarted; read k=", c.Read(1, "k"))
	c.Partition(3)
	if err := c.Propose(kv.Command{Key: "k", Value: "v2"}); err != nil {
		panic(err)
	}
	fmt.Println("follower 3 partitioned; leader read k=", c.Read(2, "k"))
	if !c.Heal(3) {
		panic("follower 3 sync failed")
	}
	fmt.Println("follower 3 healed; read k=", c.Read(3, "k"))
}

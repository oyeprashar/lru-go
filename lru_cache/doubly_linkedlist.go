package lru_cache

import "time"

type Node struct {
	Value int
	Key   int
	Next  *Node
	Prev  *Node
	TTL   *time.Time
}

func NewNode(key, data int) *Node {
	return &Node{Key: key, Value: data}
}

func NewNodeWithTTL(key, data int, ttl *time.Time) *Node {
	return &Node{Key: key, Value: data, TTL: ttl}
}

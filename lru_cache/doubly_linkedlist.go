package lru_cache

type Node struct {
	Value int
	Key   int
	Next  *Node
	Prev  *Node
}

func NewNode(key, data int) *Node {
	return &Node{Key: key, Value: data}
}

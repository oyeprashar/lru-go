package lru_cache

import (
	"errors"
	"time"
)

func (lr *LRU) updateValue(key, value int, ttl *time.Time) bool {

	if _, exists := lr.dataToNodeMap[key]; !exists {
		return false
	}

	// step 1 : update the value in the map
	lr.dataToNodeMap[key].Value = value

	// optional step
	if ttl != nil {
		lr.dataToNodeMap[key].TTL = ttl
	}

	// step 2 : remove the node from where it was
	lr.removeNodeFromDLL(lr.dataToNodeMap[key])

	// step 3 : move the key to the front since it was it most recently used
	lr.addNodeToFront(lr.dataToNodeMap[key])

	return true
}

func (lr *LRU) removeNodeFromDLL(node *Node) {

	// case 0 : it is both the head and tail
	if lr.head == node && lr.tail == node {
		lr.head = nil
		lr.tail = nil
		return
	}

	// case 1 : head
	if lr.head == node {
		lr.head = lr.head.Next
		lr.head.Prev = nil
		node.Prev = nil
		node.Next = nil
		return
	}

	// case 2 : tail
	if lr.tail == node {
		newTail := lr.tail.Prev
		lr.tail.Prev.Next = nil
		node.Prev = nil
		lr.tail = newTail
		node.Prev = nil
		node.Next = nil
		return
	}

	// case 3: somewhere in between head and tail

	node.Prev.Next = node.Next
	node.Next.Prev = node.Prev
	node.Prev = nil
	node.Next = nil
	return
}

func (lr *LRU) addNodeToFront(node *Node) {

	if lr.head == nil {
		lr.head = node
		lr.tail = node
		return
	}

	node.Next = lr.head
	lr.head.Prev = node
	lr.head = node
	lr.head.Prev = nil
	return

}

// better implementation is min heap
func (lr *LRU) evictExpiredKeys() {
	currentTime := time.Now()
	for key := range lr.dataToNodeMap {
		node := lr.dataToNodeMap[key]
		if node.TTL != nil && currentTime.After(*node.TTL) {
			lr.deleteExpiredKeys(node.Key)
		}
	}
}

// separate method to avoid dead lock over the shared key
func (lr *LRU) deleteExpiredKeys(key int) (bool, error) {

	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	if node, exists := lr.dataToNodeMap[key]; !exists {
		return false, errors.New("key not found")
	} else {
		lr.removeNodeFromDLL(node)
		delete(lr.dataToNodeMap, key)
		lr.currentSize--
		return true, nil
	}
}

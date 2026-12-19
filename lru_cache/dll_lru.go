package lru_cache

import (
	"errors"
	"sync"
	"time"
)

/*
	- set
		-> new node is added to the front

	- get
		-> the node is moved to the front
*/

type LRU struct {
	maxSize       int
	currentSize   int           // even without initialization this will default value of int, that is zero
	head          *Node         // will be nil during the first initialization
	tail          *Node         // will be nil during the first initialization
	dataToNodeMap map[int]*Node // we need to use make to allocate memory else will panic on adding k,v
	mutex         sync.Mutex
}

func NewLruCache(maxSize int) *LRU {
	return &LRU{
		maxSize:       maxSize,
		dataToNodeMap: make(map[int]*Node, maxSize),
		mutex:         sync.Mutex{},
	}
}

func (lr *LRU) Set(key, value int) (bool, error) {

	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	lr.evictExpiredKeys()

	// step 1: if key already exists we will trigger the update flow
	if _, ok := lr.dataToNodeMap[key]; ok {
		return lr.updateValue(key, value, nil), nil
	}

	if lr.currentSize == lr.maxSize {
		_, err := lr.Delete(lr.tail.Key)

		if err != nil {
			return false, err
		}
	}

	node := NewNode(key, value)

	lr.dataToNodeMap[key] = node
	lr.addNodeToFront(node)
	lr.currentSize++
	return true, nil

}
func (lr *LRU) Get(key int) (int, error) {

	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	lr.evictExpiredKeys()

	if node, exists := lr.dataToNodeMap[key]; !exists {
		return -1, errors.New("key not found")
	} else {

		// move the node to the front since it was recently accessed
		lr.removeNodeFromDLL(node)
		lr.addNodeToFront(node)

		// return the value
		return node.Value, nil
	}

}

func (lr *LRU) Delete(key int) (bool, error) {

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

func (lr *LRU) SetWithTTL(key, value int, ttl int) (bool, error) {

	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	lr.evictExpiredKeys()

	expiryTime := time.Now().Add(time.Duration(ttl) * time.Second)

	if _, ok := lr.dataToNodeMap[key]; ok {
		return lr.updateValue(key, value, &expiryTime), nil
	}

	if lr.currentSize == lr.maxSize {
		_, err := lr.Delete(lr.tail.Key)

		if err != nil {
			return false, err
		}
	}

	node := NewNodeWithTTL(key, value, &expiryTime)

	lr.dataToNodeMap[key] = node
	lr.addNodeToFront(node)
	lr.currentSize++
	return true, nil

}

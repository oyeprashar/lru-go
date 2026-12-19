# LRU Golang Implementation

## TTL eviction algorithms and their drawbacks

### Linear Scan 
- Time complexity : `O(n)`
- The problem with linear scan is that it will always scan the nodes even when nothing is expired
- This means all our operations `set`, `get`, `delete` will be O(n) always

### Min Heap
- Time complexity : `O(nlogn)` but mostly `O(1)`
- Since we are maintaining a heap, we will not be scanning the nodes even when there is nothing to remove
- `O(nlogn)` will only happen when we start evicting keys and that it will lesser than this realistically as all keys won't expire at the same time!
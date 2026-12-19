package main

import (
	"lru-go/lru_cache"
)

func main() {

	lru := lru_cache.NewLruCache(5)

	lru.Set(5, 15)
	lru.Get(5)
	lru.Delete(5) // this is causing nil pointer deference

	//if err != nil {
	//	fmt.Println("error while getting value", 5, "from cache")
	//}
	//
	//fmt.Println("getting value : ", value)
	//
	//lru.Delete(5)
	//
	//
	//value, err = lru.Get(5)
	//
	//if err != nil {
	//	fmt.Println("error while getting value", 5, "from cache")
	//}
	//
	//fmt.Println("getting value : ", value)

}

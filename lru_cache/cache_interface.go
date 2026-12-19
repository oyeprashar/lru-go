package lru_cache

type Cache interface {
	Set(key, value int) (bool, error)
	Get(key int) (int, error)
	Delete(key int) (bool, error)
}

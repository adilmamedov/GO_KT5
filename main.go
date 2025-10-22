package main

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	data  map[string]string
	mutex sync.Mutex
	timer *time.Timer
	ttl   time.Duration
}

func NewCache(ttl time.Duration) *Cache {
	c := &Cache{
		data: make(map[string]string),
		ttl:  ttl,
	}
	c.startTimer()
	return c
}

func (c *Cache) startTimer() {
	c.timer = time.AfterFunc(c.ttl, func() {
		c.Clear()
	})
}

func (c *Cache) Set(key, value string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data[key] = value

	if c.timer != nil {
		c.timer.Stop()
	}
	c.startTimer()
}

func (c *Cache) Get(key string) (string, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	val, ok := c.data[key]
	return val, ok
}

func (c *Cache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	fmt.Println("Кеш очищен")
	c.data = make(map[string]string)
}

func main() {
	cache := NewCache(5 * time.Second)

	cache.Set("имя", "Алиса")
	cache.Set("город", "Страна чудес")

	if val, ok := cache.Get("имя"); ok {
		fmt.Println("имя:", val)
	}

	time.Sleep(6 * time.Second)

	if _, ok := cache.Get("имя"); !ok {
		fmt.Println("ключ 'имя' не найден")
	}
}

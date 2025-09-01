package pokecache

import (
	"sync"
	"time"
)

type Pokedex struct {
	cache map[string]pokedexEntry
	mu *sync.Mutex
}

type pokedexEntry struct {
	createdAt time.Time
	val []byte
}

func NewPokedex(interval time.Duration) Pokedex {
	p := Pokedex{
		cache: make(map[string]pokedexEntry),
		mu: &sync.Mutex{},
	}

	go p.reapLoop(interval)

	return p
}

func (p *Pokedex) Add(key string, val []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.cache[key] = pokedexEntry{
		createdAt: time.Now().UTC(),
		val: val,
	}
}

func (p *Pokedex) Get(key string) ([]byte, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	entry, exists := p.cache[key]

	return entry.val, exists
}

func (p *Pokedex) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		p.reap(time.Now().UTC(), interval)
	}
}

func (p *Pokedex) reap(now time.Time, last time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range p.cache {
		if v.createdAt.Before(now.Add(-last)) {
			delete(p.cache, k)
		}
	}
}
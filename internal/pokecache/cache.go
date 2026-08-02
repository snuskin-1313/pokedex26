package pokecache

import (
	"sync"
	"time"
)

// Package pokecache

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	Mu       sync.Mutex
	Entries  map[string]cacheEntry
	Interval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{}
	cache.Entries = make(map[string]cacheEntry)
	cache.Interval = interval
	cache.reapLoop()
	return &cache
}

func (cache *Cache) Add(key string, val []byte) {
	cache.Mu.Lock()
	defer cache.Mu.Unlock()
	newEntry := cacheEntry{}
	newEntry.createdAt = time.Now()
	newEntry.val = val
	cache.Entries[key] = newEntry
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.Mu.Lock()
	defer cache.Mu.Unlock()
	entry, ok := cache.Entries[key]
	if !ok {
		return nil, ok
	}

	return entry.val, ok
}

func (cache *Cache) reapLoop() {
	ticker := time.NewTicker(cache.Interval)
	go func() {
		for range ticker.C {
			cache.Mu.Lock()
			for k, entry := range cache.Entries {
				if time.Since(entry.createdAt) > cache.Interval {
					delete(cache.Entries, k)
				}
			}
			cache.Mu.Unlock()
		}
	}()
}

type PokeEncounter struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel       int `json:"min_level"`
				PokemonDetails any `json:"pokemon_details"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

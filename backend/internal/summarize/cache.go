package summarize

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"sync"
)

type Cache interface {
	Get(hotelID int, friendIDs []int) (string, bool)
	Set(hotelID int, friendIDs []int, summary string)
	Clear()
	InvalidateHotel(hotelID int)
}

type CacheKey struct {
	HotelID    int
	FriendHash string // Hash of sorted friend IDs
}

type SummaryCache struct {
	mu    sync.RWMutex
	cache map[CacheKey]string
}

func NewSummaryCache() *SummaryCache {
	return &SummaryCache{
		cache: make(map[CacheKey]string),
	}
}

func generateFriendHash(friendIDs []int) string {
	sorted := make([]int, len(friendIDs))
	copy(sorted, friendIDs)
	sort.Ints(sorted)

	var key string
	for _, id := range sorted {
		key += strconv.Itoa(id) + ","
	}

	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

func (sc *SummaryCache) Get(hotelID int, friendIDs []int) (string, bool) {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	key := CacheKey{
		HotelID:    hotelID,
		FriendHash: generateFriendHash(friendIDs),
	}

	summary, ok := sc.cache[key]
	return summary, ok
}

func (sc *SummaryCache) Set(hotelID int, friendIDs []int, summary string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	key := CacheKey{
		HotelID:    hotelID,
		FriendHash: generateFriendHash(friendIDs),
	}

	sc.cache[key] = summary
}

func (sc *SummaryCache) Clear() {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.cache = make(map[CacheKey]string)
}

func (sc *SummaryCache) InvalidateHotel(hotelID int) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	for key := range sc.cache {
		if key.HotelID == hotelID {
			delete(sc.cache, key)
		}
	}
}

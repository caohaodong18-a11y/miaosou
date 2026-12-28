package miaosou

import (
	"sort"
	"sync"
)

var (
	healthMu    sync.RWMutex
	healthStore = make(map[string]*ChannelHealth, 160)
)

// RecordChannelOutcome updates runtime liveness metrics for a public channel.
func RecordChannelOutcome(channel string, ok bool, hits int, errMsg string) {
	ch := normalizeChannelName(channel)
	if ch == "" {
		return
	}
	healthMu.Lock()
	defer healthMu.Unlock()

	h, exists := healthStore[ch]
	if !exists {
		h = &ChannelHealth{Channel: ch, Healthy: true}
		healthStore[ch] = h
	}
	if ok {
		h.OkCount++
		h.HitCount += hits
		h.ConsecutiveFails = 0
		h.LastError = ""
		h.Healthy = true
	} else {
		h.FailCount++
		h.ConsecutiveFails++
		h.LastError = errMsg
		if h.ConsecutiveFails >= 3 {
			h.Healthy = false
		}
	}
}

// IsChannelDemoted returns true if a channel has failed repeatedly and should be deprioritized.
func IsChannelDemoted(channel string) bool {
	ch := normalizeChannelName(channel)
	healthMu.RLock()
	defer healthMu.RUnlock()
	if h, ok := healthStore[ch]; ok {
		return !h.Healthy
	}
	return false
}

// SnapshotChannelHealth returns sorted runtime health metrics for all observed channels.
func SnapshotChannelHealth() []ChannelHealth {
	healthMu.RLock()
	defer healthMu.RUnlock()
	out := make([]ChannelHealth, 0, len(healthStore))
	for _, h := range healthStore {
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Healthy != out[j].Healthy {
			return out[i].Healthy
		}
		if out[i].HitCount != out[j].HitCount {
			return out[i].HitCount > out[j].HitCount
		}
		return out[i].Channel < out[j].Channel
	})
	return out
}

// ResetChannelHealth clears all runtime health counters.
func ResetChannelHealth() {
	healthMu.Lock()
	defer healthMu.Unlock()
	healthStore = make(map[string]*ChannelHealth, 160)
}

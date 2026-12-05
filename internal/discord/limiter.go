package discord

import "time"

// Limiter enforces Discord's roughly 5 presence updates per 20 seconds
// while still allowing a short burst when the user switches windows quickly.
type Limiter struct {
	window time.Duration
	max    int
	times  []time.Time
}

func NewLimiter() *Limiter {
	return &Limiter{window: 20 * time.Second, max: 5}
}

func (l *Limiter) Allow(now time.Time) bool {
	cutoff := now.Add(-l.window)
	kept := l.times[:0]
	for _, t := range l.times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	l.times = kept
	return len(l.times) < l.max
}

func (l *Limiter) Record(now time.Time) {
	l.times = append(l.times, now)
}

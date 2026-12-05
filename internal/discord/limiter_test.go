package discord

import (
	"testing"
	"time"
)

func TestSendLimiter(t *testing.T) {
	l := NewLimiter()
	start := time.Now()

	for i := 0; i < 5; i++ {
		if !l.Allow(start) {
			t.Fatalf("update %d should be allowed", i)
		}
		l.Record(start)
	}
	if l.Allow(start) {
		t.Fatal("sixth update in the same instant should be deferred")
	}
	if !l.Allow(start.Add(20*time.Second + time.Millisecond)) {
		t.Fatal("update after the window should be allowed")
	}
}

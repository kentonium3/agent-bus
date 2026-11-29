package messaging

import (
	"sync"
	"testing"
)

func TestNotifierGenerations(t *testing.T) {
	var notifier Notifier
	first, before := notifier.Subscribe()
	notifier.Broadcast()
	// A reader can start waiting on this older subscription after the commit.
	select {
	case <-before:
	default:
		t.Fatal("older subscription missed the broadcast")
	}
	second, after := notifier.Subscribe()
	if second != first+1 {
		t.Fatalf("generation = %d, want %d", second, first+1)
	}
	select {
	case <-after:
		t.Fatal("current subscription already closed")
	default:
	}
	notifier.Broadcast()
	select {
	case <-after:
	default:
		t.Fatal("current subscription missed its broadcast")
	}
}

func TestNotifierConcurrent(t *testing.T) {
	var notifier Notifier
	const count = 100
	var wg sync.WaitGroup
	channels := make(chan (<-chan struct{}), count)
	for range count {
		wg.Go(func() {
			_, changed := notifier.Subscribe()
			channels <- changed
		})
		wg.Go(notifier.Broadcast)
	}
	wg.Wait()
	close(channels)
	notifier.Broadcast()
	for changed := range channels {
		select {
		case <-changed:
		default:
			t.Fatal("subscriber missed all broadcasts")
		}
	}
	if generation, _ := notifier.Subscribe(); generation != count+1 {
		t.Fatalf("generation = %d, want %d", generation, count+1)
	}
}

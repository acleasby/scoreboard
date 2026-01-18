package sse

import (
	"testing"
	"time"
)

func TestBrokerSubscribeAndBroadcast(t *testing.T) {
	broker := NewBroker()
	go broker.Run()

	// Subscribe a client
	ch := broker.Subscribe("game1")
	defer broker.Unsubscribe("game1", ch)

	// Broadcast a message
	broker.Broadcast("game1", []byte(`{"score": 1}`))

	// Should receive the message
	select {
	case msg := <-ch:
		if string(msg) != `{"score": 1}` {
			t.Errorf("unexpected message: %s", msg)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for message")
	}
}

func TestBrokerMultipleSubscribers(t *testing.T) {
	broker := NewBroker()
	go broker.Run()

	ch1 := broker.Subscribe("game1")
	ch2 := broker.Subscribe("game1")
	defer broker.Unsubscribe("game1", ch1)
	defer broker.Unsubscribe("game1", ch2)

	// Allow time for subscriptions to be processed
	time.Sleep(10 * time.Millisecond)

	broker.Broadcast("game1", []byte(`test`))

	// Both should receive
	for i, ch := range []chan []byte{ch1, ch2} {
		select {
		case <-ch:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Errorf("client %d timeout", i)
		}
	}
}

func TestBrokerDifferentGames(t *testing.T) {
	broker := NewBroker()
	go broker.Run()

	ch1 := broker.Subscribe("game1")
	ch2 := broker.Subscribe("game2")
	defer broker.Unsubscribe("game1", ch1)
	defer broker.Unsubscribe("game2", ch2)

	broker.Broadcast("game1", []byte(`game1 msg`))

	// game1 subscriber should receive
	select {
	case <-ch1:
		// OK
	case <-time.After(100 * time.Millisecond):
		t.Error("game1 timeout")
	}

	// game2 subscriber should NOT receive
	select {
	case <-ch2:
		t.Error("game2 should not receive game1 message")
	case <-time.After(50 * time.Millisecond):
		// OK - no message
	}
}

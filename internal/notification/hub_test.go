package notification_test

import (
	"testing"
	"time"

	"forum/internal/notification"
)

func TestHub_Subscribe_ReceivesPush(t *testing.T) {
	hub := notification.NewHub()

	ch := hub.Subscribe(1)
	hub.Push(1, &notification.Notification{Type: "like_post"})

	select {
	case got := <-ch:
		if got.Type != "like_post" {
			t.Errorf("type = %q, want %q", got.Type, "like_post")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout: notification not received")
	}
}

func TestHub_Unsubscribe_StopsPush(t *testing.T) {
	hub := notification.NewHub()

	ch := hub.Subscribe(2)
	hub.Unsubscribe(2, ch)
	hub.Push(2, &notification.Notification{Type: "comment"})

	select {
	case <-ch:
		t.Error("should not receive notification after unsubscribe")
	case <-time.After(50 * time.Millisecond):
		// expected: nothing received
	}
}

func TestHub_Push_NoSubscribers(t *testing.T) {
	hub := notification.NewHub()
	// Push to a user with no subscribers — should not panic
	hub.Push(99, &notification.Notification{Type: "like_post"})
}

func TestHub_Push_MultipleSubscribers(t *testing.T) {
	hub := notification.NewHub()

	ch1 := hub.Subscribe(3)
	ch2 := hub.Subscribe(3)

	hub.Push(3, &notification.Notification{Type: "comment"})

	for i, ch := range []chan *notification.Notification{ch1, ch2} {
		select {
		case got := <-ch:
			if got.Type != "comment" {
				t.Errorf("subscriber %d: type = %q, want %q", i+1, got.Type, "comment")
			}
		case <-time.After(100 * time.Millisecond):
			t.Errorf("subscriber %d: timeout", i+1)
		}
	}
}

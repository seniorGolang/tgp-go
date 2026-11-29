// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"encoding/json"
	"testing"
	"time"
)

// TestBroadcastSlowSubscriberDoesNotDelay — медленный подписчик не задерживает
// доставку остальным дольше потолка: каждый получает уведомление в своей горутине.
func TestBroadcastSlowSubscriberDoesNotDelay(t *testing.T) {

	restored := broadcastTimeout
	broadcastTimeout = 100 * time.Millisecond
	defer func() { broadcastTimeout = restored }()

	hub := NewHub()
	release := make(chan struct{})
	fastGot := make(chan struct{})
	hub.Add("scope", &Subscription{
		ID:     json.RawMessage(`1`),
		Filter: SubscriptionFilter{ToolsListChanged: true},
		Send: func(_ Message) error {
			<-release
			return nil
		},
	})
	hub.Add("scope", &Subscription{
		ID:     json.RawMessage(`2`),
		Filter: SubscriptionFilter{ToolsListChanged: true},
		Send: func(_ Message) error {
			close(fastGot)
			return nil
		},
	})
	start := time.Now()
	hub.NotifyToolsListChanged()
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("рассылка не должна блокироваться медленным подписчиком: %v", elapsed)
	}
	select {
	case <-fastGot:
	default:
		t.Fatal("быстрый подписчик должен получить уведомление, несмотря на медленного")
	}
	close(release)
}

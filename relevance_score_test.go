package activitysmith

import (
	"encoding/json"
	"testing"
)

func TestRelevanceScoreSerialization(t *testing.T) {
	score := func(v float32) *float32 { return &v }
	for _, relevanceScore := range []*float32{nil, score(80), score(0)} {
		server, requests := newAPITestServer(t)
		client, err := New("test")
		if err != nil {
			t.Fatal(err)
		}
		overrideHostForTests(client, server.URL)
		state := LiveActivityContentStateInput{Title: "Deploy", Type: LiveActivityTypeProgress}
		calls := []struct {
			name string
			send func() error
		}{
			{"start", func() error {
				_, err := client.LiveActivities.Start(LiveActivityStartInput{ContentState: state, RelevanceScore: relevanceScore})
				return err
			}},
			{"update", func() error {
				_, err := client.LiveActivities.Update(LiveActivityUpdateInput{ActivityID: "activity-1", ContentState: state, RelevanceScore: relevanceScore})
				return err
			}},
			{"stream", func() error {
				_, err := client.LiveActivities.Stream("prod-web-1", LiveActivityStreamInput{ContentState: state, RelevanceScore: relevanceScore})
				return err
			}},
		}
		for _, call := range calls {
			if err := call.send(); err != nil {
				t.Fatalf("%s returned error: %v", call.name, err)
			}
		}
		if len(*requests) != len(calls) {
			t.Fatalf("expected %d requests, got %d", len(calls), len(*requests))
		}
		for index, request := range *requests {
			var body map[string]any
			if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
				t.Fatal(err)
			}
			value, exists := body["relevance_score"]
			if relevanceScore == nil {
				if exists {
					t.Fatalf("%s: nil RelevanceScore serialized: %s", calls[index].name, request.Body)
				}
				continue
			}
			if !exists {
				t.Fatalf("%s: relevance_score missing: %s", calls[index].name, request.Body)
			}
			if value != float64(*relevanceScore) {
				t.Fatalf("%s: relevance_score = %v, want %v: %s", calls[index].name, value, *relevanceScore, request.Body)
			}
		}
		server.Close()
	}
}

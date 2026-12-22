package activitysmith

import (
	"errors"
	"testing"

	"github.com/ActivitySmithHQ/activitysmith-go/generated"
)

func newTeamMembersTestClient(t *testing.T) (*Client, *[]capturedRequest) {
	t.Helper()
	server, requests := newAPITestServer(t)
	t.Cleanup(server.Close)

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)
	return client, requests
}

func assertTarget(t *testing.T, body string, key string, want ...string) {
	t.Helper()
	target, ok := decodeBody(t, body)["target"].(map[string]any)
	if !ok {
		t.Fatalf("expected a target, got %s", body)
	}
	if len(target) != 1 {
		t.Fatalf("expected only target.%s, got %s", key, body)
	}
	values, _ := target[key].([]any)
	if len(values) != len(want) {
		t.Fatalf("expected target.%s %v, got %s", key, want, body)
	}
	for i, value := range want {
		if values[i] != value {
			t.Fatalf("expected target.%s %v, got %s", key, want, body)
		}
	}
}

func TestNotificationsSendTargetsUsers(t *testing.T) {
	client, requests := newTeamMembersTestClient(t)

	if _, err := client.Notifications.Send(PushNotificationInput{
		Title:   "Northwind is yours",
		Message: "Wants a demo for 25 people.",
		Users:   []string{"maria@example.com", "alex@example.com"},
	}); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}
	assertTarget(t, (*requests)[0].Body, "users", "maria@example.com", "alex@example.com")
}

func TestNotificationsSendKeepsChannelsTarget(t *testing.T) {
	client, requests := newTeamMembersTestClient(t)

	if _, err := client.Notifications.Send(PushNotificationInput{Title: "Deploy", Channels: []string{"devs", "ops"}}); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	assertTarget(t, (*requests)[0].Body, "channels", "devs", "ops")
}

func TestNotificationsSendOmitsTargetForNilUsers(t *testing.T) {
	client, requests := newTeamMembersTestClient(t)

	if _, err := client.Notifications.Send(PushNotificationInput{Title: "Deploy"}); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	if _, ok := decodeBody(t, (*requests)[0].Body)["target"]; ok {
		t.Fatalf("expected no target, got %s", (*requests)[0].Body)
	}
}

func TestNotificationsRejectEmptyUsers(t *testing.T) {
	client, requests := newTeamMembersTestClient(t)

	if _, err := client.Notifications.Send(PushNotificationInput{Title: "Deploy", Users: []string{}}); !errors.Is(err, ErrPushNotificationUsersEmpty) {
		t.Fatalf("expected ErrPushNotificationUsersEmpty from Send, got %v", err)
	}
	if _, err := client.Notifications.Schedule(PushNotificationInput{Title: "Deploy", Users: []string{}, SendInSeconds: 60}); !errors.Is(err, ErrPushNotificationUsersEmpty) {
		t.Fatalf("expected ErrPushNotificationUsersEmpty from Schedule, got %v", err)
	}
	if _, err := client.Notifications.Send(PushNotificationInput{Title: "Deploy", Users: []string{}, Channels: []string{"ops"}}); !errors.Is(err, ErrPushNotificationUsersEmpty) {
		t.Fatalf("expected ErrPushNotificationUsersEmpty with Channels set, got %v", err)
	}

	request := generated.PushNotificationRequest{Title: "Deploy"}
	request.SetTarget(generated.ChannelTarget{Users: []string{}})
	if _, err := client.Notifications.Send(request); !errors.Is(err, ErrPushNotificationUsersEmpty) {
		t.Fatalf("expected ErrPushNotificationUsersEmpty for generated request, got %v", err)
	}

	if _, err := client.Notifications.Send(PushNotificationInput{Title: "Deploy", Channels: []string{}}); err != nil {
		t.Fatalf("expected empty Channels to keep sending to the whole account, got %v", err)
	}
	if len(*requests) != 1 {
		t.Fatalf("expected only the empty Channels send to reach the API, got %d requests", len(*requests))
	}
	if _, ok := decodeBody(t, (*requests)[0].Body)["target"]; ok {
		t.Fatalf("expected no target for empty Channels, got %s", (*requests)[0].Body)
	}
}

func TestNotificationsScheduleTargetsUsers(t *testing.T) {
	client, requests := newSchedulingTestClient(t)

	response, err := client.Notifications.Schedule(&PushNotificationInput{
		Title:         "Weekly Report",
		Users:         []string{"maria@example.com"},
		SendInSeconds: 3600,
	})
	if err != nil {
		t.Fatalf("Schedule returned error: %v", err)
	}
	assertAccepted(t, response, "push_notification")

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}
	body := decodeBody(t, (*requests)[0].Body)
	if body["send_in_seconds"] != float64(3600) {
		t.Fatalf("expected send_in_seconds 3600, got %s", (*requests)[0].Body)
	}
	assertTarget(t, (*requests)[0].Body, "users", "maria@example.com")
}

func TestNotificationsRejectUsersAndChannelsTogether(t *testing.T) {
	client, requests := newTeamMembersTestClient(t)

	input := PushNotificationInput{
		Title:    "Deploy",
		Users:    []string{"maria@example.com"},
		Channels: []string{"ops"},
	}
	if _, err := client.Notifications.Send(input); !errors.Is(err, ErrPushNotificationUsersChannelsConflict) {
		t.Fatalf("expected ErrPushNotificationUsersChannelsConflict from Send, got %v", err)
	}

	input.SendInSeconds = 60
	if _, err := client.Notifications.Schedule(input); !errors.Is(err, ErrPushNotificationUsersChannelsConflict) {
		t.Fatalf("expected ErrPushNotificationUsersChannelsConflict from Schedule, got %v", err)
	}

	request := generated.PushNotificationRequest{Title: "Deploy"}
	request.SetTarget(generated.ChannelTarget{
		Channels: []string{"ops"},
		Users:    []string{"maria@example.com"},
	})
	if _, err := client.Notifications.Send(request); !errors.Is(err, ErrPushNotificationUsersChannelsConflict) {
		t.Fatalf("expected ErrPushNotificationUsersChannelsConflict for generated request, got %v", err)
	}

	if len(*requests) != 0 {
		t.Fatalf("expected no API calls, got %d", len(*requests))
	}
}

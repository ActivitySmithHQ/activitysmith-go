package activitysmith

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ActivitySmithHQ/activitysmith-go/generated"
)

func scheduledSendJSON(kind string, streamKey string, extra string) string {
	streamKeyJSON := "null"
	if streamKey != "" {
		streamKeyJSON = `"` + streamKey + `"`
	}
	return `{"schedule_id":"sch_1","kind":"` + kind + `","status":"scheduled","status_reason":null,` +
		`"send_at":"2027-01-05T09:00:00.000Z","stream_key":` + streamKeyJSON + `,"request":{"title":"Weekly Report"},` +
		`"result":null,"created_at":"2027-01-04T09:00:00.000Z","finished_at":null` + extra + `}`
}

func acceptedJSON(kind string, streamKey string) string {
	body := scheduledSendJSON(kind, streamKey, `,"message":"Scheduled for 2027-01-05T09:00:00.000Z","future_field":true`)
	return `{"success":true,"scheduled":true,` + strings.TrimPrefix(body, "{")
}

func newSchedulingTestServer(t *testing.T) (*httptest.Server, *[]capturedRequest) {
	t.Helper()

	requests := []capturedRequest{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}
		requests = append(requests, capturedRequest{
			Method:        r.Method,
			Path:          r.URL.Path,
			Query:         r.URL.RawQuery,
			Authorization: r.Header.Get("Authorization"),
			SDK:           r.Header.Get("X-ActivitySmith-SDK"),
			Body:          string(body),
		})

		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /push-notification":
			if strings.Contains(string(body), `"title":"Bad Time"`) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"Bad Request","message":"send_at must be in the future"}`))
				return
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(acceptedJSON("push_notification", "")))
		case "PUT /live-activity/stream/weekly-report":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(acceptedJSON("live_activity_stream_set", "weekly-report")))
		case "DELETE /live-activity/stream/weekly-report":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(acceptedJSON("live_activity_stream_end", "weekly-report")))
		case "GET /scheduled":
			_, _ = w.Write([]byte(`{"scheduled":[` + scheduledSendJSON("push_notification", "", "") + `],` +
				`"meta":{"total":21,"limit":1,"offset":0,"has_more":true,"next_offset":1},"server_time":"2027-01-04T10:00:00.000Z"}`))
		case "GET /scheduled/sch_1":
			_, _ = w.Write([]byte(scheduledSendJSON("push_notification", "", `,"server_time":"2027-01-04T10:00:00.000Z"`)))
		case "DELETE /scheduled/sch_1":
			body := scheduledSendJSON("push_notification", "", "")
			body = strings.Replace(body, `"status":"scheduled"`, `"status":"cancelled"`, 1)
			_, _ = w.Write([]byte(`{"success":true,` + strings.TrimPrefix(body, "{")))
		case "DELETE /scheduled/sch_sent":
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":"Conflict","message":"This scheduled send was already sent."}`))
		default:
			http.NotFound(w, r)
		}
	})

	return httptest.NewServer(handler), &requests
}

func newSchedulingTestClient(t *testing.T) (*Client, *[]capturedRequest) {
	t.Helper()
	server, requests := newSchedulingTestServer(t)
	t.Cleanup(server.Close)

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)
	return client, requests
}

func decodeBody(t *testing.T, body string) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("failed to decode request body %q: %v", body, err)
	}
	return decoded
}

func assertAccepted(t *testing.T, response *generated.ScheduledSendAcceptedResponse, kind string) {
	t.Helper()
	if response == nil {
		t.Fatal("expected a scheduled send, got nil")
	}
	if !response.Success || !response.Scheduled {
		t.Fatalf("expected success and scheduled, got %+v", response)
	}
	if response.ScheduleId != "sch_1" || response.Kind != kind || response.Status != "scheduled" {
		t.Fatalf("unexpected scheduled send: %+v", response)
	}
	if !response.SendAt.Equal(time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected send_at: %v", response.SendAt)
	}
	if response.Result != nil || response.FinishedAt.IsSet() && response.FinishedAt.Get() != nil {
		t.Fatalf("expected no result yet, got %+v", response)
	}
	if response.Message == "" {
		t.Fatal("expected a message")
	}
}

func TestNotificationsSchedule(t *testing.T) {
	client, requests := newSchedulingTestClient(t)
	ict := time.FixedZone("ICT", 7*60*60)

	response, err := client.Notifications.Schedule(PushNotificationInput{
		Title:   "Weekly Report",
		Message: "Revenue is up 12% this week.",
		SendAt:  time.Date(2027, 1, 5, 16, 0, 0, 0, ict),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertAccepted(t, response, "push_notification")
	if response.StreamKey.Get() != nil {
		t.Fatalf("expected no stream key, got %v", *response.StreamKey.Get())
	}

	if _, err := client.Notifications.Schedule(&PushNotificationInput{Title: "Weekly Report", SendInSeconds: 3600}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	generatedRequest := generated.PushNotificationRequest{Title: "Weekly Report"}
	generatedRequest.SetSendAt(time.Date(2027, 1, 5, 16, 0, 0, 0, ict))
	if _, err := client.Notifications.Schedule(generatedRequest); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(*requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(*requests))
	}
	for _, request := range *requests {
		if request.Method != http.MethodPost || request.Path != "/push-notification" || request.Query != "" {
			t.Fatalf("unexpected request: %s %s?%s", request.Method, request.Path, request.Query)
		}
		if request.Authorization != "Bearer test-api-key" {
			t.Fatalf("unexpected authorization header: %q", request.Authorization)
		}
	}

	first := decodeBody(t, (*requests)[0].Body)
	if first["send_at"] != "2027-01-05T09:00:00Z" || first["title"] != "Weekly Report" || first["message"] != "Revenue is up 12% this week." {
		t.Fatalf("unexpected body: %s", (*requests)[0].Body)
	}
	if _, ok := first["send_in_seconds"]; ok {
		t.Fatalf("expected no send_in_seconds, got %s", (*requests)[0].Body)
	}

	second := decodeBody(t, (*requests)[1].Body)
	if second["send_in_seconds"] != float64(3600) {
		t.Fatalf("expected send_in_seconds 3600, got %s", (*requests)[1].Body)
	}
	if _, ok := second["send_at"]; ok {
		t.Fatalf("expected no send_at, got %s", (*requests)[1].Body)
	}

	third := decodeBody(t, (*requests)[2].Body)
	if third["send_at"] != "2027-01-05T09:00:00Z" {
		t.Fatalf("expected send_at in UTC for a generated request, got %s", (*requests)[2].Body)
	}
}

func TestLiveActivitiesScheduleStream(t *testing.T) {
	client, requests := newSchedulingTestClient(t)

	response, err := client.LiveActivities.ScheduleStream("weekly-report", LiveActivityStreamInput{
		ContentState: LiveActivityContentStateInput{
			Title:         "Weekly Report",
			Type:          LiveActivityTypeSegmentedProgress,
			NumberOfSteps: 3,
			CurrentStep:   1,
		},
		Channels:      []string{"ops"},
		SendInSeconds: 600,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertAccepted(t, response, "live_activity_stream_set")
	if key := response.StreamKey.Get(); key == nil || *key != "weekly-report" {
		t.Fatalf("expected stream key weekly-report, got %v", key)
	}

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}
	request := (*requests)[0]
	if request.Method != http.MethodPut || request.Path != "/live-activity/stream/weekly-report" {
		t.Fatalf("unexpected request: %s %s", request.Method, request.Path)
	}
	body := decodeBody(t, request.Body)
	if body["send_in_seconds"] != float64(600) {
		t.Fatalf("expected send_in_seconds 600, got %s", request.Body)
	}
	contentState, _ := body["content_state"].(map[string]any)
	if contentState["title"] != "Weekly Report" || contentState["current_step"] != float64(1) {
		t.Fatalf("unexpected content_state: %s", request.Body)
	}
	target, _ := body["target"].(map[string]any)
	if channels, _ := target["channels"].([]any); len(channels) != 1 || channels[0] != "ops" {
		t.Fatalf("expected target.channels [ops], got %s", request.Body)
	}
}

func TestLiveActivitiesScheduleEndStream(t *testing.T) {
	client, requests := newSchedulingTestClient(t)

	response, err := client.LiveActivities.ScheduleEndStream("weekly-report", LiveActivityStreamEndInput{
		SendAt: time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertAccepted(t, response, "live_activity_stream_end")

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}
	request := (*requests)[0]
	if request.Method != http.MethodDelete || request.Path != "/live-activity/stream/weekly-report" {
		t.Fatalf("unexpected request: %s %s", request.Method, request.Path)
	}
	if body := decodeBody(t, request.Body); len(body) != 1 || body["send_at"] != "2027-01-05T09:00:00Z" {
		t.Fatalf("unexpected body: %s", request.Body)
	}
}

func TestScheduleRejectsBothTimingFields(t *testing.T) {
	client, requests := newSchedulingTestClient(t)
	sendAt := time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC)

	_, err := client.Notifications.Schedule(PushNotificationInput{Title: "Weekly Report", SendAt: sendAt, SendInSeconds: 60})
	if !errors.Is(err, ErrScheduleTimingConflict) {
		t.Fatalf("expected ErrScheduleTimingConflict, got %v", err)
	}
	if err.Error() != "activitysmith: send either SendAt or SendInSeconds, not both" {
		t.Fatalf("unexpected message: %v", err)
	}

	generatedRequest := generated.PushNotificationRequest{Title: "Weekly Report"}
	generatedRequest.SetSendAt(sendAt)
	generatedRequest.SetSendInSeconds(60)
	if _, err := client.Notifications.Schedule(generatedRequest); !errors.Is(err, ErrScheduleTimingConflict) {
		t.Fatalf("expected ErrScheduleTimingConflict for a generated request, got %v", err)
	}

	_, err = client.LiveActivities.ScheduleStream("weekly-report", LiveActivityStreamInput{
		Title:         "Weekly Report",
		Type:          LiveActivityTypeProgress,
		SendAt:        sendAt,
		SendInSeconds: 60,
	})
	if !errors.Is(err, ErrScheduleTimingConflict) {
		t.Fatalf("expected ErrScheduleTimingConflict, got %v", err)
	}

	_, err = client.LiveActivities.ScheduleEndStream("weekly-report", LiveActivityStreamEndInput{SendAt: sendAt, SendInSeconds: 60})
	if !errors.Is(err, ErrScheduleTimingConflict) {
		t.Fatalf("expected ErrScheduleTimingConflict, got %v", err)
	}

	if len(*requests) != 0 {
		t.Fatalf("expected no API calls, got %d", len(*requests))
	}
}

func TestScheduleRequiresTiming(t *testing.T) {
	client, requests := newSchedulingTestClient(t)

	if _, err := client.Notifications.Schedule(PushNotificationInput{Title: "Weekly Report"}); !errors.Is(err, ErrScheduleTimingRequired) {
		t.Fatalf("expected ErrScheduleTimingRequired, got %v", err)
	}
	if _, err := client.LiveActivities.ScheduleStream("weekly-report", LiveActivityStreamInput{Title: "Weekly Report"}); !errors.Is(err, ErrScheduleTimingRequired) {
		t.Fatalf("expected ErrScheduleTimingRequired, got %v", err)
	}
	if _, err := client.LiveActivities.ScheduleEndStream("weekly-report", nil); !errors.Is(err, ErrScheduleTimingRequired) {
		t.Fatalf("expected ErrScheduleTimingRequired, got %v", err)
	}

	if len(*requests) != 0 {
		t.Fatalf("expected no API calls, got %d", len(*requests))
	}
}

func TestSendMethodsRejectTiming(t *testing.T) {
	client, requests := newSchedulingTestClient(t)
	sendAt := time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC)

	_, err := client.Notifications.Send(PushNotificationInput{Title: "Weekly Report", SendAt: sendAt})
	if !errors.Is(err, ErrScheduleTimingNeedsScheduleMethod) || !strings.Contains(err.Error(), "use Notifications.Schedule") {
		t.Fatalf("expected an error pointing to Notifications.Schedule, got %v", err)
	}

	generatedRequest := generated.PushNotificationRequest{Title: "Weekly Report"}
	generatedRequest.SetSendInSeconds(60)
	if _, err := client.Notifications.SendPushNotification(generatedRequest); !errors.Is(err, ErrScheduleTimingNeedsScheduleMethod) {
		t.Fatalf("expected ErrScheduleTimingNeedsScheduleMethod for the alias, got %v", err)
	}

	_, err = client.LiveActivities.Stream("weekly-report", LiveActivityStreamInput{Title: "Weekly Report", SendInSeconds: 60})
	if !errors.Is(err, ErrScheduleTimingNeedsScheduleMethod) || !strings.Contains(err.Error(), "use LiveActivities.ScheduleStream") {
		t.Fatalf("expected an error pointing to LiveActivities.ScheduleStream, got %v", err)
	}

	_, err = client.LiveActivities.EndStream("weekly-report", &LiveActivityStreamEndInput{SendAt: sendAt})
	if !errors.Is(err, ErrScheduleTimingNeedsScheduleMethod) || !strings.Contains(err.Error(), "use LiveActivities.ScheduleEndStream") {
		t.Fatalf("expected an error pointing to LiveActivities.ScheduleEndStream, got %v", err)
	}

	if len(*requests) != 0 {
		t.Fatalf("expected no API calls, got %d", len(*requests))
	}
}

func TestScheduleReturnsAPIErrors(t *testing.T) {
	client, _ := newSchedulingTestClient(t)

	response, err := client.Notifications.Schedule(PushNotificationInput{Title: "Bad Time", SendInSeconds: 60})
	if response != nil {
		t.Fatalf("expected no response, got %+v", response)
	}
	var apiErr *generated.GenericOpenAPIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected a GenericOpenAPIError, got %T %v", err, err)
	}
	if _, ok := apiErr.Model().(generated.BadRequestError); !ok {
		t.Fatalf("expected a BadRequestError model, got %T", apiErr.Model())
	}
}

func TestScheduledListGetCancel(t *testing.T) {
	client, requests := newSchedulingTestClient(t)

	list, err := client.Scheduled.List(ScheduledListInput{
		Status:    ScheduledStatusScheduled,
		Kind:      ScheduledKindPushNotification,
		StreamKey: "weekly-report",
		Limit:     1,
		Offset:    20,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(list.Scheduled) != 1 || list.Scheduled[0].ScheduleId != "sch_1" {
		t.Fatalf("unexpected list: %+v", list)
	}
	if list.Meta.Total != 21 || !list.Meta.HasMore || list.Meta.NextOffset.Get() == nil || *list.Meta.NextOffset.Get() != 1 {
		t.Fatalf("unexpected meta: %+v", list.Meta)
	}
	if list.ServerTime.IsZero() {
		t.Fatal("expected server_time")
	}

	if _, err := client.Scheduled.ListScheduledSends(ScheduledListInput{}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	detail, err := client.Scheduled.Get("sch_1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if detail.ScheduleId != "sch_1" || detail.Status != "scheduled" || detail.ServerTime.IsZero() {
		t.Fatalf("unexpected detail: %+v", detail)
	}

	cancelled, err := client.Scheduled.Cancel("sch_1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !cancelled.Success || cancelled.Status != "cancelled" {
		t.Fatalf("unexpected cancel response: %+v", cancelled)
	}

	_, err = client.Scheduled.CancelScheduledSend("sch_sent")
	var apiErr *generated.GenericOpenAPIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected a 409 error, got %v", err)
	}
	if conflict, ok := apiErr.Model().(generated.NotFoundError); !ok || !strings.Contains(conflict.Message, "already sent") {
		t.Fatalf("expected the 409 message, got %T %+v", apiErr.Model(), apiErr.Model())
	}

	if _, err := client.Scheduled.GetScheduledSend("sch_1"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want := []struct{ method, path, query string }{
		{http.MethodGet, "/scheduled", "kind=push_notification&limit=1&offset=20&status=scheduled&stream_key=weekly-report"},
		{http.MethodGet, "/scheduled", ""},
		{http.MethodGet, "/scheduled/sch_1", ""},
		{http.MethodDelete, "/scheduled/sch_1", ""},
		{http.MethodDelete, "/scheduled/sch_sent", ""},
		{http.MethodGet, "/scheduled/sch_1", ""},
	}
	if len(*requests) != len(want) {
		t.Fatalf("expected %d requests, got %d", len(want), len(*requests))
	}
	for i, w := range want {
		got := (*requests)[i]
		if got.Method != w.method || got.Path != w.path || got.Query != w.query {
			t.Fatalf("request %d: expected %s %s?%s, got %s %s?%s", i, w.method, w.path, w.query, got.Method, got.Path, got.Query)
		}
		if got.Body != "" {
			t.Fatalf("request %d: expected no body, got %s", i, got.Body)
		}
	}
}

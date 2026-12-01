package activitysmith

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ActivitySmithHQ/activitysmith-go/generated"
)

type capturedRequest struct {
	Method        string
	Path          string
	Query         string
	Authorization string
	SDK           string
	Body          string
}

func newAPITestServer(t *testing.T) (*httptest.Server, *[]capturedRequest) {
	t.Helper()

	requests := []capturedRequest{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}
		defer r.Body.Close()

		requests = append(requests, capturedRequest{
			Method:        r.Method,
			Path:          r.URL.Path,
			Query:         r.URL.RawQuery,
			Authorization: r.Header.Get("Authorization"),
			SDK:           r.Header.Get("X-ActivitySmith-SDK"),
			Body:          string(body),
		})

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/push-notification":
			// Mirror the production response, including fields older specs omitted.
			_, _ = w.Write([]byte(`{"success":true,"notification_id":"pn-1","devices_targeted":1,"devices_notified":1,"devices_deactivated":0,"devices_unregistered":0,"users_notified":1,"effective_channel_slugs":null,"tags":[],"timestamp":"2026-02-07T00:00:00Z"}`))
		case "/push-notification/pn-1":
			_, _ = w.Write([]byte(`{"success":true,"notification_id":"pn-1","devices_notified":1,"users_notified":1,"effective_channel_slugs":null,"future_field":true,"timestamp":"2026-02-07T00:00:00Z"}`))
		case "/push-notification/pn-1/dismiss":
			if r.Method != http.MethodPost {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"notification_id":"pn-1","dismissed_at":"2026-02-07T00:05:00Z","future_field":true}`))
		case "/account/devices":
			if r.Method != http.MethodGet {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(`{"devices":[{"user_email":"owner@example.com","device_id":"dev-1","device_type":"ios","is_active":true,"token_status":{"push_notifications":true},"app_version":"1.17.0","device_name":"iPhone","system_name":"iOS","system_version":"27.0","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-02-07T00:00:00Z","future_field":1}],"meta":{"total":1,"limit":100,"offset":0,"has_more":false,"next_offset":null,"include_inactive":false}}`))
		case "/live-activity/start":
			_, _ = w.Write([]byte(`{"success":true,"activity_id":"act-1","devices_notified":1,"timestamp":"2026-02-07T00:00:00Z"}`))
		case "/live-activity/update":
			_, _ = w.Write([]byte(`{"success":true,"activity_id":"act-1","devices_notified":1,"timestamp":"2026-02-07T00:00:00Z"}`))
		case "/live-activity/end":
			_, _ = w.Write([]byte(`{"success":true,"activity_id":"act-1","devices_notified":1,"timestamp":"2026-02-07T00:00:00Z"}`))
		case "/live-activity/stream/prod-web-1":
			if r.Method == http.MethodPut {
				_, _ = w.Write([]byte(`{"success":true,"operation":"started","stream_key":"prod-web-1","activity_id":"act-1","timestamp":"2026-02-07T00:00:00Z"}`))
			} else if r.Method == http.MethodDelete {
				_, _ = w.Write([]byte(`{"success":true,"operation":"ended","stream_key":"prod-web-1","activity_id":"act-1","timestamp":"2026-02-07T00:00:00Z"}`))
			} else {
				http.NotFound(w, r)
			}
		case "/live-activity/stream/nightly-database-backup":
			if r.Method == http.MethodPut {
				_, _ = w.Write([]byte(`{"success":true,"operation":"started","stream_key":"nightly-database-backup","activity_id":"act-2","timestamp":"2026-02-07T00:00:00Z"}`))
			} else {
				http.NotFound(w, r)
			}
		case "/metrics/deploy.success_rate/value":
			_, _ = w.Write([]byte(`{"success":true}`))
		case "/metrics/prod.status/value":
			_, _ = w.Write([]byte(`{"success":true}`))
		case "/metrics/mrr", "/metrics/deploy.success_rate":
			if r.Method != http.MethodPut {
				http.NotFound(w, r)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"metric":{"public_id":"m-1","key":"mrr","label":"MRR","format":"currency","currency_code":"USD","unit":null,"unit_spacing":"none","latest_value":null,"latest_value_at":null,"created_at":"2026-10-26T09:00:00Z","updated_at":"2026-10-26T09:00:00Z"}}`))
		case "/badge":
			_, _ = w.Write([]byte(`{"success":true,"badge":3,"devices_updated":1,"devices_notified":1,"users_updated":1,"effective_channel_slugs":["sales","customer-success"],"timestamp":"2026-02-07T00:00:00Z"}`))
		default:
			http.NotFound(w, r)
		}
	})

	server := httptest.NewServer(handler)
	return server, &requests
}

func activityMetricNumber(value float32) generated.ActivityMetricValue {
	return generated.Float32AsActivityMetricValue(&value)
}

func TestNotificationsShortAndLegacyMethods(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	payload := generated.PushNotificationRequest{Title: "Build Failed"}
	if _, err := client.Notifications.Send(payload); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if _, err := client.Notifications.SendPushNotification(payload); err != nil {
		t.Fatalf("SendPushNotification returned error: %v", err)
	}

	if len(*requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*requests))
	}

	for i, req := range *requests {
		if req.Path != "/push-notification" {
			t.Fatalf("request %d path mismatch: %s", i, req.Path)
		}
		if req.Authorization != "Bearer test-api-key" {
			t.Fatalf("request %d auth mismatch: %s", i, req.Authorization)
		}
		if req.SDK != "go-v"+Version {
			t.Fatalf("request %d sdk header mismatch: %s", i, req.SDK)
		}
		if !strings.Contains(req.Body, `"title":"Build Failed"`) {
			t.Fatalf("request %d body missing title: %s", i, req.Body)
		}
	}
}

func TestNotificationsReplace(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	sent, err := client.Notifications.Send(PushNotificationInput{Title: "Agent needs input"})
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if sent.GetNotificationId() != "pn-1" || sent.GetDevicesTargeted() != 1 {
		t.Fatalf("unexpected send response: %+v", sent)
	}

	replaced, err := client.Notifications.Replace(sent.GetNotificationId(), PushNotificationReplaceInput{
		Title:    "Answered from desk",
		Metadata: map[string]any{"attempts": 0},
		Tags:     []string{},
	})
	if err != nil {
		t.Fatalf("Replace returned error: %v", err)
	}
	if replaced.GetNotificationId() != "pn-1" {
		t.Fatalf("unexpected replace response: %+v", replaced)
	}
	if _, err := client.Notifications.ReplacePushNotification("pn-1", generated.PushNotificationReplaceRequest{Title: "Again"}); err != nil {
		t.Fatalf("ReplacePushNotification returned error: %v", err)
	}

	last := (*requests)[1]
	if last.Path != "/push-notification/pn-1" {
		t.Fatalf("replace path mismatch: %s", last.Path)
	}
	for _, want := range []string{`"title":"Answered from desk"`, `"metadata":{"attempts":0}`, `"tags":[]`} {
		if !strings.Contains(last.Body, want) {
			t.Fatalf("replace body missing %s: %s", want, last.Body)
		}
	}

	_, err = client.Notifications.Replace("pn-1", PushNotificationReplaceInput{
		Title:   "Done",
		Media:   "https://cdn.activitysmith.com/voice_over.mp3",
		Actions: []PushNotificationAction{{Title: "Open", Type: "open_url", Url: "https://example.com"}},
	})
	if err != ErrPushNotificationMediaActionsConflict {
		t.Fatalf("expected media/actions conflict, got %v", err)
	}
}

func TestNotificationsDismiss(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	dismissed, err := client.Notifications.Dismiss("pn-1")
	if err != nil {
		t.Fatalf("Dismiss returned error: %v", err)
	}
	if !dismissed.GetSuccess() || dismissed.GetNotificationId() != "pn-1" {
		t.Fatalf("unexpected dismiss response: %+v", dismissed)
	}
	if !dismissed.GetDismissedAt().Equal(time.Date(2026, 2, 7, 0, 5, 0, 0, time.UTC)) {
		t.Fatalf("unexpected dismissed_at: %v", dismissed.GetDismissedAt())
	}
	if _, err := client.Notifications.DismissPushNotification("pn-1"); err != nil {
		t.Fatalf("DismissPushNotification returned error: %v", err)
	}

	if len(*requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*requests))
	}
	for i, req := range *requests {
		if req.Method != http.MethodPost || req.Path != "/push-notification/pn-1/dismiss" {
			t.Fatalf("request %d mismatch: %s %s", i, req.Method, req.Path)
		}
		if req.Authorization != "Bearer test-api-key" {
			t.Fatalf("request %d auth mismatch: %s", i, req.Authorization)
		}
		if strings.TrimSpace(req.Body) != "" {
			t.Fatalf("request %d expected empty body, got %q", i, req.Body)
		}
	}
}

func TestDevicesList(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	result, err := client.Devices.List(DeviceListInput{})
	if err != nil {
		t.Fatalf("Devices.List returned error: %v", err)
	}
	devices := result.GetDevices()
	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}
	if devices[0].GetDeviceName() != "iPhone" || devices[0].GetSystemName() != "iOS" || !devices[0].GetIsActive() {
		t.Fatalf("unexpected device: %+v", devices[0])
	}
	meta := result.GetMeta()
	if meta.GetTotal() != 1 || meta.GetHasMore() {
		t.Fatalf("unexpected meta: %+v", meta)
	}

	if _, err := client.Devices.List(DeviceListInput{IncludeInactive: true, Limit: 10}); err != nil {
		t.Fatalf("Devices.List with filters returned error: %v", err)
	}
	if _, err := client.Devices.ListAccountDevices(DeviceListInput{Offset: 5}); err != nil {
		t.Fatalf("ListAccountDevices returned error: %v", err)
	}

	if len(*requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(*requests))
	}
	for i, req := range *requests {
		if req.Method != http.MethodGet || req.Path != "/account/devices" {
			t.Fatalf("request %d mismatch: %s %s", i, req.Method, req.Path)
		}
	}
	if q := (*requests)[0].Query; q != "" {
		t.Fatalf("expected no query, got %q", q)
	}
	filtered, err := url.ParseQuery((*requests)[1].Query)
	if err != nil {
		t.Fatalf("failed to parse query: %v", err)
	}
	if filtered.Get("include_inactive") != "true" || filtered.Get("limit") != "10" || filtered.Has("offset") || len(filtered) != 2 {
		t.Fatalf("unexpected filtered query: %q", (*requests)[1].Query)
	}
	if q := (*requests)[2].Query; q != "offset=5" {
		t.Fatalf("unexpected offset query: %q", q)
	}
}

func TestBadgeCountClearsAndTargetsChannels(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	response, err := client.BadgeCount(3, "sales", "customer-success")
	if err != nil {
		t.Fatalf("BadgeCount returned error: %v", err)
	}
	if response.Badge != 3 {
		t.Fatalf("badge mismatch: got=%d want=3", response.Badge)
	}

	if _, err := client.BadgeCount(0); err != nil {
		t.Fatalf("BadgeCount clear returned error: %v", err)
	}

	if len(*requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*requests))
	}
	if (*requests)[0].Path != "/badge" || (*requests)[1].Path != "/badge" {
		t.Fatalf("badge request path mismatch: %#v", *requests)
	}
	if !strings.Contains((*requests)[0].Body, `"badge":3`) ||
		!strings.Contains((*requests)[0].Body, `"channels":["sales","customer-success"]`) {
		t.Fatalf("targeted badge body mismatch: %s", (*requests)[0].Body)
	}
	if !strings.Contains((*requests)[1].Body, `"badge":0`) {
		t.Fatalf("clear badge body mismatch: %s", (*requests)[1].Body)
	}
}

func TestLiveActivitiesShortAndLegacyMethods(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	startState := generated.NewContentStateStart("Deploy", "segmented_progress")
	startState.SetNumberOfSteps(4)
	startState.SetCurrentStep(1)
	startPayload := generated.LiveActivityStartRequest{
		ContentState: *startState,
	}
	updateState := generated.NewContentStateUpdate("Deploy")
	updateState.SetCurrentStep(2)
	updatePayload := generated.LiveActivityUpdateRequest{
		ActivityId:   "act-1",
		ContentState: *updateState,
	}
	endState := generated.NewContentStateEnd("Deploy")
	endState.SetCurrentStep(4)
	endPayload := generated.LiveActivityEndRequest{
		ActivityId:   "act-1",
		ContentState: *endState,
	}

	if _, err := client.LiveActivities.Start(startPayload); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if _, err := client.LiveActivities.Update(updatePayload); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if _, err := client.LiveActivities.End(endPayload); err != nil {
		t.Fatalf("End returned error: %v", err)
	}
	if _, err := client.LiveActivities.StartLiveActivity(startPayload); err != nil {
		t.Fatalf("StartLiveActivity returned error: %v", err)
	}
	if _, err := client.LiveActivities.UpdateLiveActivity(updatePayload); err != nil {
		t.Fatalf("UpdateLiveActivity returned error: %v", err)
	}
	if _, err := client.LiveActivities.EndLiveActivity(endPayload); err != nil {
		t.Fatalf("EndLiveActivity returned error: %v", err)
	}

	if len(*requests) != 6 {
		t.Fatalf("expected 6 requests, got %d", len(*requests))
	}

	gotPaths := []string{}
	for _, req := range *requests {
		gotPaths = append(gotPaths, req.Path)
		if req.Authorization != "Bearer test-api-key" {
			t.Fatalf("auth mismatch: %s", req.Authorization)
		}
		if req.SDK != "go-v"+Version {
			t.Fatalf("sdk header mismatch: %s", req.SDK)
		}
	}

	wantPaths := []string{
		"/live-activity/start",
		"/live-activity/update",
		"/live-activity/end",
		"/live-activity/start",
		"/live-activity/update",
		"/live-activity/end",
	}

	gotJSON, _ := json.Marshal(gotPaths)
	wantJSON, _ := json.Marshal(wantPaths)
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("path order mismatch: got=%s want=%s", gotJSON, wantJSON)
	}
}

func TestLiveActivitiesStreamShortAndLegacyMethods(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	streamInput := LiveActivityStreamInput{
		Title:    "Server Health",
		Subtitle: "prod-web-1",
		Type:     "metrics",
		Metrics: []generated.ActivityMetric{
			{Label: "CPU", Value: activityMetricNumber(9), Unit: generated.PtrString("%")},
			{Label: "MEM", Value: activityMetricNumber(45), Unit: generated.PtrString("%")},
		},
		Channels: []string{"ops"},
	}
	endInput := LiveActivityStreamEndInput{
		Title:    "Server Health",
		Subtitle: "prod-web-1",
		Type:     "metrics",
		Metrics: []generated.ActivityMetric{
			{Label: "CPU", Value: activityMetricNumber(7), Unit: generated.PtrString("%")},
			{Label: "MEM", Value: activityMetricNumber(38), Unit: generated.PtrString("%")},
		},
	}

	if _, err := client.LiveActivities.Stream("prod-web-1", streamInput); err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}
	if _, err := client.LiveActivities.ReconcileLiveActivityStream("prod-web-1", streamInput.toGenerated()); err != nil {
		t.Fatalf("ReconcileLiveActivityStream returned error: %v", err)
	}
	if _, err := client.LiveActivities.EndStream("prod-web-1", endInput); err != nil {
		t.Fatalf("EndStream returned error: %v", err)
	}
	if _, err := client.LiveActivities.EndLiveActivityStream("prod-web-1", endInput.toGenerated()); err != nil {
		t.Fatalf("EndLiveActivityStream returned error: %v", err)
	}

	if len(*requests) != 4 {
		t.Fatalf("expected 4 requests, got %d", len(*requests))
	}

	wantPaths := []string{
		"/live-activity/stream/prod-web-1",
		"/live-activity/stream/prod-web-1",
		"/live-activity/stream/prod-web-1",
		"/live-activity/stream/prod-web-1",
	}

	gotPaths := make([]string, 0, len(*requests))
	for _, req := range *requests {
		gotPaths = append(gotPaths, req.Path)
		if req.Authorization != "Bearer test-api-key" {
			t.Fatalf("auth mismatch: %s", req.Authorization)
		}
		if req.SDK != "go-v"+Version {
			t.Fatalf("sdk header mismatch: %s", req.SDK)
		}
	}

	gotJSON, _ := json.Marshal(gotPaths)
	wantJSON, _ := json.Marshal(wantPaths)
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("path order mismatch: got=%s want=%s", gotJSON, wantJSON)
	}
	if !strings.Contains((*requests)[0].Body, `"target":{"channels":["ops"]}`) {
		t.Fatalf("stream body missing target channels: %s", (*requests)[0].Body)
	}
}

func TestMetricsShortAndLegacyMethods(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	timestamp, err := time.Parse(time.RFC3339, "2026-05-03T12:30:00Z")
	if err != nil {
		t.Fatalf("failed to parse timestamp: %v", err)
	}

	if _, err := client.Metrics.Update("deploy.success_rate", MetricValueInput{
		Value:     99.9,
		Timestamp: &timestamp,
	}); err != nil {
		t.Fatalf("Metrics.Update returned error: %v", err)
	}

	if _, err := client.Metrics.Update("prod.status", "healthy"); err != nil {
		t.Fatalf("Metrics.Update string returned error: %v", err)
	}

	value := float32(42)
	request := *generated.NewMetricValueUpdateRequest(
		generated.Float32AsMetricValueUpdateRequestValue(&value),
	)
	if _, err := client.Metrics.UpdateMetricValue("deploy.success_rate", request); err != nil {
		t.Fatalf("UpdateMetricValue returned error: %v", err)
	}

	if len(*requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(*requests))
	}

	wantPaths := []string{
		"/metrics/deploy.success_rate/value",
		"/metrics/prod.status/value",
		"/metrics/deploy.success_rate/value",
	}
	for i, req := range *requests {
		if req.Path != wantPaths[i] {
			t.Fatalf("request %d path mismatch: got=%s want=%s", i, req.Path, wantPaths[i])
		}
		if req.Authorization != "Bearer test-api-key" {
			t.Fatalf("request %d auth mismatch: %s", i, req.Authorization)
		}
		if req.SDK != "go-v"+Version {
			t.Fatalf("request %d sdk header mismatch: %s", i, req.SDK)
		}
	}

	if !strings.Contains((*requests)[0].Body, `"value":99.9`) ||
		!strings.Contains((*requests)[0].Body, `"timestamp":"2026-05-03T12:30:00Z"`) {
		t.Fatalf("metric numeric body mismatch: %s", (*requests)[0].Body)
	}
	if !strings.Contains((*requests)[1].Body, `"value":"healthy"`) {
		t.Fatalf("metric string body mismatch: %s", (*requests)[1].Body)
	}
}

func TestMetricsCreate(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	response, err := client.Metrics.Create("mrr", MetricInput{
		Label:        "MRR",
		Format:       "currency",
		CurrencyCode: "USD",
	})
	if err != nil {
		t.Fatalf("Metrics.Create returned error: %v", err)
	}
	if response.Metric.Key != "mrr" || response.Metric.CurrencyCode.Get() == nil || *response.Metric.CurrencyCode.Get() != "USD" {
		t.Fatalf("unexpected metric response: %+v", response.Metric)
	}
	if response.Metric.Unit.Get() != nil || response.Metric.LatestValue != nil {
		t.Fatalf("expected null unit and latest value: %+v", response.Metric)
	}

	if _, err := client.Metrics.Create("deploy.success_rate", MetricInput{}); err != nil {
		t.Fatalf("Metrics.Create with defaults returned error: %v", err)
	}

	if len(*requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*requests))
	}
	if (*requests)[0].Method != http.MethodPut || (*requests)[0].Path != "/metrics/mrr" {
		t.Fatalf("unexpected request: %s %s", (*requests)[0].Method, (*requests)[0].Path)
	}
	if strings.TrimSpace((*requests)[0].Body) != `{"currency_code":"USD","format":"currency","label":"MRR"}` {
		t.Fatalf("metric definition body mismatch: %s", (*requests)[0].Body)
	}
	if body := strings.TrimSpace((*requests)[1].Body); body != "{}" {
		t.Fatalf("expected empty definition body, got %q", body)
	}
}

func TestDXInputsIncludeOptionalFields(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	pushInput := PushNotificationInput{
		Title:       "Deploy",
		Message:     "Build complete",
		Subtitle:    "production",
		Media:       "https://cdn.example.com/output/homepage.png",
		Redirection: "https://github.com/acme/web/pull/482",
		Channels:    []string{"devs", "ops"},
	}
	if _, err := client.Notifications.Send(pushInput); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	startInput := LiveActivityStartInput{
		Title:         "Deploy",
		Subtitle:      "start",
		NumberOfSteps: 4,
		CurrentStep:   1,
		Type:          "segmented_progress",
		Color:         "yellow",
		Action: &LiveActivityActionInput{
			Title: "Open Workflow",
			Type:  "open_url",
			URL:   "https://github.com/acme/payments-api/actions/runs/1234567890",
		},
		SecondaryAction: &LiveActivityActionInput{
			Title: "Deny",
			Type:  "webhook",
			URL:   "https://ops.example.com/hooks/deploy/deny",
		},
		Channels: []string{"devs", "ops"},
	}
	if _, err := client.LiveActivities.Start(startInput); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	updateInput := LiveActivityUpdateInput{
		ActivityID:    "act-1",
		Title:         "Deploy",
		Subtitle:      "testing",
		CurrentStep:   2,
		NumberOfSteps: 4,
		Action: &LiveActivityActionInput{
			Title:  "Pause Reindex",
			Type:   "webhook",
			URL:    "https://ops.example.com/hooks/search/reindex/pause",
			Method: "POST",
			Body: map[string]interface{}{
				"job_id": "reindex-2026-03-19",
			},
		},
		SecondaryAction: &LiveActivityActionInput{
			Title: "Open Runbook",
			Type:  "open_url",
			URL:   "https://ops.example.com/runbooks/search-reindex",
		},
	}
	if _, err := client.LiveActivities.Update(updateInput); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}

	endInput := LiveActivityEndInput{
		ActivityID:         "act-1",
		Title:              "Deploy",
		Subtitle:           "done",
		CurrentStep:        4,
		AutoDismissMinutes: 3,
		Action: &LiveActivityActionInput{
			Title: "Open Workflow",
			Type:  "open_url",
			URL:   "https://github.com/acme/payments-api/actions/runs/1234567890",
		},
		SecondaryAction: &LiveActivityActionInput{
			Title: "Archive",
			Type:  "webhook",
			URL:   "https://ops.example.com/hooks/deploy/archive",
		},
	}
	if _, err := client.LiveActivities.End(endInput); err != nil {
		t.Fatalf("End returned error: %v", err)
	}

	if len(*requests) != 4 {
		t.Fatalf("expected 4 requests, got %d", len(*requests))
	}

	bodies := make([]string, 0, len(*requests))
	for _, req := range *requests {
		bodies = append(bodies, req.Body)
	}

	if !strings.Contains(bodies[0], `"message":"Build complete"`) {
		t.Fatalf("push body missing message: %s", bodies[0])
	}
	if !strings.Contains(bodies[0], `"subtitle":"production"`) {
		t.Fatalf("push body missing subtitle: %s", bodies[0])
	}
	if !strings.Contains(bodies[0], `"media":"https://cdn.example.com/output/homepage.png"`) {
		t.Fatalf("push body missing media: %s", bodies[0])
	}
	if !strings.Contains(bodies[0], `"redirection":"https://github.com/acme/web/pull/482"`) {
		t.Fatalf("push body missing redirection: %s", bodies[0])
	}
	if !strings.Contains(bodies[0], `"channels":["devs","ops"]`) {
		t.Fatalf("push body missing target channels: %s", bodies[0])
	}

	if !strings.Contains(bodies[1], `"subtitle":"start"`) {
		t.Fatalf("start body missing subtitle: %s", bodies[1])
	}
	if !strings.Contains(bodies[1], `"color":"yellow"`) {
		t.Fatalf("start body missing color: %s", bodies[1])
	}
	if !strings.Contains(bodies[1], `"action":{"title":"Open Workflow","type":"open_url","url":"https://github.com/acme/payments-api/actions/runs/1234567890"}`) {
		t.Fatalf("start body missing action: %s", bodies[1])
	}
	if !strings.Contains(bodies[1], `"secondary_action":{"title":"Deny","type":"webhook","url":"https://ops.example.com/hooks/deploy/deny"}`) {
		t.Fatalf("start body missing secondary action: %s", bodies[1])
	}
	if !strings.Contains(bodies[1], `"channels":["devs","ops"]`) {
		t.Fatalf("start body missing target channels: %s", bodies[1])
	}

	if !strings.Contains(bodies[2], `"subtitle":"testing"`) {
		t.Fatalf("update body missing subtitle: %s", bodies[2])
	}
	if !strings.Contains(bodies[2], `"number_of_steps":4`) {
		t.Fatalf("update body missing number_of_steps: %s", bodies[2])
	}
	if !strings.Contains(bodies[2], `"title":"Pause Reindex"`) ||
		!strings.Contains(bodies[2], `"type":"webhook"`) ||
		!strings.Contains(bodies[2], `"url":"https://ops.example.com/hooks/search/reindex/pause"`) ||
		!strings.Contains(bodies[2], `"method":"POST"`) ||
		!strings.Contains(bodies[2], `"job_id":"reindex-2026-03-19"`) {
		t.Fatalf("update body missing action: %s", bodies[2])
	}
	if !strings.Contains(bodies[2], `"secondary_action":{"title":"Open Runbook","type":"open_url","url":"https://ops.example.com/runbooks/search-reindex"}`) {
		t.Fatalf("update body missing secondary action: %s", bodies[2])
	}

	if !strings.Contains(bodies[3], `"subtitle":"done"`) {
		t.Fatalf("end body missing subtitle: %s", bodies[3])
	}
	if !strings.Contains(bodies[3], `"auto_dismiss_minutes":3`) {
		t.Fatalf("end body missing auto_dismiss_minutes: %s", bodies[3])
	}
	if !strings.Contains(bodies[3], `"action":{"title":"Open Workflow","type":"open_url","url":"https://github.com/acme/payments-api/actions/runs/1234567890"}`) {
		t.Fatalf("end body missing action: %s", bodies[3])
	}
	if !strings.Contains(bodies[3], `"secondary_action":{"title":"Archive","type":"webhook","url":"https://ops.example.com/hooks/deploy/archive"}`) {
		t.Fatalf("end body missing secondary action: %s", bodies[3])
	}
}

func TestDXInputsIncludeTags(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	if _, err := client.Notifications.Send(PushNotificationInput{
		Title: "Build Failed",
		Tags:  []string{"user:382", "environment:production"},
	}); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	if _, err := client.LiveActivities.Start(LiveActivityStartInput{
		Title:         "Deploy",
		Type:          "segmented_progress",
		NumberOfSteps: 4,
		CurrentStep:   1,
		Tags:          []string{"user:382", "deployment"},
	}); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	if _, err := client.LiveActivities.Stream("prod-web-1", LiveActivityStreamInput{
		Title:      "Deploy",
		Type:       "progress",
		Percentage: 42,
		Tags:       []string{"user:382", "environment:production"},
	}); err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}

	if len(*requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(*requests))
	}
	for index, request := range *requests {
		if !strings.Contains(request.Body, `"tags":["user:382"`) {
			t.Fatalf("request %d body missing tags: %s", index, request.Body)
		}
	}
}

func TestActionOpenURLsAllowShortcutsScheme(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	pushAction := PushAction("Chat", "open_url", "shortcuts://run-shortcut?name=JARVIS")
	if _, err := client.Notifications.Send(PushNotificationInput{
		Title:   "Build Failed",
		Actions: []PushNotificationAction{pushAction},
	}); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	if _, err := client.LiveActivities.Start(LiveActivityStartInput{
		Title: "Deploy",
		Type:  "progress",
		Action: &LiveActivityActionInput{
			Title: "Chat",
			Type:  "open_url",
			URL:   "shortcuts://run-shortcut?name=JARVIS",
		},
	}); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	if len(*requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*requests))
	}
	for i, req := range *requests {
		if !strings.Contains(req.Body, `"url":"shortcuts://run-shortcut?name=JARVIS"`) {
			t.Fatalf("request %d body missing shortcuts action url: %s", i, req.Body)
		}
	}
}

func TestPushRedirectionAllowsShortcutsScheme(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	if _, err := client.Notifications.Send(PushNotificationInput{
		Title:       "Task finished",
		Redirection: "shortcuts://run-shortcut?name=Jarvis",
	}); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}
	if !strings.Contains((*requests)[0].Body, `"redirection":"shortcuts://run-shortcut?name=Jarvis"`) {
		t.Fatalf("push body missing shortcuts redirection: %s", (*requests)[0].Body)
	}
}

func TestEndInputCanExplicitlySendZeroAutoDismissMinutes(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	endInput := LiveActivityEndInput{
		ActivityID:  "act-1",
		Title:       "Deploy",
		CurrentStep: 4,
	}.WithAutoDismissMinutes(0)

	if _, err := client.LiveActivities.End(endInput); err != nil {
		t.Fatalf("End returned error: %v", err)
	}

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}

	body := (*requests)[0].Body
	if !strings.Contains(body, `"auto_dismiss_minutes":0`) {
		t.Fatalf("end body missing explicit zero auto_dismiss_minutes: %s", body)
	}
}

func TestSegmentedProgressInputsCanExplicitlySendZeroCurrentStep(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	startInput := LiveActivityStartInput{
		Title:         "Deploy",
		Type:          "segmented_progress",
		NumberOfSteps: 4,
	}.WithCurrentStep(0)
	updateInput := LiveActivityUpdateInput{
		ActivityID:    "act-1",
		Title:         "Deploy",
		Type:          "segmented_progress",
		NumberOfSteps: 4,
	}.WithCurrentStep(0)
	endInput := LiveActivityEndInput{
		ActivityID:    "act-1",
		Title:         "Deploy",
		Type:          "segmented_progress",
		NumberOfSteps: 4,
	}.WithCurrentStep(0)
	secondaryAction := LiveActivityActionInput{
		Title: "Open Runbook",
		Type:  "open_url",
		URL:   "https://ops.example.com/runbooks/deploy",
	}
	streamInput := LiveActivityStreamInput{
		Title:           "Deploy",
		Type:            "segmented_progress",
		NumberOfSteps:   4,
		SecondaryAction: &secondaryAction,
	}.WithCurrentStep(0)
	streamEndInput := LiveActivityStreamEndInput{
		Title:         "Deploy",
		Type:          "segmented_progress",
		NumberOfSteps: 4,
	}.WithCurrentStep(0).WithSecondaryAction(secondaryAction)

	if _, err := client.LiveActivities.Start(startInput); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if _, err := client.LiveActivities.Update(updateInput); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if _, err := client.LiveActivities.End(endInput); err != nil {
		t.Fatalf("End returned error: %v", err)
	}
	if _, err := client.LiveActivities.Stream("prod-web-1", streamInput); err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}
	if _, err := client.LiveActivities.EndStream("prod-web-1", streamEndInput); err != nil {
		t.Fatalf("EndStream returned error: %v", err)
	}

	if len(*requests) != 5 {
		t.Fatalf("expected 5 requests, got %d", len(*requests))
	}
	for i, req := range *requests {
		if !strings.Contains(req.Body, `"current_step":0`) {
			t.Fatalf("request %d body missing explicit zero current_step: %s", i, req.Body)
		}
	}
	if !strings.Contains((*requests)[3].Body, `"secondary_action":{"title":"Open Runbook","type":"open_url","url":"https://ops.example.com/runbooks/deploy"}`) {
		t.Fatalf("stream body missing secondary action: %s", (*requests)[3].Body)
	}
	if !strings.Contains((*requests)[4].Body, `"secondary_action":{"title":"Open Runbook","type":"open_url","url":"https://ops.example.com/runbooks/deploy"}`) {
		t.Fatalf("stream end body missing secondary action: %s", (*requests)[4].Body)
	}
}

func TestProgressInputsSerializeProgressFieldsWithoutSegmentedFields(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	startInput := LiveActivityStartInput{
		Title:    "Render export",
		Subtitle: "encoding frames",
		Type:     "progress",
		Color:    "purple",
	}.WithPercentage(67)

	updateInput := LiveActivityUpdateInput{
		ActivityID: "act-1",
		Title:      "Render export",
		Type:       "progress",
	}.WithValue(241).WithUpperLimit(360)

	endInput := LiveActivityEndInput{
		ActivityID: "act-1",
		Title:      "Render export",
		Type:       "progress",
	}.WithPercentage(100).WithAutoDismissMinutes(0)

	if _, err := client.LiveActivities.Start(startInput); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if _, err := client.LiveActivities.Update(updateInput); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if _, err := client.LiveActivities.End(endInput); err != nil {
		t.Fatalf("End returned error: %v", err)
	}

	if len(*requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(*requests))
	}

	startBody := (*requests)[0].Body
	if !strings.Contains(startBody, `"type":"progress"`) {
		t.Fatalf("start body missing progress type: %s", startBody)
	}
	if !strings.Contains(startBody, `"percentage":67`) {
		t.Fatalf("start body missing percentage: %s", startBody)
	}
	if strings.Contains(startBody, `"current_step"`) || strings.Contains(startBody, `"number_of_steps"`) {
		t.Fatalf("start body should not include segmented fields: %s", startBody)
	}

	updateBody := (*requests)[1].Body
	if !strings.Contains(updateBody, `"value":241`) || !strings.Contains(updateBody, `"upper_limit":360`) {
		t.Fatalf("update body missing progress value fields: %s", updateBody)
	}
	if strings.Contains(updateBody, `"current_step"`) || strings.Contains(updateBody, `"number_of_steps"`) {
		t.Fatalf("update body should not include segmented fields: %s", updateBody)
	}

	endBody := (*requests)[2].Body
	if !strings.Contains(endBody, `"percentage":100`) {
		t.Fatalf("end body missing percentage: %s", endBody)
	}
	if !strings.Contains(endBody, `"auto_dismiss_minutes":0`) {
		t.Fatalf("end body missing explicit zero auto_dismiss_minutes: %s", endBody)
	}
	if strings.Contains(endBody, `"current_step"`) || strings.Contains(endBody, `"number_of_steps"`) {
		t.Fatalf("end body should not include segmented fields: %s", endBody)
	}
}

func TestTimerInputsSerializeTimerFields(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	startInput := LiveActivityStartInput{
		Title:    "Benchmark Run",
		Subtitle: "sampling performance",
		Type:     LiveActivityTypeTimer,
		Color:    "cyan",
	}.WithDurationSeconds(300).WithCountsDown(true)

	updateInput := LiveActivityUpdateInput{
		ActivityID: "act-1",
		Title:      "Benchmark Run",
		Type:       LiveActivityTypeTimer,
		Subtitle:   "complete",
		Color:      "cyan",
	}

	if _, err := client.LiveActivities.Start(startInput); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if _, err := client.LiveActivities.Update(updateInput); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}

	if len(*requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*requests))
	}

	startBody := (*requests)[0].Body
	if !strings.Contains(startBody, `"type":"timer"`) {
		t.Fatalf("start body missing timer type: %s", startBody)
	}
	if !strings.Contains(startBody, `"duration_seconds":300`) {
		t.Fatalf("start body missing duration_seconds: %s", startBody)
	}
	if !strings.Contains(startBody, `"counts_down":true`) {
		t.Fatalf("start body missing counts_down: %s", startBody)
	}

	updateBody := (*requests)[1].Body
	if !strings.Contains(updateBody, `"type":"timer"`) {
		t.Fatalf("update body missing timer type: %s", updateBody)
	}
	if !strings.Contains(updateBody, `"subtitle":"complete"`) {
		t.Fatalf("update body missing subtitle: %s", updateBody)
	}
	if !strings.Contains(updateBody, `"color":"cyan"`) {
		t.Fatalf("update body missing color: %s", updateBody)
	}
	if strings.Contains(updateBody, `"duration_seconds"`) {
		t.Fatalf("update body should preserve timer window when duration_seconds is omitted: %s", updateBody)
	}
}

func TestStatsInputsSerializeMetricValuesAndColors(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	revenue, err := NewActivityMetric("Revenue", "$2430", WithActivityMetricColor("blue"))
	if err != nil {
		t.Fatalf("NewActivityMetric returned error: %v", err)
	}
	orders, err := NewActivityMetric("Orders", 37, WithActivityMetricColor("green"))
	if err != nil {
		t.Fatalf("NewActivityMetric returned error: %v", err)
	}

	startInput := LiveActivityStartInput{
		Title:    "Sales",
		Subtitle: "last hour",
		Type:     LiveActivityTypeStats,
		Metrics:  []generated.ActivityMetric{revenue, orders},
	}
	updateInput := LiveActivityUpdateInput{
		ActivityID: "act-1",
		Title:      "Sales",
		Type:       LiveActivityTypeStats,
		Metrics:    []generated.ActivityMetric{revenue},
	}
	endInput := LiveActivityEndInput{
		ActivityID: "act-1",
		Title:      "Sales",
		Type:       LiveActivityTypeStats,
		Metrics:    []generated.ActivityMetric{orders},
	}

	if _, err := client.LiveActivities.Start(startInput); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if _, err := client.LiveActivities.Update(updateInput); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if _, err := client.LiveActivities.End(endInput); err != nil {
		t.Fatalf("End returned error: %v", err)
	}

	if len(*requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(*requests))
	}

	startBody := (*requests)[0].Body
	if !strings.Contains(startBody, `"type":"stats"`) {
		t.Fatalf("start body missing stats type: %s", startBody)
	}
	if !strings.Contains(startBody, `"value":"$2430"`) {
		t.Fatalf("start body missing string metric value: %s", startBody)
	}
	if !strings.Contains(startBody, `"color":"blue"`) || !strings.Contains(startBody, `"color":"green"`) {
		t.Fatalf("start body missing metric colors: %s", startBody)
	}

	if !strings.Contains((*requests)[1].Body, `"metrics"`) {
		t.Fatalf("update body missing metrics: %s", (*requests)[1].Body)
	}
	if !strings.Contains((*requests)[2].Body, `"metrics"`) {
		t.Fatalf("end body missing metrics: %s", (*requests)[2].Body)
	}
}

func TestAlertInputsSerializeMessageIconAndBadge(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	streamInput := LiveActivityStreamInput{
		Title:   "Reactivation",
		Type:    LiveActivityTypeAlert,
		Message: "Lumen came back after 2 weeks",
		Icon:    AlertIcon("cloud.sun", "yellow"),
		Badge:   AlertBadge("Customer", "magenta"),
		Color:   "red",
	}

	if _, err := client.LiveActivities.Stream("prod-web-1", streamInput); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}

	body := (*requests)[0].Body
	if !strings.Contains(body, `"type":"alert"`) {
		t.Fatalf("alert body missing type: %s", body)
	}
	if !strings.Contains(body, `"message":"Lumen came back after 2 weeks"`) {
		t.Fatalf("alert body missing message: %s", body)
	}
	if !strings.Contains(body, `"icon":{"color":"yellow","symbol":"cloud.sun"}`) {
		t.Fatalf("alert body missing icon: %s", body)
	}
	if !strings.Contains(body, `"badge":{"color":"magenta","title":"Customer"}`) {
		t.Fatalf("alert body missing badge: %s", body)
	}
	if !strings.Contains(body, `"color":"red"`) {
		t.Fatalf("alert body missing action color: %s", body)
	}
}

func TestIconAndBadgeSerializeForNonAlertTypes(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	if _, err := client.LiveActivities.Stream("prod-web-1", LiveActivityStreamInput{
		Title:    "Server Health",
		Subtitle: "prod-web-1",
		Type:     LiveActivityTypeMetrics,
		Icon:     AlertIcon("server.rack", "blue"),
		Metrics: []generated.ActivityMetric{
			{Label: "CPU", Value: activityMetricNumber(18), Unit: generated.PtrString("%")},
		},
	}); err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}
	if _, err := client.LiveActivities.Stream("nightly-database-backup", LiveActivityStreamInput{
		Title:      "Nightly Database Backup",
		Subtitle:   "verify restore",
		Type:       LiveActivityTypeProgress,
		Badge:      AlertBadge("S3", "cyan"),
		Percentage: 62,
	}); err != nil {
		t.Fatalf("Stream returned error: %v", err)
	}

	if len(*requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(*requests))
	}

	metricsBody := (*requests)[0].Body
	if !strings.Contains(metricsBody, `"type":"metrics"`) {
		t.Fatalf("metrics body missing type: %s", metricsBody)
	}
	if !strings.Contains(metricsBody, `"icon":{"color":"blue","symbol":"server.rack"}`) {
		t.Fatalf("metrics body missing icon: %s", metricsBody)
	}

	progressBody := (*requests)[1].Body
	if !strings.Contains(progressBody, `"type":"progress"`) {
		t.Fatalf("progress body missing type: %s", progressBody)
	}
	if !strings.Contains(progressBody, `"badge":{"color":"cyan","title":"S3"}`) {
		t.Fatalf("progress body missing badge: %s", progressBody)
	}
}

func TestServicesRejectUnsupportedInputTypes(t *testing.T) {
	server, _ := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	if _, err := client.Notifications.Send(123); err == nil {
		t.Fatal("expected error for unsupported notifications input type")
	}
	if _, err := client.LiveActivities.Start(123); err == nil {
		t.Fatal("expected error for unsupported start input type")
	}
	if _, err := client.LiveActivities.Update(123); err == nil {
		t.Fatal("expected error for unsupported update input type")
	}
	if _, err := client.LiveActivities.End(123); err == nil {
		t.Fatal("expected error for unsupported end input type")
	}
}

func TestNotificationsRejectMediaAndActionsCombination(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	action := PushAction("Open", "open_url", "https://example.com")
	if _, err := client.Notifications.Send(PushNotificationInput{
		Title:   "Build Failed",
		Media:   "https://cdn.example.com/output/homepage.png",
		Actions: []PushNotificationAction{action},
	}); err == nil || err.Error() != ErrPushNotificationMediaActionsConflict.Error() {
		t.Fatalf("expected ErrPushNotificationMediaActionsConflict, got %v", err)
	}

	request := generated.PushNotificationRequest{Title: "Build Failed"}
	request.SetMedia("https://cdn.example.com/output/homepage.png")
	request.SetActions([]generated.PushNotificationAction{action})

	if _, err := client.Notifications.Send(request); err == nil || err.Error() != ErrPushNotificationMediaActionsConflict.Error() {
		t.Fatalf("expected ErrPushNotificationMediaActionsConflict for generated request, got %v", err)
	}

	if len(*requests) != 0 {
		t.Fatalf("expected no API calls, got %d", len(*requests))
	}
}

func overrideHostForTests(client *Client, host string) {
	serverConfig := generated.ServerConfigurations{{URL: host}}
	cfg := client.APIClient().GetConfig()
	cfg.Servers = serverConfig
	for key := range cfg.OperationServers {
		cfg.OperationServers[key] = serverConfig
	}
}

func TestLiveActivityActionSendsAppURLAndDismissAfterAction(t *testing.T) {
	server, requests := newAPITestServer(t)
	defer server.Close()

	client, err := New("test-api-key")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	overrideHostForTests(client, server.URL)

	if _, err := client.LiveActivities.Start(LiveActivityStartInput{
		Title: "Review Ready",
		Type:  "alert",
		Action: &LiveActivityActionInput{
			Title:              "Open Claude",
			Type:               "open_url",
			URL:                "claude://code",
			DismissAfterAction: true,
		},
		SecondaryAction: &LiveActivityActionInput{
			Title: "Open Spotify",
			Type:  "open_url",
			URL:   "spotify://",
		},
	}); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}

	if len(*requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*requests))
	}
	body := (*requests)[0].Body
	if !strings.Contains(body, `"url":"claude://code"`) || !strings.Contains(body, `"dismiss_after_action":true`) {
		t.Fatalf("request body missing app URL or dismiss_after_action: %s", body)
	}
	if strings.Count(body, "dismiss_after_action") != 1 {
		t.Fatalf("expected dismiss_after_action only on the primary action: %s", body)
	}
}

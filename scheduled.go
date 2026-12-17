package activitysmith

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ActivitySmithHQ/activitysmith-go/generated"
)

// ErrScheduleTimingConflict is returned when an input sets both SendAt and SendInSeconds.
var ErrScheduleTimingConflict = errors.New("activitysmith: send either SendAt or SendInSeconds, not both")

// ErrScheduleTimingRequired is returned when a Schedule method gets an input without SendAt or SendInSeconds.
var ErrScheduleTimingRequired = errors.New("activitysmith: set SendAt or SendInSeconds to schedule a send")

// ErrScheduleTimingNeedsScheduleMethod is returned when Send, Stream, or EndStream gets
// an input with SendAt or SendInSeconds. Use the matching Schedule method instead.
var ErrScheduleTimingNeedsScheduleMethod = errors.New("activitysmith: SendAt and SendInSeconds only work with the Schedule methods")

// Scheduled send statuses for ScheduledListInput.Status.
const (
	ScheduledStatusScheduled = "scheduled"
	ScheduledStatusSending   = "sending"
	ScheduledStatusSent      = "sent"
	ScheduledStatusFailed    = "failed"
	ScheduledStatusCancelled = "cancelled"
)

// Scheduled send kinds for ScheduledListInput.Kind.
const (
	ScheduledKindPushNotification      = "push_notification"
	ScheduledKindLiveActivityStreamSet = "live_activity_stream_set"
	ScheduledKindLiveActivityStreamEnd = "live_activity_stream_end"
)

// ScheduledService lists, reads, and cancels the Push Notifications and
// Live Activity updates you scheduled with SendAt or SendInSeconds.
type ScheduledService struct {
	client *Client
}

// ScheduledListInput filters the scheduled send list. Zero values are not sent,
// so the API defaults apply.
type ScheduledListInput struct {
	// Status keeps only scheduled sends with this status. Use ScheduledStatusScheduled
	// to see what is still waiting.
	Status string
	// Kind keeps only this kind of scheduled send, such as ScheduledKindPushNotification.
	Kind string
	// StreamKey keeps only updates for this Live Activity stream.
	StreamKey string
	// Limit is the maximum number to return, from 1 to 100.
	Limit int
	// Offset is the number to skip, for paging. Use Meta.NextOffset from the previous page.
	Offset int
}

// List lists your scheduled sends. Filtered by the scheduled or sending status, the list
// starts with the soonest send. Otherwise it starts with the latest. Finished ones are kept for 30 days.
func (s *ScheduledService) List(input ScheduledListInput) (*generated.ScheduledSendListResponse, error) {
	request := s.client.apiClient.SchedulingAPI.ListScheduledSends(s.client.ctx)
	if input.Status != "" {
		request = request.Status(input.Status)
	}
	if input.Kind != "" {
		request = request.Kind(input.Kind)
	}
	if input.StreamKey != "" {
		request = request.StreamKey(input.StreamKey)
	}
	if input.Limit != 0 {
		request = request.Limit(int32(input.Limit))
	}
	if input.Offset != 0 {
		request = request.Offset(int32(input.Offset))
	}

	response, _, err := request.Execute()
	return response, err
}

// Get returns one scheduled send with its status and, after it goes out, its result.
func (s *ScheduledService) Get(scheduleID string) (*generated.ScheduledSendDetailResponse, error) {
	response, _, err := s.client.apiClient.SchedulingAPI.
		GetScheduledSend(s.client.ctx, scheduleID).
		Execute()
	return response, err
}

// Cancel cancels a scheduled send before it goes out. Cancelling one that is already
// cancelled returns the same response. It fails when the send already went out, failed, or is being sent.
func (s *ScheduledService) Cancel(scheduleID string) (*generated.ScheduledSendCancelResponse, error) {
	response, _, err := s.client.apiClient.SchedulingAPI.
		CancelScheduledSend(s.client.ctx, scheduleID).
		Execute()
	return response, err
}

// Generated-style aliases.
func (s *ScheduledService) ListScheduledSends(input ScheduledListInput) (*generated.ScheduledSendListResponse, error) {
	return s.List(input)
}

func (s *ScheduledService) GetScheduledSend(scheduleID string) (*generated.ScheduledSendDetailResponse, error) {
	return s.Get(scheduleID)
}

func (s *ScheduledService) CancelScheduledSend(scheduleID string) (*generated.ScheduledSendCancelResponse, error) {
	return s.Cancel(scheduleID)
}

// rejectScheduleTiming stops Send, Stream, and EndStream from sending a request
// that the API would schedule instead of sending now.
func rejectScheduleTiming(sendAt *time.Time, sendInSeconds *int32, scheduleMethod string) error {
	if sendAt == nil && sendInSeconds == nil {
		return nil
	}
	return fmt.Errorf("%w: use %s to send it later", ErrScheduleTimingNeedsScheduleMethod, scheduleMethod)
}

// requireScheduleTiming checks that exactly one timing field is set and returns
// SendAt in UTC.
func requireScheduleTiming(sendAt *time.Time, sendInSeconds *int32) (*time.Time, error) {
	if sendAt != nil && sendInSeconds != nil {
		return nil, ErrScheduleTimingConflict
	}
	if sendAt == nil && sendInSeconds == nil {
		return nil, ErrScheduleTimingRequired
	}
	if sendAt == nil {
		return nil, nil
	}
	utc := sendAt.UTC()
	return &utc, nil
}

// scheduledSendAccepted reads the 202 body of a scheduled request. The generated
// operations decode only their 200 response type, so the scheduled send is read
// from the buffered HTTP response instead.
func scheduledSendAccepted(httpResponse *http.Response, err error) (*generated.ScheduledSendAcceptedResponse, error) {
	if httpResponse == nil {
		if err == nil {
			err = errors.New("activitysmith: no response from the API")
		}
		return nil, err
	}
	if httpResponse.StatusCode >= 300 {
		return nil, err
	}
	if httpResponse.StatusCode != http.StatusAccepted {
		return nil, fmt.Errorf("activitysmith: expected 202 Accepted for a scheduled send, got %s", httpResponse.Status)
	}

	body, readErr := io.ReadAll(httpResponse.Body)
	if readErr != nil {
		return nil, readErr
	}

	var response generated.ScheduledSendAcceptedResponse
	if decodeErr := json.Unmarshal(body, &response); decodeErr != nil {
		return nil, fmt.Errorf("activitysmith: could not read the scheduled send: %w", decodeErr)
	}
	return &response, nil
}

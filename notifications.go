package activitysmith

import (
	"fmt"
	"strings"

	"github.com/ActivitySmithHQ/activitysmith-go/generated"
)

type NotificationsService struct {
	client *Client
}

// Send sends a Push Notification now. To send it later, set SendAt or SendInSeconds and use Schedule.
func (s *NotificationsService) Send(input any) (*generated.PushNotificationResponse, error) {
	request, err := normalizePushNotificationRequest(input)
	if err != nil {
		return nil, err
	}
	if err := rejectScheduleTiming(request.SendAt, request.SendInSeconds, "Notifications.Schedule"); err != nil {
		return nil, err
	}

	response, _, err := s.client.apiClient.PushNotificationsAPI.
		SendPushNotification(s.client.ctx).
		PushNotificationRequest(request).
		Execute()

	return response, err
}

// Schedule schedules a Push Notification for later. It takes the same input as Send,
// with SendAt or SendInSeconds set. Nothing is sent yet: the result is the scheduled send,
// with the ScheduleId you can pass to Scheduled.Get or Scheduled.Cancel.
func (s *NotificationsService) Schedule(input any) (*generated.ScheduledSendAcceptedResponse, error) {
	request, err := normalizePushNotificationRequest(input)
	if err != nil {
		return nil, err
	}
	request.SendAt, err = requireScheduleTiming(request.SendAt, request.SendInSeconds)
	if err != nil {
		return nil, err
	}

	_, httpResponse, err := s.client.apiClient.PushNotificationsAPI.
		SendPushNotification(s.client.ctx).
		PushNotificationRequest(request).
		Execute()

	return scheduledSendAccepted(httpResponse, err)
}

// Backward-compatible alias.
func (s *NotificationsService) SendPushNotification(request generated.PushNotificationRequest) (*generated.PushNotificationResponse, error) {
	return s.Send(request)
}

// Replace silently replaces a sent Push Notification, using the notification ID returned by Send.
// The replacement takes the original's place on the Lock Screen and in history.
func (s *NotificationsService) Replace(notificationID string, input any) (*generated.PushNotificationReplaceResponse, error) {
	request, err := normalizePushNotificationReplaceRequest(input)
	if err != nil {
		return nil, err
	}

	response, _, err := s.client.apiClient.PushNotificationsAPI.
		ReplacePushNotification(s.client.ctx, notificationID).
		PushNotificationReplaceRequest(request).
		Execute()

	return response, err
}

// Generated-style alias.
func (s *NotificationsService) ReplacePushNotification(notificationID string, request generated.PushNotificationReplaceRequest) (*generated.PushNotificationReplaceResponse, error) {
	return s.Replace(notificationID, request)
}

// Dismiss clears a sent Push Notification from the Lock Screen and Notification Center,
// using the notification ID returned by Send. Notification history keeps it.
func (s *NotificationsService) Dismiss(notificationID string) (*generated.PushNotificationDismissResponse, error) {
	response, _, err := s.client.apiClient.PushNotificationsAPI.
		DismissPushNotification(s.client.ctx, notificationID).
		Execute()

	return response, err
}

// Generated-style alias.
func (s *NotificationsService) DismissPushNotification(notificationID string) (*generated.PushNotificationDismissResponse, error) {
	return s.Dismiss(notificationID)
}

func normalizePushNotificationReplaceRequest(input any) (generated.PushNotificationReplaceRequest, error) {
	var request generated.PushNotificationReplaceRequest
	var metadata map[string]any

	switch v := input.(type) {
	case PushNotificationReplaceInput:
		request, metadata = v.toGenerated(), v.Metadata
	case *PushNotificationReplaceInput:
		if v == nil {
			return generated.PushNotificationReplaceRequest{}, fmt.Errorf("activitysmith: input cannot be nil")
		}
		request, metadata = v.toGenerated(), v.Metadata
	case generated.PushNotificationReplaceRequest:
		request = v
	case *generated.PushNotificationReplaceRequest:
		if v == nil {
			return generated.PushNotificationReplaceRequest{}, fmt.Errorf("activitysmith: input cannot be nil")
		}
		request = *v
	default:
		return generated.PushNotificationReplaceRequest{}, fmt.Errorf(
			"activitysmith: unsupported push notification replace input type %T",
			input,
		)
	}

	if metadata != nil {
		values, err := metadataValues(metadata)
		if err != nil {
			return request, err
		}
		request.Metadata = values
	}

	if request.Media != nil && strings.TrimSpace(*request.Media) != "" && len(request.Actions) > 0 {
		return generated.PushNotificationReplaceRequest{}, ErrPushNotificationMediaActionsConflict
	}

	return request, nil
}

func normalizePushNotificationRequest(input any) (generated.PushNotificationRequest, error) {
	var request generated.PushNotificationRequest

	switch v := input.(type) {
	case PushNotificationInput:
		request = v.toGenerated()
		metadata, err := metadataValues(v.Metadata)
		if err != nil {
			return request, err
		}
		request.Metadata = metadata
	case *PushNotificationInput:
		if v == nil {
			return generated.PushNotificationRequest{}, fmt.Errorf("activitysmith: input cannot be nil")
		}
		request = v.toGenerated()
		metadata, err := metadataValues(v.Metadata)
		if err != nil {
			return request, err
		}
		request.Metadata = metadata
	case generated.PushNotificationRequest:
		request = v
	case *generated.PushNotificationRequest:
		if v == nil {
			return generated.PushNotificationRequest{}, fmt.Errorf("activitysmith: input cannot be nil")
		}
		request = *v
	default:
		return generated.PushNotificationRequest{}, fmt.Errorf(
			"activitysmith: unsupported push notification input type %T",
			input,
		)
	}

	if err := validatePushNotificationRequest(request); err != nil {
		return generated.PushNotificationRequest{}, err
	}

	return request, nil
}

func validatePushNotificationRequest(request generated.PushNotificationRequest) error {
	if request.InterruptionLevel != nil && !request.InterruptionLevel.IsValid() {
		return fmt.Errorf("activitysmith: interruption_level must be passive, active, or time-sensitive")
	}

	if request.Target != nil && request.Target.Users != nil {
		if len(request.Target.Users) == 0 {
			return ErrPushNotificationUsersEmpty
		}
		if len(request.Target.Channels) > 0 {
			return ErrPushNotificationUsersChannelsConflict
		}
	}

	if request.Media == nil {
		return nil
	}

	if strings.TrimSpace(*request.Media) == "" {
		return nil
	}

	if len(request.Actions) > 0 {
		return ErrPushNotificationMediaActionsConflict
	}

	return nil
}

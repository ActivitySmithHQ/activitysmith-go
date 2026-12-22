package activitysmith

import (
	"context"
	"errors"
	"strings"

	"github.com/ActivitySmithHQ/activitysmith-go/generated"
)

var ErrAPIKeyRequired = errors.New("activitysmith: apiKey is required")
var ErrPushNotificationMediaActionsConflict = errors.New("activitysmith: media cannot be combined with actions")
var ErrPushNotificationUsersChannelsConflict = errors.New("activitysmith: send either Channels or Users, not both")
var ErrPushNotificationUsersEmpty = errors.New("activitysmith: Users must contain at least one email")

const sdkHeaderName = "X-ActivitySmith-SDK"

type Options struct {
	Context context.Context
}

type Client struct {
	apiClient      *generated.APIClient
	ctx            context.Context
	Notifications  *NotificationsService
	LiveActivities *LiveActivitiesService
	Metrics        *MetricsService
	Devices        *DevicesService
	Scheduled      *ScheduledService
}

func New(apiKey string, opts ...*Options) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, ErrAPIKeyRequired
	}

	cfg := generated.NewConfiguration()
	cfg.UserAgent = "activitysmith-go/" + Version
	cfg.AddDefaultHeader(sdkHeaderName, "go-v"+Version)
	ctx := context.Background()

	if len(opts) > 0 && opts[0] != nil && opts[0].Context != nil {
		ctx = opts[0].Context
	}

	ctx = context.WithValue(ctx, generated.ContextAccessToken, apiKey)

	apiClient := generated.NewAPIClient(cfg)
	client := &Client{apiClient: apiClient, ctx: ctx}
	client.Notifications = &NotificationsService{client: client}
	client.LiveActivities = &LiveActivitiesService{client: client}
	client.Metrics = &MetricsService{client: client}
	client.Devices = &DevicesService{client: client}
	client.Scheduled = &ScheduledService{client: client}

	return client, nil
}

func (c *Client) APIClient() *generated.APIClient {
	return c.apiClient
}

func (c *Client) Context() context.Context {
	return c.ctx
}

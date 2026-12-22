package activitysmith

import (
	"fmt"
	"maps"
	"time"

	"github.com/ActivitySmithHQ/activitysmith-go/generated"
)

const (
	LiveActivityTypeSegmentedProgress = "segmented_progress"
	LiveActivityTypeProgress          = "progress"
	LiveActivityTypeMetrics           = "metrics"
	LiveActivityTypeStats             = "stats"
	LiveActivityTypeAlert             = "alert"
	LiveActivityTypeTimer             = "timer"
	LiveActivityTypeValue             = "value"
)

type ActivityMetricOption func(*generated.ActivityMetric)

type ActivityMetric = generated.ActivityMetric
type PushNotificationAction = generated.PushNotificationAction

type LiveActivityAlertIconInput struct {
	Symbol string
	Color  string
}

type LiveActivityAlertBadgeInput struct {
	Title string
	Color string
}

func AlertIcon(symbol string, color ...string) LiveActivityAlertIconInput {
	icon := LiveActivityAlertIconInput{Symbol: symbol}
	if len(color) > 0 {
		icon.Color = color[0]
	}
	return icon
}

func AlertBadge(title string, color ...string) LiveActivityAlertBadgeInput {
	badge := LiveActivityAlertBadgeInput{Title: title}
	if len(color) > 0 {
		badge.Color = color[0]
	}
	return badge
}

func alertIconValue(icon LiveActivityAlertIconInput) *generated.LiveActivityAlertIcon {
	if icon.Symbol == "" {
		return nil
	}
	value := generated.LiveActivityAlertIcon{Symbol: icon.Symbol}
	if icon.Color != "" {
		color := generated.LiveActivityColor(icon.Color)
		value.Color = &color
	}
	return &value
}

func alertBadgeValue(badge LiveActivityAlertBadgeInput) *generated.LiveActivityAlertBadge {
	if badge.Title == "" {
		return nil
	}
	value := generated.LiveActivityAlertBadge{Title: badge.Title}
	if badge.Color != "" {
		color := generated.LiveActivityColor(badge.Color)
		value.Color = &color
	}
	return &value
}

type timerContentState interface {
	SetDurationSeconds(float32)
	SetCountsDown(bool)
}

type timerDateContentState interface {
	SetTimerStartAt(time.Time)
	SetTimerEndAt(time.Time)
}

type alertContentState interface {
	SetMessage(string)
	SetIcon(generated.LiveActivityAlertIcon)
	SetBadge(generated.LiveActivityAlertBadge)
}

func Metric(label string, value any, options ...ActivityMetricOption) ActivityMetric {
	metric, err := NewActivityMetric(label, value, options...)
	if err != nil {
		panic(err)
	}
	return metric
}

func NewActivityMetric(label string, value any, options ...ActivityMetricOption) (generated.ActivityMetric, error) {
	metricValue, err := activityMetricValue(value)
	if err != nil {
		return generated.ActivityMetric{}, err
	}

	metric := generated.ActivityMetric{
		Label: label,
		Value: metricValue,
	}
	for _, option := range options {
		option(&metric)
	}
	return metric, nil
}

func MetricUnit(unit string) ActivityMetricOption {
	return WithActivityMetricUnit(unit)
}

func WithActivityMetricUnit(unit string) ActivityMetricOption {
	return func(metric *generated.ActivityMetric) {
		metric.SetUnit(unit)
	}
}

func MetricColor(color string) ActivityMetricOption {
	return WithActivityMetricColor(color)
}

func WithActivityMetricColor(color string) ActivityMetricOption {
	return func(metric *generated.ActivityMetric) {
		metric.SetColor(color)
	}
}

func activityMetricValue(input any) (generated.ActivityMetricValue, error) {
	switch v := input.(type) {
	case string:
		return generated.StringAsActivityMetricValue(&v), nil
	case float32:
		return generated.Float32AsActivityMetricValue(&v), nil
	case float64:
		value := float32(v)
		return generated.Float32AsActivityMetricValue(&value), nil
	case int:
		value := float32(v)
		return generated.Float32AsActivityMetricValue(&value), nil
	case int32:
		value := float32(v)
		return generated.Float32AsActivityMetricValue(&value), nil
	case int64:
		value := float32(v)
		return generated.Float32AsActivityMetricValue(&value), nil
	default:
		return generated.ActivityMetricValue{}, fmt.Errorf(
			"activitysmith: unsupported activity metric value input type %T",
			input,
		)
	}
}

type PushNotificationActionOption func(*generated.PushNotificationAction)

func PushAction(title string, type_ string, url string, options ...PushNotificationActionOption) PushNotificationAction {
	action := generated.PushNotificationAction{
		Title: title,
		Type:  generated.PushNotificationActionType(type_),
		Url:   url,
	}
	for _, option := range options {
		option(&action)
	}
	return action
}

func PushActionMethod(method string) PushNotificationActionOption {
	return func(action *generated.PushNotificationAction) {
		action.SetMethod(generated.PushNotificationWebhookMethod(method))
	}
}

func PushActionBody(body map[string]interface{}) PushNotificationActionOption {
	return func(action *generated.PushNotificationAction) {
		action.SetBody(maps.Clone(body))
	}
}

// PushNotificationInput is a handwritten DX input with plain optional values.
// PushInterruptionLevel controls how a Push Notification interrupts the user.
type PushInterruptionLevel = generated.PushInterruptionLevel

const (
	PushInterruptionLevelPassive       = generated.PUSHINTERRUPTIONLEVEL_PASSIVE
	PushInterruptionLevelActive        = generated.PUSHINTERRUPTIONLEVEL_ACTIVE
	PushInterruptionLevelTimeSensitive = generated.PUSHINTERRUPTIONLEVEL_TIME_SENSITIVE
)

type PushNotificationInput struct {
	Metadata          map[string]any
	Title             string
	Message           string
	Subtitle          string
	Media             string
	Icon              string
	InterruptionLevel PushInterruptionLevel
	Redirection       string
	Actions           []PushNotificationAction
	Channels          []string
	// Users sends the Push Notification only to these team members, by the email
	// of their ActivitySmith account. Nil sends to the whole account; an empty
	// non-nil list returns ErrPushNotificationUsersEmpty. Set Users or Channels, not both.
	Users []string
	Tags  []string
	// Sound is a bundled sound id, "default", or "none". Empty plays the device's Push Notifications sound.
	Sound string
	// SendAt schedules the Push Notification for this time, up to 30 days ahead.
	// Use it with Notifications.Schedule. Zero sends now.
	SendAt time.Time
	// SendInSeconds schedules the Push Notification this many seconds from now, from 1 to 2592000.
	// Use it with Notifications.Schedule. Zero sends now. Set SendAt or SendInSeconds, not both.
	SendInSeconds int32
}

func (in PushNotificationInput) toGenerated() generated.PushNotificationRequest {
	req := generated.PushNotificationRequest{
		Title: in.Title,
	}
	if in.Message != "" {
		req.SetMessage(in.Message)
	}
	if in.Subtitle != "" {
		req.SetSubtitle(in.Subtitle)
	}
	if in.Media != "" {
		req.SetMedia(in.Media)
	}
	if in.Icon != "" {
		req.SetIcon(in.Icon)
	}
	if in.InterruptionLevel != "" {
		req.SetInterruptionLevel(in.InterruptionLevel)
	}
	if in.Redirection != "" {
		req.SetRedirection(in.Redirection)
	}
	if len(in.Actions) > 0 {
		req.SetActions(append([]generated.PushNotificationAction{}, in.Actions...))
	}
	if len(in.Channels) > 0 || in.Users != nil {
		target := generated.ChannelTarget{}
		if len(in.Channels) > 0 {
			target.SetChannels(append([]string{}, in.Channels...))
		}
		if in.Users != nil {
			// Keep an empty non-nil list so validation refuses it instead of
			// sending to the whole account.
			target.SetUsers(append([]string{}, in.Users...))
		}
		req.SetTarget(target)
	}
	if in.Tags != nil {
		req.SetTags(append([]string{}, in.Tags...))
	}
	if in.Sound != "" {
		req.SetSound(in.Sound)
	}
	applyScheduleTiming(&req, in.SendAt, in.SendInSeconds)
	return req
}

// PushNotificationReplaceInput is the replacement content for a sent Push Notification.
// Nil Metadata or Tags keep the stored values; empty non-nil values clear them.
type PushNotificationReplaceInput struct {
	Metadata    map[string]any
	Title       string
	Message     string
	Subtitle    string
	Media       string
	Icon        string
	Redirection string
	Actions     []PushNotificationAction
	Tags        []string
}

func (in PushNotificationReplaceInput) toGenerated() generated.PushNotificationReplaceRequest {
	req := generated.PushNotificationReplaceRequest{
		Title: in.Title,
	}
	if in.Message != "" {
		req.SetMessage(in.Message)
	}
	if in.Subtitle != "" {
		req.SetSubtitle(in.Subtitle)
	}
	if in.Media != "" {
		req.SetMedia(in.Media)
	}
	if in.Icon != "" {
		req.SetIcon(in.Icon)
	}
	if in.Redirection != "" {
		req.SetRedirection(in.Redirection)
	}
	if len(in.Actions) > 0 {
		req.SetActions(append([]generated.PushNotificationAction{}, in.Actions...))
	}
	if in.Tags != nil {
		req.SetTags(append([]string{}, in.Tags...))
	}
	return req
}

// LiveActivityActionInput is a handwritten DX input for the optional Live Activity button.
type LiveActivityActionInput struct {
	Title  string
	Type   string
	URL    string
	Method string
	Body   map[string]interface{}
	// DismissAfterAction ends the Live Activity after an open_url button is tapped.
	DismissAfterAction bool
}

func (in LiveActivityActionInput) toGenerated() generated.LiveActivityAction {
	action := generated.LiveActivityAction{
		Title: in.Title,
		Type:  generated.LiveActivityActionType(in.Type),
		Url:   in.URL,
	}
	if in.Method != "" {
		action.SetMethod(generated.LiveActivityWebhookMethod(in.Method))
	}
	if in.Body != nil {
		action.SetBody(maps.Clone(in.Body))
	}
	if in.DismissAfterAction {
		action.SetDismissAfterAction(true)
	}
	return action
}

// LiveActivityContentStateInput keeps the visible Live Activity state separate
// from top-level routing fields such as action and channels.
type LiveActivityContentStateInput struct {
	Title              string
	NumberOfSteps      int32
	CurrentStep        int32
	Percentage         float32
	Value              any
	UpperLimit         float32
	DurationSeconds    float32
	CountsDown         bool
	TimerStartAt       time.Time
	TimerEndAt         time.Time
	Type               string
	Subtitle           string
	Message            string
	Icon               LiveActivityAlertIconInput
	Badge              LiveActivityAlertBadgeInput
	Color              string
	StepColor          string
	AutoDismissMinutes int32
	// AutoDismissSeconds applies to stream requests and takes precedence over minutes.
	AutoDismissSeconds int32
	Metrics            []ActivityMetric

	numberOfStepsSet      bool
	currentStepSet        bool
	percentageSet         bool
	valueSet              bool
	upperLimitSet         bool
	durationSecondsSet    bool
	countsDownSet         bool
	autoDismissMinutesSet bool
	autoDismissSecondsSet bool
}

func (in LiveActivityContentStateInput) isSet() bool {
	return in.Title != "" ||
		in.Type != "" ||
		in.Subtitle != "" ||
		in.Message != "" ||
		in.Icon.Symbol != "" ||
		in.Badge.Title != "" ||
		in.Color != "" ||
		in.StepColor != "" ||
		in.NumberOfSteps != 0 ||
		in.CurrentStep != 0 ||
		in.Percentage != 0 ||
		in.Value != nil ||
		in.UpperLimit != 0 ||
		in.DurationSeconds != 0 ||
		!in.TimerStartAt.IsZero() ||
		!in.TimerEndAt.IsZero() ||
		in.AutoDismissSeconds != 0 ||
		in.AutoDismissMinutes != 0 ||
		len(in.Metrics) > 0 ||
		in.numberOfStepsSet ||
		in.currentStepSet ||
		in.percentageSet ||
		in.valueSet ||
		in.upperLimitSet ||
		in.durationSecondsSet ||
		in.countsDownSet ||
		in.autoDismissMinutesSet ||
		in.autoDismissSecondsSet
}

func (in LiveActivityContentStateInput) applyTimerFields(state timerContentState) {
	applyTimerContentStateFields(
		state,
		in.DurationSeconds,
		in.durationSecondsSet,
		in.CountsDown,
		in.countsDownSet,
	)
}

func (in LiveActivityContentStateInput) applyAlertFields(state alertContentState) {
	applyAlertContentStateFields(state, in.Message, in.Icon, in.Badge)
}

func (in LiveActivityContentStateInput) applyTimerDateFields(state timerDateContentState) {
	applyTimerDateContentStateFields(state, in.TimerStartAt, in.TimerEndAt)
}

func applyTimerDateContentStateFields(state timerDateContentState, timerStartAt, timerEndAt time.Time) {
	if !timerStartAt.IsZero() {
		state.SetTimerStartAt(timerStartAt)
	}
	if !timerEndAt.IsZero() {
		state.SetTimerEndAt(timerEndAt)
	}
}

type scheduleTimingRequest interface {
	SetSendAt(time.Time)
	SetSendInSeconds(int32)
}

// applyScheduleTiming copies SendAt (in UTC) and SendInSeconds onto a generated request.
func applyScheduleTiming(req scheduleTimingRequest, sendAt time.Time, sendInSeconds int32) {
	if !sendAt.IsZero() {
		req.SetSendAt(sendAt.UTC())
	}
	if sendInSeconds != 0 {
		req.SetSendInSeconds(sendInSeconds)
	}
}

func applyTimerContentStateFields(
	state timerContentState,
	durationSeconds float32,
	durationSecondsSet bool,
	countsDown bool,
	countsDownSet bool,
) {
	if durationSeconds != 0 || durationSecondsSet {
		state.SetDurationSeconds(durationSeconds)
	}
	if countsDownSet {
		state.SetCountsDown(countsDown)
	}
}

func applyAlertContentStateFields(
	state alertContentState,
	message string,
	icon LiveActivityAlertIconInput,
	badge LiveActivityAlertBadgeInput,
) {
	if message != "" {
		state.SetMessage(message)
	}
	if generatedIcon := alertIconValue(icon); generatedIcon != nil {
		state.SetIcon(*generatedIcon)
	}
	if generatedBadge := alertBadgeValue(badge); generatedBadge != nil {
		state.SetBadge(*generatedBadge)
	}
}

func (in LiveActivityContentStateInput) applyStart(state *generated.ContentStateStart) {
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		state.SetNumberOfSteps(in.NumberOfSteps)
	}
	if in.CurrentStep != 0 || in.currentStepSet {
		state.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		state.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		state.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		state.SetUpperLimit(in.UpperLimit)
	}
	if in.Subtitle != "" {
		state.SetSubtitle(in.Subtitle)
	}
	if in.Color != "" {
		state.SetColor(in.Color)
	}
	if in.StepColor != "" {
		state.SetStepColor(in.StepColor)
	}
	if len(in.Metrics) > 0 {
		state.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	in.applyTimerFields(state)
	in.applyTimerDateFields(state)
	in.applyAlertFields(state)
}

func (in LiveActivityContentStateInput) applyUpdate(state *generated.ContentStateUpdate) {
	if in.CurrentStep != 0 || in.currentStepSet {
		state.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		state.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		state.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		state.SetUpperLimit(in.UpperLimit)
	}
	if in.Type != "" {
		state.SetType(in.Type)
	}
	if in.Subtitle != "" {
		state.SetSubtitle(in.Subtitle)
	}
	if in.Color != "" {
		state.SetColor(in.Color)
	}
	if in.StepColor != "" {
		state.SetStepColor(in.StepColor)
	}
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		state.SetNumberOfSteps(in.NumberOfSteps)
	}
	if len(in.Metrics) > 0 {
		state.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	in.applyTimerFields(state)
	in.applyTimerDateFields(state)
	in.applyAlertFields(state)
}

func (in LiveActivityContentStateInput) applyEnd(state *generated.ContentStateEnd) {
	in.applyEndBase(state)
	if in.AutoDismissMinutes != 0 || in.autoDismissMinutesSet {
		state.SetAutoDismissMinutes(in.AutoDismissMinutes)
	}
}

func (in LiveActivityContentStateInput) applyEndBase(state *generated.ContentStateEnd) {
	if in.CurrentStep != 0 || in.currentStepSet {
		state.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		state.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		state.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		state.SetUpperLimit(in.UpperLimit)
	}
	if in.Type != "" {
		state.SetType(in.Type)
	}
	if in.Subtitle != "" {
		state.SetSubtitle(in.Subtitle)
	}
	if in.Color != "" {
		state.SetColor(in.Color)
	}
	if in.StepColor != "" {
		state.SetStepColor(in.StepColor)
	}
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		state.SetNumberOfSteps(in.NumberOfSteps)
	}
	if len(in.Metrics) > 0 {
		state.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	in.applyTimerFields(state)
	in.applyAlertFields(state)
}

func (in LiveActivityContentStateInput) applyStream(state *generated.StreamContentState) {
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		state.SetNumberOfSteps(in.NumberOfSteps)
	}
	if in.CurrentStep != 0 || in.currentStepSet {
		state.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		state.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		state.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		state.SetUpperLimit(in.UpperLimit)
	}
	if in.Type != "" {
		state.SetType(in.Type)
	}
	if in.Subtitle != "" {
		state.SetSubtitle(in.Subtitle)
	}
	if in.Color != "" {
		state.SetColor(in.Color)
	}
	if in.StepColor != "" {
		state.SetStepColor(in.StepColor)
	}
	if len(in.Metrics) > 0 {
		state.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	if in.AutoDismissMinutes != 0 || in.autoDismissMinutesSet {
		state.SetAutoDismissMinutes(in.AutoDismissMinutes)
	}
	if in.AutoDismissSeconds != 0 || in.autoDismissSecondsSet {
		state.SetAutoDismissSeconds(in.AutoDismissSeconds)
	}
	in.applyTimerFields(state)
	in.applyTimerDateFields(state)
	in.applyAlertFields(state)
}

func (in LiveActivityContentStateInput) WithNumberOfSteps(v int32) LiveActivityContentStateInput {
	in.NumberOfSteps = v
	in.numberOfStepsSet = true
	return in
}

func (in LiveActivityContentStateInput) WithCurrentStep(v int32) LiveActivityContentStateInput {
	in.CurrentStep = v
	in.currentStepSet = true
	return in
}

func (in LiveActivityContentStateInput) WithPercentage(v float32) LiveActivityContentStateInput {
	in.Percentage = v
	in.percentageSet = true
	return in
}

func (in LiveActivityContentStateInput) WithValue(v any) LiveActivityContentStateInput {
	in.Value = v
	in.valueSet = true
	return in
}

func (in LiveActivityContentStateInput) WithUpperLimit(v float32) LiveActivityContentStateInput {
	in.UpperLimit = v
	in.upperLimitSet = true
	return in
}

func (in LiveActivityContentStateInput) WithDurationSeconds(v float32) LiveActivityContentStateInput {
	in.DurationSeconds = v
	in.durationSecondsSet = true
	return in
}

func (in LiveActivityContentStateInput) WithCountsDown(v bool) LiveActivityContentStateInput {
	in.CountsDown = v
	in.countsDownSet = true
	return in
}

// WithTimerStartAt sets when the timer started. It can be in the past.
func (in LiveActivityContentStateInput) WithTimerStartAt(v time.Time) LiveActivityContentStateInput {
	in.TimerStartAt = v
	return in
}

// WithTimerEndAt sets when a countdown timer ends. Send it or DurationSeconds, not both.
func (in LiveActivityContentStateInput) WithTimerEndAt(v time.Time) LiveActivityContentStateInput {
	in.TimerEndAt = v
	return in
}

// WithAutoDismissSeconds includes stream dismissal seconds, including explicit zero.
func (in LiveActivityContentStateInput) WithAutoDismissSeconds(v int32) LiveActivityContentStateInput {
	in.AutoDismissSeconds = v
	in.autoDismissSecondsSet = true
	return in
}

func (in LiveActivityContentStateInput) WithAutoDismissMinutes(v int32) LiveActivityContentStateInput {
	in.AutoDismissMinutes = v
	in.autoDismissMinutesSet = true
	return in
}

// LiveActivityStartInput is a handwritten DX input with plain optional values.
type LiveActivityStartInput struct {
	Metadata        map[string]any
	ContentState    LiveActivityContentStateInput
	Title           string
	NumberOfSteps   int32
	CurrentStep     int32
	Percentage      float32
	Value           any
	UpperLimit      float32
	DurationSeconds float32
	CountsDown      bool
	TimerStartAt    time.Time
	TimerEndAt      time.Time
	Type            string
	Subtitle        string
	Message         string
	Icon            LiveActivityAlertIconInput
	Badge           LiveActivityAlertBadgeInput
	Color           string
	StepColor       string
	Metrics         []generated.ActivityMetric
	Action          *LiveActivityActionInput
	SecondaryAction *LiveActivityActionInput
	Channels        []string
	Tags            []string
	// Sound is a bundled sound id, "default", or "none". Empty plays the device's Live Activities sound.
	Sound string
	// RelevanceScore sets the order of Live Activities, from 0 to 100. The highest score shows
	// first in the Dynamic Island and on the Lock Screen. Nil omits it; a pointer to 0 sends 0.
	RelevanceScore *float32

	numberOfStepsSet   bool
	currentStepSet     bool
	percentageSet      bool
	valueSet           bool
	upperLimitSet      bool
	durationSecondsSet bool
	countsDownSet      bool
}

func (in LiveActivityStartInput) toGenerated() generated.LiveActivityStartRequest {
	contentState := in.ContentState
	if !contentState.isSet() {
		contentState = LiveActivityContentStateInput{
			Title:   in.Title,
			Type:    in.Type,
			Message: in.Message,
			Icon:    in.Icon,
			Badge:   in.Badge,
		}
	}
	req := generated.LiveActivityStartRequest{
		ContentState: *generated.NewContentStateStart(contentState.Title, contentState.Type),
	}
	contentState.applyStart(&req.ContentState)
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		req.ContentState.SetNumberOfSteps(in.NumberOfSteps)
	}
	if in.CurrentStep != 0 || in.currentStepSet {
		req.ContentState.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		req.ContentState.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		req.ContentState.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		req.ContentState.SetUpperLimit(in.UpperLimit)
	}
	applyTimerContentStateFields(
		&req.ContentState,
		in.DurationSeconds,
		in.durationSecondsSet,
		in.CountsDown,
		in.countsDownSet,
	)
	applyTimerDateContentStateFields(&req.ContentState, in.TimerStartAt, in.TimerEndAt)
	if in.Subtitle != "" {
		req.ContentState.SetSubtitle(in.Subtitle)
	}
	applyAlertContentStateFields(&req.ContentState, in.Message, in.Icon, in.Badge)
	if in.Color != "" {
		req.ContentState.SetColor(in.Color)
	}
	if in.StepColor != "" {
		req.ContentState.SetStepColor(in.StepColor)
	}
	if len(in.Metrics) > 0 {
		req.ContentState.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	if in.Action != nil {
		req.SetAction(in.Action.toGenerated())
	}
	if in.SecondaryAction != nil {
		req.SetSecondaryAction(in.SecondaryAction.toGenerated())
	}
	if len(in.Channels) > 0 {
		req.SetTarget(generated.ChannelTarget{Channels: append([]string{}, in.Channels...)})
	}
	if in.Tags != nil {
		req.SetTags(append([]string{}, in.Tags...))
	}
	if in.Sound != "" {
		req.SetSound(in.Sound)
	}
	if in.RelevanceScore != nil {
		req.SetRelevanceScore(*in.RelevanceScore)
	}
	return req
}

// WithNumberOfSteps forces inclusion of number_of_steps, including explicit zero.
func (in LiveActivityStartInput) WithNumberOfSteps(v int32) LiveActivityStartInput {
	in.NumberOfSteps = v
	in.numberOfStepsSet = true
	return in
}

func (in LiveActivityStartInput) WithCurrentStep(v int32) LiveActivityStartInput {
	in.CurrentStep = v
	in.currentStepSet = true
	return in
}

// WithPercentage forces inclusion of percentage, including explicit zero.
func (in LiveActivityStartInput) WithPercentage(v float32) LiveActivityStartInput {
	in.Percentage = v
	in.percentageSet = true
	return in
}

// WithValue forces inclusion of value, including explicit zero.
func (in LiveActivityStartInput) WithValue(v any) LiveActivityStartInput {
	in.Value = v
	in.valueSet = true
	return in
}

// WithUpperLimit forces inclusion of upper_limit, including explicit zero.
func (in LiveActivityStartInput) WithUpperLimit(v float32) LiveActivityStartInput {
	in.UpperLimit = v
	in.upperLimitSet = true
	return in
}

func (in LiveActivityStartInput) WithDurationSeconds(v float32) LiveActivityStartInput {
	in.DurationSeconds = v
	in.durationSecondsSet = true
	return in
}

func (in LiveActivityStartInput) WithCountsDown(v bool) LiveActivityStartInput {
	in.CountsDown = v
	in.countsDownSet = true
	return in
}

// WithTimerStartAt sets when the timer started. It can be in the past.
func (in LiveActivityStartInput) WithTimerStartAt(v time.Time) LiveActivityStartInput {
	in.TimerStartAt = v
	return in
}

// WithTimerEndAt sets when a countdown timer ends. Send it or DurationSeconds, not both.
func (in LiveActivityStartInput) WithTimerEndAt(v time.Time) LiveActivityStartInput {
	in.TimerEndAt = v
	return in
}

func (in LiveActivityStartInput) WithAction(v LiveActivityActionInput) LiveActivityStartInput {
	in.Action = &v
	return in
}

func (in LiveActivityStartInput) WithSecondaryAction(v LiveActivityActionInput) LiveActivityStartInput {
	in.SecondaryAction = &v
	return in
}

// LiveActivityUpdateInput is a handwritten DX input with plain optional values.
type LiveActivityUpdateInput struct {
	Metadata        map[string]any
	ActivityID      string
	ContentState    LiveActivityContentStateInput
	Title           string
	CurrentStep     int32
	Percentage      float32
	Value           any
	UpperLimit      float32
	DurationSeconds float32
	CountsDown      bool
	TimerStartAt    time.Time
	TimerEndAt      time.Time
	Type            string
	Subtitle        string
	Message         string
	Icon            LiveActivityAlertIconInput
	Badge           LiveActivityAlertBadgeInput
	Color           string
	StepColor       string
	NumberOfSteps   int32
	Metrics         []generated.ActivityMetric
	Action          *LiveActivityActionInput
	SecondaryAction *LiveActivityActionInput

	numberOfStepsSet   bool
	currentStepSet     bool
	percentageSet      bool
	valueSet           bool
	upperLimitSet      bool
	durationSecondsSet bool
	countsDownSet      bool
	Tags               []string
	// Sound is a bundled sound id, "default", or "none". Empty keeps it silent.
	// iOS plays the sound only while the screen is on.
	Sound string
	// RelevanceScore sets the order of Live Activities, from 0 to 100. The highest score shows
	// first in the Dynamic Island and on the Lock Screen. Nil omits it; a pointer to 0 sends 0.
	RelevanceScore *float32
}

func (in LiveActivityUpdateInput) toGenerated() generated.LiveActivityUpdateRequest {
	contentState := in.ContentState
	if !contentState.isSet() {
		contentState = LiveActivityContentStateInput{
			Title:   in.Title,
			Type:    in.Type,
			Message: in.Message,
			Icon:    in.Icon,
			Badge:   in.Badge,
		}
	}
	req := generated.LiveActivityUpdateRequest{
		ActivityId:   in.ActivityID,
		ContentState: *generated.NewContentStateUpdate(contentState.Title),
	}
	contentState.applyUpdate(&req.ContentState)
	if in.CurrentStep != 0 || in.currentStepSet {
		req.ContentState.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		req.ContentState.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		req.ContentState.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		req.ContentState.SetUpperLimit(in.UpperLimit)
	}
	applyTimerContentStateFields(
		&req.ContentState,
		in.DurationSeconds,
		in.durationSecondsSet,
		in.CountsDown,
		in.countsDownSet,
	)
	applyTimerDateContentStateFields(&req.ContentState, in.TimerStartAt, in.TimerEndAt)
	if in.Type != "" {
		req.ContentState.SetType(in.Type)
	}
	if in.Subtitle != "" {
		req.ContentState.SetSubtitle(in.Subtitle)
	}
	applyAlertContentStateFields(&req.ContentState, in.Message, in.Icon, in.Badge)
	if in.Color != "" {
		req.ContentState.SetColor(in.Color)
	}
	if in.StepColor != "" {
		req.ContentState.SetStepColor(in.StepColor)
	}
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		req.ContentState.SetNumberOfSteps(in.NumberOfSteps)
	}
	if len(in.Metrics) > 0 {
		req.ContentState.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	if in.Action != nil {
		req.SetAction(in.Action.toGenerated())
	}
	if in.SecondaryAction != nil {
		req.SetSecondaryAction(in.SecondaryAction.toGenerated())
	}
	if in.Tags != nil {
		req.SetTags(append([]string{}, in.Tags...))
	}
	if in.Sound != "" {
		req.SetSound(in.Sound)
	}
	if in.RelevanceScore != nil {
		req.SetRelevanceScore(*in.RelevanceScore)
	}
	return req
}

// WithNumberOfSteps forces inclusion of number_of_steps, including explicit zero.
func (in LiveActivityUpdateInput) WithNumberOfSteps(v int32) LiveActivityUpdateInput {
	in.NumberOfSteps = v
	in.numberOfStepsSet = true
	return in
}

func (in LiveActivityUpdateInput) WithCurrentStep(v int32) LiveActivityUpdateInput {
	in.CurrentStep = v
	in.currentStepSet = true
	return in
}

// WithPercentage forces inclusion of percentage, including explicit zero.
func (in LiveActivityUpdateInput) WithPercentage(v float32) LiveActivityUpdateInput {
	in.Percentage = v
	in.percentageSet = true
	return in
}

// WithValue forces inclusion of value, including explicit zero.
func (in LiveActivityUpdateInput) WithValue(v any) LiveActivityUpdateInput {
	in.Value = v
	in.valueSet = true
	return in
}

// WithUpperLimit forces inclusion of upper_limit, including explicit zero.
func (in LiveActivityUpdateInput) WithUpperLimit(v float32) LiveActivityUpdateInput {
	in.UpperLimit = v
	in.upperLimitSet = true
	return in
}

func (in LiveActivityUpdateInput) WithDurationSeconds(v float32) LiveActivityUpdateInput {
	in.DurationSeconds = v
	in.durationSecondsSet = true
	return in
}

func (in LiveActivityUpdateInput) WithCountsDown(v bool) LiveActivityUpdateInput {
	in.CountsDown = v
	in.countsDownSet = true
	return in
}

// WithTimerStartAt sets when the timer started. It can be in the past.
func (in LiveActivityUpdateInput) WithTimerStartAt(v time.Time) LiveActivityUpdateInput {
	in.TimerStartAt = v
	return in
}

// WithTimerEndAt sets when a countdown timer ends. Send it or DurationSeconds, not both.
func (in LiveActivityUpdateInput) WithTimerEndAt(v time.Time) LiveActivityUpdateInput {
	in.TimerEndAt = v
	return in
}

func (in LiveActivityUpdateInput) WithAction(v LiveActivityActionInput) LiveActivityUpdateInput {
	in.Action = &v
	return in
}

func (in LiveActivityUpdateInput) WithSecondaryAction(v LiveActivityActionInput) LiveActivityUpdateInput {
	in.SecondaryAction = &v
	return in
}

// LiveActivityEndInput is a handwritten DX input with plain optional values.
type LiveActivityEndInput struct {
	Metadata           map[string]any
	ActivityID         string
	ContentState       LiveActivityContentStateInput
	Title              string
	CurrentStep        int32
	Percentage         float32
	Value              any
	UpperLimit         float32
	DurationSeconds    float32
	CountsDown         bool
	Type               string
	Subtitle           string
	Message            string
	Icon               LiveActivityAlertIconInput
	Badge              LiveActivityAlertBadgeInput
	Color              string
	StepColor          string
	NumberOfSteps      int32
	AutoDismissMinutes int32
	Metrics            []generated.ActivityMetric
	Action             *LiveActivityActionInput
	SecondaryAction    *LiveActivityActionInput

	numberOfStepsSet      bool
	currentStepSet        bool
	percentageSet         bool
	valueSet              bool
	upperLimitSet         bool
	durationSecondsSet    bool
	countsDownSet         bool
	autoDismissMinutesSet bool
	Tags                  []string
	// Sound is a bundled sound id, "default", or "none". Empty keeps it silent.
	// iOS plays the sound only while the screen is on.
	Sound string
}

func (in LiveActivityEndInput) toGenerated() generated.LiveActivityEndRequest {
	contentState := in.ContentState
	if !contentState.isSet() {
		contentState = LiveActivityContentStateInput{
			Title:   in.Title,
			Type:    in.Type,
			Message: in.Message,
			Icon:    in.Icon,
			Badge:   in.Badge,
		}
	}
	req := generated.LiveActivityEndRequest{
		ActivityId:   in.ActivityID,
		ContentState: *generated.NewContentStateEnd(contentState.Title),
	}
	contentState.applyEnd(&req.ContentState)
	if in.CurrentStep != 0 || in.currentStepSet {
		req.ContentState.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		req.ContentState.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		req.ContentState.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		req.ContentState.SetUpperLimit(in.UpperLimit)
	}
	applyTimerContentStateFields(
		&req.ContentState,
		in.DurationSeconds,
		in.durationSecondsSet,
		in.CountsDown,
		in.countsDownSet,
	)
	if in.Type != "" {
		req.ContentState.SetType(in.Type)
	}
	if in.Subtitle != "" {
		req.ContentState.SetSubtitle(in.Subtitle)
	}
	applyAlertContentStateFields(&req.ContentState, in.Message, in.Icon, in.Badge)
	if in.Color != "" {
		req.ContentState.SetColor(in.Color)
	}
	if in.StepColor != "" {
		req.ContentState.SetStepColor(in.StepColor)
	}
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		req.ContentState.SetNumberOfSteps(in.NumberOfSteps)
	}
	if in.AutoDismissMinutes != 0 || in.autoDismissMinutesSet {
		req.ContentState.SetAutoDismissMinutes(in.AutoDismissMinutes)
	}
	if len(in.Metrics) > 0 {
		req.ContentState.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	if in.Action != nil {
		req.SetAction(in.Action.toGenerated())
	}
	if in.SecondaryAction != nil {
		req.SetSecondaryAction(in.SecondaryAction.toGenerated())
	}
	if in.Tags != nil {
		req.SetTags(append([]string{}, in.Tags...))
	}
	if in.Sound != "" {
		req.SetSound(in.Sound)
	}
	return req
}

// WithNumberOfSteps forces inclusion of number_of_steps, including explicit zero.
func (in LiveActivityEndInput) WithNumberOfSteps(v int32) LiveActivityEndInput {
	in.NumberOfSteps = v
	in.numberOfStepsSet = true
	return in
}

func (in LiveActivityEndInput) WithCurrentStep(v int32) LiveActivityEndInput {
	in.CurrentStep = v
	in.currentStepSet = true
	return in
}

// WithPercentage forces inclusion of percentage, including explicit zero.
func (in LiveActivityEndInput) WithPercentage(v float32) LiveActivityEndInput {
	in.Percentage = v
	in.percentageSet = true
	return in
}

// WithValue forces inclusion of value, including explicit zero.
func (in LiveActivityEndInput) WithValue(v any) LiveActivityEndInput {
	in.Value = v
	in.valueSet = true
	return in
}

// WithUpperLimit forces inclusion of upper_limit, including explicit zero.
func (in LiveActivityEndInput) WithUpperLimit(v float32) LiveActivityEndInput {
	in.UpperLimit = v
	in.upperLimitSet = true
	return in
}

func (in LiveActivityEndInput) WithDurationSeconds(v float32) LiveActivityEndInput {
	in.DurationSeconds = v
	in.durationSecondsSet = true
	return in
}

func (in LiveActivityEndInput) WithCountsDown(v bool) LiveActivityEndInput {
	in.CountsDown = v
	in.countsDownSet = true
	return in
}

// WithAutoDismissMinutes forces inclusion of auto_dismiss_minutes, including explicit zero.
func (in LiveActivityEndInput) WithAutoDismissMinutes(v int32) LiveActivityEndInput {
	in.AutoDismissMinutes = v
	in.autoDismissMinutesSet = true
	return in
}

func (in LiveActivityEndInput) WithAction(v LiveActivityActionInput) LiveActivityEndInput {
	in.Action = &v
	return in
}

func (in LiveActivityEndInput) WithSecondaryAction(v LiveActivityActionInput) LiveActivityEndInput {
	in.SecondaryAction = &v
	return in
}

// LiveActivityStreamInput is a handwritten DX input with plain optional values.
type LiveActivityStreamInput struct {
	Metadata        map[string]any
	ContentState    LiveActivityContentStateInput
	Title           string
	NumberOfSteps   int32
	CurrentStep     int32
	Percentage      float32
	Value           any
	UpperLimit      float32
	DurationSeconds float32
	CountsDown      bool
	TimerStartAt    time.Time
	TimerEndAt      time.Time
	Type            string
	Subtitle        string
	Message         string
	Icon            LiveActivityAlertIconInput
	Badge           LiveActivityAlertBadgeInput
	Color           string
	StepColor       string
	Metrics         []generated.ActivityMetric
	Action          *LiveActivityActionInput
	SecondaryAction *LiveActivityActionInput
	Alert           *generated.AlertPayload
	Channels        []string
	Tags            []string
	// Sound is a bundled sound id, "default", or "none". Empty plays the device's
	// Live Activities sound when the stream starts a Live Activity and keeps updates silent.
	// iOS plays an update sound only while the screen is on.
	Sound string
	// RelevanceScore sets the order of Live Activities, from 0 to 100. The highest score shows
	// first in the Dynamic Island and on the Lock Screen. Nil omits it; a pointer to 0 sends 0.
	RelevanceScore *float32
	// SendAt applies this start or update at this time, up to 30 days ahead.
	// Use it with LiveActivities.ScheduleStream. Zero sends now.
	SendAt time.Time
	// SendInSeconds applies this start or update this many seconds from now, from 1 to 2592000.
	// Use it with LiveActivities.ScheduleStream. Zero sends now. Set SendAt or SendInSeconds, not both.
	SendInSeconds int32

	numberOfStepsSet   bool
	currentStepSet     bool
	percentageSet      bool
	valueSet           bool
	upperLimitSet      bool
	durationSecondsSet bool
	countsDownSet      bool
}

func (in LiveActivityStreamInput) toGenerated() generated.LiveActivityStreamRequest {
	contentState := in.ContentState
	if !contentState.isSet() {
		contentState = LiveActivityContentStateInput{
			Title:   in.Title,
			Type:    in.Type,
			Message: in.Message,
			Icon:    in.Icon,
			Badge:   in.Badge,
		}
	}
	req := generated.LiveActivityStreamRequest{
		ContentState: *generated.NewStreamContentState(contentState.Title),
	}
	contentState.applyStream(&req.ContentState)
	if in.NumberOfSteps != 0 || in.numberOfStepsSet {
		req.ContentState.SetNumberOfSteps(in.NumberOfSteps)
	}
	if in.CurrentStep != 0 || in.currentStepSet {
		req.ContentState.SetCurrentStep(in.CurrentStep)
	}
	if in.Percentage != 0 || in.percentageSet {
		req.ContentState.SetPercentage(in.Percentage)
	}
	if in.Value != nil || in.valueSet {
		req.ContentState.SetValue(liveActivityValue(in.Value))
	}
	if in.UpperLimit != 0 || in.upperLimitSet {
		req.ContentState.SetUpperLimit(in.UpperLimit)
	}
	applyTimerContentStateFields(
		&req.ContentState,
		in.DurationSeconds,
		in.durationSecondsSet,
		in.CountsDown,
		in.countsDownSet,
	)
	applyTimerDateContentStateFields(&req.ContentState, in.TimerStartAt, in.TimerEndAt)
	if in.Type != "" {
		req.ContentState.SetType(in.Type)
	}
	if in.Subtitle != "" {
		req.ContentState.SetSubtitle(in.Subtitle)
	}
	applyAlertContentStateFields(&req.ContentState, in.Message, in.Icon, in.Badge)
	if in.Color != "" {
		req.ContentState.SetColor(in.Color)
	}
	if in.StepColor != "" {
		req.ContentState.SetStepColor(in.StepColor)
	}
	if len(in.Metrics) > 0 {
		req.ContentState.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
	}
	if in.Action != nil {
		req.SetAction(in.Action.toGenerated())
	}
	if in.SecondaryAction != nil {
		req.SetSecondaryAction(in.SecondaryAction.toGenerated())
	}
	if in.Alert != nil {
		req.SetAlert(*in.Alert)
	}
	if len(in.Channels) > 0 {
		req.SetTarget(generated.ChannelTarget{Channels: append([]string{}, in.Channels...)})
	}
	if in.Tags != nil {
		req.SetTags(append([]string{}, in.Tags...))
	}
	if in.Sound != "" {
		req.SetSound(in.Sound)
	}
	if in.RelevanceScore != nil {
		req.SetRelevanceScore(*in.RelevanceScore)
	}
	applyScheduleTiming(&req, in.SendAt, in.SendInSeconds)
	return req
}

func (in LiveActivityStreamInput) WithNumberOfSteps(v int32) LiveActivityStreamInput {
	in.NumberOfSteps = v
	in.numberOfStepsSet = true
	return in
}

func (in LiveActivityStreamInput) WithCurrentStep(v int32) LiveActivityStreamInput {
	in.CurrentStep = v
	in.currentStepSet = true
	return in
}

func (in LiveActivityStreamInput) WithPercentage(v float32) LiveActivityStreamInput {
	in.Percentage = v
	in.percentageSet = true
	return in
}

func (in LiveActivityStreamInput) WithValue(v any) LiveActivityStreamInput {
	in.Value = v
	in.valueSet = true
	return in
}

func (in LiveActivityStreamInput) WithUpperLimit(v float32) LiveActivityStreamInput {
	in.UpperLimit = v
	in.upperLimitSet = true
	return in
}

func (in LiveActivityStreamInput) WithDurationSeconds(v float32) LiveActivityStreamInput {
	in.DurationSeconds = v
	in.durationSecondsSet = true
	return in
}

func (in LiveActivityStreamInput) WithCountsDown(v bool) LiveActivityStreamInput {
	in.CountsDown = v
	in.countsDownSet = true
	return in
}

// WithTimerStartAt sets when the timer started. It can be in the past.
func (in LiveActivityStreamInput) WithTimerStartAt(v time.Time) LiveActivityStreamInput {
	in.TimerStartAt = v
	return in
}

// WithTimerEndAt sets when a countdown timer ends. Send it or DurationSeconds, not both.
func (in LiveActivityStreamInput) WithTimerEndAt(v time.Time) LiveActivityStreamInput {
	in.TimerEndAt = v
	return in
}

func (in LiveActivityStreamInput) WithAction(v LiveActivityActionInput) LiveActivityStreamInput {
	in.Action = &v
	return in
}

func (in LiveActivityStreamInput) WithSecondaryAction(v LiveActivityActionInput) LiveActivityStreamInput {
	in.SecondaryAction = &v
	return in
}

// LiveActivityStreamEndInput is an optional payload for ending a managed stream.
type LiveActivityStreamEndInput struct {
	Tags            []string
	Metadata        map[string]any
	ContentState    LiveActivityContentStateInput
	Title           string
	NumberOfSteps   int32
	CurrentStep     int32
	Percentage      float32
	Value           any
	UpperLimit      float32
	DurationSeconds float32
	CountsDown      bool
	TimerStartAt    time.Time
	TimerEndAt      time.Time
	Type            string
	Subtitle        string
	Message         string
	Icon            LiveActivityAlertIconInput
	Badge           LiveActivityAlertBadgeInput
	Color           string
	StepColor       string
	Metrics         []generated.ActivityMetric
	Action          *LiveActivityActionInput
	SecondaryAction *LiveActivityActionInput
	Alert           *generated.AlertPayload
	// Sound is a bundled sound id, "default", or "none". Empty keeps it silent.
	// iOS plays the sound only while the screen is on.
	Sound string
	// SendAt ends the stream at this time, up to 30 days ahead.
	// Use it with LiveActivities.ScheduleEndStream. Zero ends it now.
	SendAt time.Time
	// SendInSeconds ends the stream this many seconds from now, from 1 to 2592000.
	// Use it with LiveActivities.ScheduleEndStream. Zero ends it now. Set SendAt or SendInSeconds, not both.
	SendInSeconds int32

	numberOfStepsSet   bool
	currentStepSet     bool
	percentageSet      bool
	valueSet           bool
	upperLimitSet      bool
	durationSecondsSet bool
	countsDownSet      bool
}

func (in LiveActivityStreamEndInput) toGenerated() generated.LiveActivityStreamDeleteRequest {
	req := generated.NewLiveActivityStreamDeleteRequest()
	if in.Tags != nil {
		req.SetTags(in.Tags)
	}
	if in.Sound != "" {
		req.SetSound(in.Sound)
	}
	contentStateInput := in.ContentState
	if !contentStateInput.isSet() && in.Title != "" {
		contentStateInput = LiveActivityContentStateInput{
			Title:   in.Title,
			Type:    in.Type,
			Message: in.Message,
			Icon:    in.Icon,
			Badge:   in.Badge,
		}
	}
	if contentStateInput.isSet() {
		contentState := *generated.NewStreamContentState(contentStateInput.Title)
		contentStateInput.applyStream(&contentState)
		if in.NumberOfSteps != 0 || in.numberOfStepsSet {
			contentState.SetNumberOfSteps(in.NumberOfSteps)
		}
		if in.CurrentStep != 0 || in.currentStepSet {
			contentState.SetCurrentStep(in.CurrentStep)
		}
		if in.Percentage != 0 || in.percentageSet {
			contentState.SetPercentage(in.Percentage)
		}
		if in.Value != nil || in.valueSet {
			contentState.SetValue(liveActivityValue(in.Value))
		}
		if in.UpperLimit != 0 || in.upperLimitSet {
			contentState.SetUpperLimit(in.UpperLimit)
		}
		applyTimerContentStateFields(
			&contentState,
			in.DurationSeconds,
			in.durationSecondsSet,
			in.CountsDown,
			in.countsDownSet,
		)
		applyTimerDateContentStateFields(&contentState, in.TimerStartAt, in.TimerEndAt)
		if in.Type != "" {
			contentState.SetType(in.Type)
		}
		if in.Subtitle != "" {
			contentState.SetSubtitle(in.Subtitle)
		}
		applyAlertContentStateFields(&contentState, in.Message, in.Icon, in.Badge)
		if in.Color != "" {
			contentState.SetColor(in.Color)
		}
		if in.StepColor != "" {
			contentState.SetStepColor(in.StepColor)
		}
		if len(in.Metrics) > 0 {
			contentState.SetMetrics(append([]generated.ActivityMetric{}, in.Metrics...))
		}
		req.SetContentState(contentState)
	}
	if in.Action != nil {
		req.SetAction(in.Action.toGenerated())
	}
	if in.SecondaryAction != nil {
		req.SetSecondaryAction(in.SecondaryAction.toGenerated())
	}
	if in.Alert != nil {
		req.SetAlert(*in.Alert)
	}
	applyScheduleTiming(req, in.SendAt, in.SendInSeconds)
	return *req
}

func (in LiveActivityStreamEndInput) WithNumberOfSteps(v int32) LiveActivityStreamEndInput {
	in.NumberOfSteps = v
	in.numberOfStepsSet = true
	return in
}

func (in LiveActivityStreamEndInput) WithCurrentStep(v int32) LiveActivityStreamEndInput {
	in.CurrentStep = v
	in.currentStepSet = true
	return in
}

func (in LiveActivityStreamEndInput) WithPercentage(v float32) LiveActivityStreamEndInput {
	in.Percentage = v
	in.percentageSet = true
	return in
}

func (in LiveActivityStreamEndInput) WithValue(v any) LiveActivityStreamEndInput {
	in.Value = v
	in.valueSet = true
	return in
}

func (in LiveActivityStreamEndInput) WithUpperLimit(v float32) LiveActivityStreamEndInput {
	in.UpperLimit = v
	in.upperLimitSet = true
	return in
}

func (in LiveActivityStreamEndInput) WithDurationSeconds(v float32) LiveActivityStreamEndInput {
	in.DurationSeconds = v
	in.durationSecondsSet = true
	return in
}

func (in LiveActivityStreamEndInput) WithCountsDown(v bool) LiveActivityStreamEndInput {
	in.CountsDown = v
	in.countsDownSet = true
	return in
}

// WithTimerStartAt sets when the timer started. It can be in the past.
func (in LiveActivityStreamEndInput) WithTimerStartAt(v time.Time) LiveActivityStreamEndInput {
	in.TimerStartAt = v
	return in
}

// WithTimerEndAt sets when a countdown timer ends. Send it or DurationSeconds, not both.
func (in LiveActivityStreamEndInput) WithTimerEndAt(v time.Time) LiveActivityStreamEndInput {
	in.TimerEndAt = v
	return in
}

func (in LiveActivityStreamEndInput) WithAction(v LiveActivityActionInput) LiveActivityStreamEndInput {
	in.Action = &v
	return in
}

func (in LiveActivityStreamEndInput) WithSecondaryAction(v LiveActivityActionInput) LiveActivityStreamEndInput {
	in.SecondaryAction = &v
	return in
}

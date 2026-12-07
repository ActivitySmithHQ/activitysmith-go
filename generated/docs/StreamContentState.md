# StreamContentState

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** | Title shown on the Live Activity. Send an empty string to show no title. | 
**Subtitle** | Pointer to **string** |  | [optional] 
**NumberOfSteps** | Pointer to **int32** | Use for segmented_progress. | [optional] 
**CurrentStep** | Pointer to **int32** | Use for segmented_progress. Set 0 when no segment is complete yet. Must be less than or equal to number_of_steps when number_of_steps is provided. | [optional] 
**Percentage** | Pointer to **float32** | Use for progress. Takes precedence over value/upper_limit if both are provided. | [optional] 
**Value** | Pointer to [**LiveActivityValue**](LiveActivityValue.md) | For type&#x3D;value, the required prominent readout (string or finite number); strings preserve exact formatting. For progress, a numeric progress value used with upper_limit. | [optional] 
**UpperLimit** | Pointer to **float32** | Maximum progress value. Use with value for progress. | [optional] 
**DurationSeconds** | Pointer to **float32** | Timer duration in seconds. For type&#x3D;timer, send duration_seconds to start or reset the timer window, counted from timer_start_at when you send it. Omit it on later stream updates to preserve the existing timer window. | [optional] 
**TimerStartAt** | Pointer to **time.Time** | Use with type&#x3D;timer. ISO 8601 date and time when the timer started. It can be in the past, so a countdown that started earlier shows the time already gone in its progress bar. Defaults to the request time. Must not be in the future. | [optional] 
**TimerEndAt** | Pointer to **time.Time** | Use with type&#x3D;timer. ISO 8601 date and time when the countdown ends. Must be after timer_start_at, or in the future when timer_start_at is omitted. Send duration_seconds or timer_end_at, not both. On later stream updates, send timer_end_at alone to move the end and keep the current start. | [optional] 
**CountsDown** | Pointer to **bool** | Use with type&#x3D;timer. When true or omitted, the timer counts down from duration_seconds. Set false for an elapsed timer; omit duration_seconds for an open-ended elapsed timer. | [optional] [default to true]
**IsRunning** | Pointer to **bool** | Use with type&#x3D;timer. Defaults to true. Set false to pause/freeze via API; set true on a paused timer to resume. | [optional] [default to true]
**Type** | Pointer to **string** | Required on the first PUT or whenever the stream cannot infer the current activity type. | [optional] 
**Color** | Pointer to **string** | Optional. Accent color for progress, segmented_progress, metrics, timer, and value Live Activities. For Alert Live Activities, this tints action and secondary_action buttons when included. | [optional] 
**StepColor** | Pointer to **string** | Optional. Overrides color for the current step. Only applies to segmented_progress. | [optional] 
**StepColors** | Pointer to **[]string** | Optional. Colors for completed steps. With segmented_progress, send at least current_step colors and at most number_of_steps. Only the first current_step colors are shown. | [optional] 
**Metrics** | Pointer to [**[]ActivityMetric**](ActivityMetric.md) | Use for metrics and stats activities. | [optional] 
**Message** | Pointer to **string** | Required for type&#x3D;alert. | [optional] 
**Icon** | Pointer to [**LiveActivityAlertIcon**](LiveActivityAlertIcon.md) | Optional SF Symbol icon. Supported by alert, progress, segmented_progress, metrics, stats, timer, and value. | [optional] 
**Badge** | Pointer to [**LiveActivityAlertBadge**](LiveActivityAlertBadge.md) | Optional badge. Supported by alert, progress, segmented_progress, and value. | [optional] 
**AutoDismissSeconds** | Pointer to **int32** | Optional. Seconds before the ended Live Activity is dismissed. | [optional] 
**AutoDismissMinutes** | Pointer to **int32** | Optional. Minutes before the ended Live Activity is dismissed. | [optional] 

## Methods

### NewStreamContentState

`func NewStreamContentState(title string, ) *StreamContentState`

NewStreamContentState instantiates a new StreamContentState object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamContentStateWithDefaults

`func NewStreamContentStateWithDefaults() *StreamContentState`

NewStreamContentStateWithDefaults instantiates a new StreamContentState object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *StreamContentState) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *StreamContentState) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *StreamContentState) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetSubtitle

`func (o *StreamContentState) GetSubtitle() string`

GetSubtitle returns the Subtitle field if non-nil, zero value otherwise.

### GetSubtitleOk

`func (o *StreamContentState) GetSubtitleOk() (*string, bool)`

GetSubtitleOk returns a tuple with the Subtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitle

`func (o *StreamContentState) SetSubtitle(v string)`

SetSubtitle sets Subtitle field to given value.

### HasSubtitle

`func (o *StreamContentState) HasSubtitle() bool`

HasSubtitle returns a boolean if a field has been set.

### GetNumberOfSteps

`func (o *StreamContentState) GetNumberOfSteps() int32`

GetNumberOfSteps returns the NumberOfSteps field if non-nil, zero value otherwise.

### GetNumberOfStepsOk

`func (o *StreamContentState) GetNumberOfStepsOk() (*int32, bool)`

GetNumberOfStepsOk returns a tuple with the NumberOfSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfSteps

`func (o *StreamContentState) SetNumberOfSteps(v int32)`

SetNumberOfSteps sets NumberOfSteps field to given value.

### HasNumberOfSteps

`func (o *StreamContentState) HasNumberOfSteps() bool`

HasNumberOfSteps returns a boolean if a field has been set.

### GetCurrentStep

`func (o *StreamContentState) GetCurrentStep() int32`

GetCurrentStep returns the CurrentStep field if non-nil, zero value otherwise.

### GetCurrentStepOk

`func (o *StreamContentState) GetCurrentStepOk() (*int32, bool)`

GetCurrentStepOk returns a tuple with the CurrentStep field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentStep

`func (o *StreamContentState) SetCurrentStep(v int32)`

SetCurrentStep sets CurrentStep field to given value.

### HasCurrentStep

`func (o *StreamContentState) HasCurrentStep() bool`

HasCurrentStep returns a boolean if a field has been set.

### GetPercentage

`func (o *StreamContentState) GetPercentage() float32`

GetPercentage returns the Percentage field if non-nil, zero value otherwise.

### GetPercentageOk

`func (o *StreamContentState) GetPercentageOk() (*float32, bool)`

GetPercentageOk returns a tuple with the Percentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentage

`func (o *StreamContentState) SetPercentage(v float32)`

SetPercentage sets Percentage field to given value.

### HasPercentage

`func (o *StreamContentState) HasPercentage() bool`

HasPercentage returns a boolean if a field has been set.

### GetValue

`func (o *StreamContentState) GetValue() LiveActivityValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *StreamContentState) GetValueOk() (*LiveActivityValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *StreamContentState) SetValue(v LiveActivityValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *StreamContentState) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetUpperLimit

`func (o *StreamContentState) GetUpperLimit() float32`

GetUpperLimit returns the UpperLimit field if non-nil, zero value otherwise.

### GetUpperLimitOk

`func (o *StreamContentState) GetUpperLimitOk() (*float32, bool)`

GetUpperLimitOk returns a tuple with the UpperLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperLimit

`func (o *StreamContentState) SetUpperLimit(v float32)`

SetUpperLimit sets UpperLimit field to given value.

### HasUpperLimit

`func (o *StreamContentState) HasUpperLimit() bool`

HasUpperLimit returns a boolean if a field has been set.

### GetDurationSeconds

`func (o *StreamContentState) GetDurationSeconds() float32`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *StreamContentState) GetDurationSecondsOk() (*float32, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *StreamContentState) SetDurationSeconds(v float32)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *StreamContentState) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.

### GetTimerStartAt

`func (o *StreamContentState) GetTimerStartAt() time.Time`

GetTimerStartAt returns the TimerStartAt field if non-nil, zero value otherwise.

### GetTimerStartAtOk

`func (o *StreamContentState) GetTimerStartAtOk() (*time.Time, bool)`

GetTimerStartAtOk returns a tuple with the TimerStartAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimerStartAt

`func (o *StreamContentState) SetTimerStartAt(v time.Time)`

SetTimerStartAt sets TimerStartAt field to given value.

### HasTimerStartAt

`func (o *StreamContentState) HasTimerStartAt() bool`

HasTimerStartAt returns a boolean if a field has been set.

### GetTimerEndAt

`func (o *StreamContentState) GetTimerEndAt() time.Time`

GetTimerEndAt returns the TimerEndAt field if non-nil, zero value otherwise.

### GetTimerEndAtOk

`func (o *StreamContentState) GetTimerEndAtOk() (*time.Time, bool)`

GetTimerEndAtOk returns a tuple with the TimerEndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimerEndAt

`func (o *StreamContentState) SetTimerEndAt(v time.Time)`

SetTimerEndAt sets TimerEndAt field to given value.

### HasTimerEndAt

`func (o *StreamContentState) HasTimerEndAt() bool`

HasTimerEndAt returns a boolean if a field has been set.

### GetCountsDown

`func (o *StreamContentState) GetCountsDown() bool`

GetCountsDown returns the CountsDown field if non-nil, zero value otherwise.

### GetCountsDownOk

`func (o *StreamContentState) GetCountsDownOk() (*bool, bool)`

GetCountsDownOk returns a tuple with the CountsDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountsDown

`func (o *StreamContentState) SetCountsDown(v bool)`

SetCountsDown sets CountsDown field to given value.

### HasCountsDown

`func (o *StreamContentState) HasCountsDown() bool`

HasCountsDown returns a boolean if a field has been set.

### GetIsRunning

`func (o *StreamContentState) GetIsRunning() bool`

GetIsRunning returns the IsRunning field if non-nil, zero value otherwise.

### GetIsRunningOk

`func (o *StreamContentState) GetIsRunningOk() (*bool, bool)`

GetIsRunningOk returns a tuple with the IsRunning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRunning

`func (o *StreamContentState) SetIsRunning(v bool)`

SetIsRunning sets IsRunning field to given value.

### HasIsRunning

`func (o *StreamContentState) HasIsRunning() bool`

HasIsRunning returns a boolean if a field has been set.

### GetType

`func (o *StreamContentState) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *StreamContentState) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *StreamContentState) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *StreamContentState) HasType() bool`

HasType returns a boolean if a field has been set.

### GetColor

`func (o *StreamContentState) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *StreamContentState) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *StreamContentState) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *StreamContentState) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetStepColor

`func (o *StreamContentState) GetStepColor() string`

GetStepColor returns the StepColor field if non-nil, zero value otherwise.

### GetStepColorOk

`func (o *StreamContentState) GetStepColorOk() (*string, bool)`

GetStepColorOk returns a tuple with the StepColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColor

`func (o *StreamContentState) SetStepColor(v string)`

SetStepColor sets StepColor field to given value.

### HasStepColor

`func (o *StreamContentState) HasStepColor() bool`

HasStepColor returns a boolean if a field has been set.

### GetStepColors

`func (o *StreamContentState) GetStepColors() []string`

GetStepColors returns the StepColors field if non-nil, zero value otherwise.

### GetStepColorsOk

`func (o *StreamContentState) GetStepColorsOk() (*[]string, bool)`

GetStepColorsOk returns a tuple with the StepColors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColors

`func (o *StreamContentState) SetStepColors(v []string)`

SetStepColors sets StepColors field to given value.

### HasStepColors

`func (o *StreamContentState) HasStepColors() bool`

HasStepColors returns a boolean if a field has been set.

### GetMetrics

`func (o *StreamContentState) GetMetrics() []ActivityMetric`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *StreamContentState) GetMetricsOk() (*[]ActivityMetric, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *StreamContentState) SetMetrics(v []ActivityMetric)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *StreamContentState) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetMessage

`func (o *StreamContentState) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *StreamContentState) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *StreamContentState) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *StreamContentState) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetIcon

`func (o *StreamContentState) GetIcon() LiveActivityAlertIcon`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *StreamContentState) GetIconOk() (*LiveActivityAlertIcon, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *StreamContentState) SetIcon(v LiveActivityAlertIcon)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *StreamContentState) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetBadge

`func (o *StreamContentState) GetBadge() LiveActivityAlertBadge`

GetBadge returns the Badge field if non-nil, zero value otherwise.

### GetBadgeOk

`func (o *StreamContentState) GetBadgeOk() (*LiveActivityAlertBadge, bool)`

GetBadgeOk returns a tuple with the Badge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadge

`func (o *StreamContentState) SetBadge(v LiveActivityAlertBadge)`

SetBadge sets Badge field to given value.

### HasBadge

`func (o *StreamContentState) HasBadge() bool`

HasBadge returns a boolean if a field has been set.

### GetAutoDismissSeconds

`func (o *StreamContentState) GetAutoDismissSeconds() int32`

GetAutoDismissSeconds returns the AutoDismissSeconds field if non-nil, zero value otherwise.

### GetAutoDismissSecondsOk

`func (o *StreamContentState) GetAutoDismissSecondsOk() (*int32, bool)`

GetAutoDismissSecondsOk returns a tuple with the AutoDismissSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoDismissSeconds

`func (o *StreamContentState) SetAutoDismissSeconds(v int32)`

SetAutoDismissSeconds sets AutoDismissSeconds field to given value.

### HasAutoDismissSeconds

`func (o *StreamContentState) HasAutoDismissSeconds() bool`

HasAutoDismissSeconds returns a boolean if a field has been set.

### GetAutoDismissMinutes

`func (o *StreamContentState) GetAutoDismissMinutes() int32`

GetAutoDismissMinutes returns the AutoDismissMinutes field if non-nil, zero value otherwise.

### GetAutoDismissMinutesOk

`func (o *StreamContentState) GetAutoDismissMinutesOk() (*int32, bool)`

GetAutoDismissMinutesOk returns a tuple with the AutoDismissMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoDismissMinutes

`func (o *StreamContentState) SetAutoDismissMinutes(v int32)`

SetAutoDismissMinutes sets AutoDismissMinutes field to given value.

### HasAutoDismissMinutes

`func (o *StreamContentState) HasAutoDismissMinutes() bool`

HasAutoDismissMinutes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



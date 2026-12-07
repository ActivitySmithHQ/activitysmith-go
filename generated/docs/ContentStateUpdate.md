# ContentStateUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** | Title shown on the Live Activity. Send an empty string to show no title. | 
**Subtitle** | Pointer to **string** |  | [optional] 
**NumberOfSteps** | Pointer to **int32** | Total number of steps. Use for type&#x3D;segmented_progress. Optional on update, and safe to change if the workflow gains or loses steps. | [optional] 
**CurrentStep** | Pointer to **int32** | Current completed step count. Use for type&#x3D;segmented_progress. Set 0 when no segment is complete yet. Must be less than or equal to number_of_steps when number_of_steps is provided. | [optional] 
**Percentage** | Pointer to **float32** | Progress percentage (0–100). Use for type&#x3D;progress. Takes precedence over value/upper_limit if both are provided. | [optional] 
**Value** | Pointer to [**LiveActivityValue**](LiveActivityValue.md) | For type&#x3D;value, the required prominent readout (string or finite number); strings preserve exact formatting. For type&#x3D;progress, a numeric progress value used with upper_limit. | [optional] 
**UpperLimit** | Pointer to **float32** | Maximum progress value. Use with value for type&#x3D;progress. | [optional] 
**DurationSeconds** | Pointer to **float32** | Timer duration in seconds. For type&#x3D;timer, sending duration_seconds resets the timer window from the update request time, or from timer_start_at when you send it. Omit it to preserve the existing timer window. | [optional] 
**TimerStartAt** | Pointer to **time.Time** | Use with type&#x3D;timer. ISO 8601 date and time when the timer started. It can be in the past, so a countdown that started earlier shows the time already gone in its progress bar. Defaults to the request time. Must not be in the future. | [optional] 
**TimerEndAt** | Pointer to **time.Time** | Use with type&#x3D;timer. ISO 8601 date and time when the countdown ends. Must be after timer_start_at, or in the future when timer_start_at is omitted. Send duration_seconds or timer_end_at, not both. Send timer_end_at alone to move the end and keep the current start. | [optional] 
**CountsDown** | Pointer to **bool** | Use with type&#x3D;timer. When true or omitted, the timer counts down from duration_seconds. Set false for an elapsed timer; omit duration_seconds for an open-ended elapsed timer. | [optional] [default to true]
**IsRunning** | Pointer to **bool** | Use with type&#x3D;timer. Defaults to true. Set false to pause/freeze via API; set true on a paused timer to resume. | [optional] [default to true]
**Metrics** | Pointer to [**[]ActivityMetric**](ActivityMetric.md) | Use for type&#x3D;metrics or type&#x3D;stats. | [optional] 
**Message** | Pointer to **string** | Alert message. Use for type&#x3D;alert. | [optional] 
**Icon** | Pointer to [**LiveActivityAlertIcon**](LiveActivityAlertIcon.md) | Optional SF Symbol icon. Supported by alert, progress, segmented_progress, metrics, stats, timer, and value. | [optional] 
**Badge** | Pointer to [**LiveActivityAlertBadge**](LiveActivityAlertBadge.md) | Optional badge. Supported by alert, progress, segmented_progress, and value. | [optional] 
**Type** | Pointer to **string** | Optional. When omitted, the API uses the existing Live Activity type. | [optional] 
**Color** | Pointer to **string** | Optional. Accent color for progress, segmented_progress, metrics, timer, and value Live Activities. For Alert Live Activities, this tints action and secondary_action buttons when included. | [optional] 
**StepColor** | Pointer to **string** | Optional. Overrides color for the current step. Only applies to type&#x3D;segmented_progress. | [optional] 
**StepColors** | Pointer to **[]string** | Optional. Colors for completed steps. With segmented_progress, send at least current_step colors and at most number_of_steps. Only the first current_step colors are shown. | [optional] 

## Methods

### NewContentStateUpdate

`func NewContentStateUpdate(title string, ) *ContentStateUpdate`

NewContentStateUpdate instantiates a new ContentStateUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContentStateUpdateWithDefaults

`func NewContentStateUpdateWithDefaults() *ContentStateUpdate`

NewContentStateUpdateWithDefaults instantiates a new ContentStateUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ContentStateUpdate) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ContentStateUpdate) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ContentStateUpdate) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetSubtitle

`func (o *ContentStateUpdate) GetSubtitle() string`

GetSubtitle returns the Subtitle field if non-nil, zero value otherwise.

### GetSubtitleOk

`func (o *ContentStateUpdate) GetSubtitleOk() (*string, bool)`

GetSubtitleOk returns a tuple with the Subtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitle

`func (o *ContentStateUpdate) SetSubtitle(v string)`

SetSubtitle sets Subtitle field to given value.

### HasSubtitle

`func (o *ContentStateUpdate) HasSubtitle() bool`

HasSubtitle returns a boolean if a field has been set.

### GetNumberOfSteps

`func (o *ContentStateUpdate) GetNumberOfSteps() int32`

GetNumberOfSteps returns the NumberOfSteps field if non-nil, zero value otherwise.

### GetNumberOfStepsOk

`func (o *ContentStateUpdate) GetNumberOfStepsOk() (*int32, bool)`

GetNumberOfStepsOk returns a tuple with the NumberOfSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfSteps

`func (o *ContentStateUpdate) SetNumberOfSteps(v int32)`

SetNumberOfSteps sets NumberOfSteps field to given value.

### HasNumberOfSteps

`func (o *ContentStateUpdate) HasNumberOfSteps() bool`

HasNumberOfSteps returns a boolean if a field has been set.

### GetCurrentStep

`func (o *ContentStateUpdate) GetCurrentStep() int32`

GetCurrentStep returns the CurrentStep field if non-nil, zero value otherwise.

### GetCurrentStepOk

`func (o *ContentStateUpdate) GetCurrentStepOk() (*int32, bool)`

GetCurrentStepOk returns a tuple with the CurrentStep field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentStep

`func (o *ContentStateUpdate) SetCurrentStep(v int32)`

SetCurrentStep sets CurrentStep field to given value.

### HasCurrentStep

`func (o *ContentStateUpdate) HasCurrentStep() bool`

HasCurrentStep returns a boolean if a field has been set.

### GetPercentage

`func (o *ContentStateUpdate) GetPercentage() float32`

GetPercentage returns the Percentage field if non-nil, zero value otherwise.

### GetPercentageOk

`func (o *ContentStateUpdate) GetPercentageOk() (*float32, bool)`

GetPercentageOk returns a tuple with the Percentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentage

`func (o *ContentStateUpdate) SetPercentage(v float32)`

SetPercentage sets Percentage field to given value.

### HasPercentage

`func (o *ContentStateUpdate) HasPercentage() bool`

HasPercentage returns a boolean if a field has been set.

### GetValue

`func (o *ContentStateUpdate) GetValue() LiveActivityValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ContentStateUpdate) GetValueOk() (*LiveActivityValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ContentStateUpdate) SetValue(v LiveActivityValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *ContentStateUpdate) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetUpperLimit

`func (o *ContentStateUpdate) GetUpperLimit() float32`

GetUpperLimit returns the UpperLimit field if non-nil, zero value otherwise.

### GetUpperLimitOk

`func (o *ContentStateUpdate) GetUpperLimitOk() (*float32, bool)`

GetUpperLimitOk returns a tuple with the UpperLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperLimit

`func (o *ContentStateUpdate) SetUpperLimit(v float32)`

SetUpperLimit sets UpperLimit field to given value.

### HasUpperLimit

`func (o *ContentStateUpdate) HasUpperLimit() bool`

HasUpperLimit returns a boolean if a field has been set.

### GetDurationSeconds

`func (o *ContentStateUpdate) GetDurationSeconds() float32`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *ContentStateUpdate) GetDurationSecondsOk() (*float32, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *ContentStateUpdate) SetDurationSeconds(v float32)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *ContentStateUpdate) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.

### GetTimerStartAt

`func (o *ContentStateUpdate) GetTimerStartAt() time.Time`

GetTimerStartAt returns the TimerStartAt field if non-nil, zero value otherwise.

### GetTimerStartAtOk

`func (o *ContentStateUpdate) GetTimerStartAtOk() (*time.Time, bool)`

GetTimerStartAtOk returns a tuple with the TimerStartAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimerStartAt

`func (o *ContentStateUpdate) SetTimerStartAt(v time.Time)`

SetTimerStartAt sets TimerStartAt field to given value.

### HasTimerStartAt

`func (o *ContentStateUpdate) HasTimerStartAt() bool`

HasTimerStartAt returns a boolean if a field has been set.

### GetTimerEndAt

`func (o *ContentStateUpdate) GetTimerEndAt() time.Time`

GetTimerEndAt returns the TimerEndAt field if non-nil, zero value otherwise.

### GetTimerEndAtOk

`func (o *ContentStateUpdate) GetTimerEndAtOk() (*time.Time, bool)`

GetTimerEndAtOk returns a tuple with the TimerEndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimerEndAt

`func (o *ContentStateUpdate) SetTimerEndAt(v time.Time)`

SetTimerEndAt sets TimerEndAt field to given value.

### HasTimerEndAt

`func (o *ContentStateUpdate) HasTimerEndAt() bool`

HasTimerEndAt returns a boolean if a field has been set.

### GetCountsDown

`func (o *ContentStateUpdate) GetCountsDown() bool`

GetCountsDown returns the CountsDown field if non-nil, zero value otherwise.

### GetCountsDownOk

`func (o *ContentStateUpdate) GetCountsDownOk() (*bool, bool)`

GetCountsDownOk returns a tuple with the CountsDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountsDown

`func (o *ContentStateUpdate) SetCountsDown(v bool)`

SetCountsDown sets CountsDown field to given value.

### HasCountsDown

`func (o *ContentStateUpdate) HasCountsDown() bool`

HasCountsDown returns a boolean if a field has been set.

### GetIsRunning

`func (o *ContentStateUpdate) GetIsRunning() bool`

GetIsRunning returns the IsRunning field if non-nil, zero value otherwise.

### GetIsRunningOk

`func (o *ContentStateUpdate) GetIsRunningOk() (*bool, bool)`

GetIsRunningOk returns a tuple with the IsRunning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRunning

`func (o *ContentStateUpdate) SetIsRunning(v bool)`

SetIsRunning sets IsRunning field to given value.

### HasIsRunning

`func (o *ContentStateUpdate) HasIsRunning() bool`

HasIsRunning returns a boolean if a field has been set.

### GetMetrics

`func (o *ContentStateUpdate) GetMetrics() []ActivityMetric`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *ContentStateUpdate) GetMetricsOk() (*[]ActivityMetric, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *ContentStateUpdate) SetMetrics(v []ActivityMetric)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *ContentStateUpdate) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetMessage

`func (o *ContentStateUpdate) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ContentStateUpdate) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ContentStateUpdate) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *ContentStateUpdate) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetIcon

`func (o *ContentStateUpdate) GetIcon() LiveActivityAlertIcon`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *ContentStateUpdate) GetIconOk() (*LiveActivityAlertIcon, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *ContentStateUpdate) SetIcon(v LiveActivityAlertIcon)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *ContentStateUpdate) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetBadge

`func (o *ContentStateUpdate) GetBadge() LiveActivityAlertBadge`

GetBadge returns the Badge field if non-nil, zero value otherwise.

### GetBadgeOk

`func (o *ContentStateUpdate) GetBadgeOk() (*LiveActivityAlertBadge, bool)`

GetBadgeOk returns a tuple with the Badge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadge

`func (o *ContentStateUpdate) SetBadge(v LiveActivityAlertBadge)`

SetBadge sets Badge field to given value.

### HasBadge

`func (o *ContentStateUpdate) HasBadge() bool`

HasBadge returns a boolean if a field has been set.

### GetType

`func (o *ContentStateUpdate) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContentStateUpdate) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContentStateUpdate) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ContentStateUpdate) HasType() bool`

HasType returns a boolean if a field has been set.

### GetColor

`func (o *ContentStateUpdate) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *ContentStateUpdate) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *ContentStateUpdate) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *ContentStateUpdate) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetStepColor

`func (o *ContentStateUpdate) GetStepColor() string`

GetStepColor returns the StepColor field if non-nil, zero value otherwise.

### GetStepColorOk

`func (o *ContentStateUpdate) GetStepColorOk() (*string, bool)`

GetStepColorOk returns a tuple with the StepColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColor

`func (o *ContentStateUpdate) SetStepColor(v string)`

SetStepColor sets StepColor field to given value.

### HasStepColor

`func (o *ContentStateUpdate) HasStepColor() bool`

HasStepColor returns a boolean if a field has been set.

### GetStepColors

`func (o *ContentStateUpdate) GetStepColors() []string`

GetStepColors returns the StepColors field if non-nil, zero value otherwise.

### GetStepColorsOk

`func (o *ContentStateUpdate) GetStepColorsOk() (*[]string, bool)`

GetStepColorsOk returns a tuple with the StepColors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColors

`func (o *ContentStateUpdate) SetStepColors(v []string)`

SetStepColors sets StepColors field to given value.

### HasStepColors

`func (o *ContentStateUpdate) HasStepColors() bool`

HasStepColors returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



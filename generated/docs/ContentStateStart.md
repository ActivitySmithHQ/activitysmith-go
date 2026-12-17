# ContentStateStart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** | Title shown on the Live Activity. Send an empty string to show no title. | 
**Subtitle** | Pointer to **string** |  | [optional] 
**NumberOfSteps** | Pointer to **int32** | Total number of steps. Use for type&#x3D;segmented_progress. This value can be increased or decreased later when updating or ending the same activity. | [optional] 
**CurrentStep** | Pointer to **int32** | Current completed step count. Use for type&#x3D;segmented_progress. Set 0 when the activity has started but no segment is complete yet. Must be less than or equal to number_of_steps. | [optional] 
**Percentage** | Pointer to **float32** | Progress percentage (0–100). Use for type&#x3D;progress. Takes precedence over value/upper_limit if both are provided. | [optional] 
**Value** | Pointer to [**LiveActivityValue**](LiveActivityValue.md) | For type&#x3D;value, the required prominent readout (string or finite number); strings preserve exact formatting. For type&#x3D;progress, a numeric progress value used with upper_limit. | [optional] 
**UpperLimit** | Pointer to **float32** | Maximum progress value. Use with value for type&#x3D;progress. | [optional] 
**DurationSeconds** | Pointer to **float32** | Timer duration in seconds. For type&#x3D;timer countdowns, required on start when counts_down is true or omitted, unless you send timer_end_at. Counts from timer_start_at when you send it. | [optional] 
**TimerStartAt** | Pointer to **time.Time** | Use with type&#x3D;timer. ISO 8601 date and time when the timer started. It can be in the past, so a countdown that started earlier shows the time already gone in its progress bar. Defaults to the request time. Must not be in the future. | [optional] 
**TimerEndAt** | Pointer to **time.Time** | Use with type&#x3D;timer. ISO 8601 date and time when the countdown ends. Must be after timer_start_at, or in the future when timer_start_at is omitted. Send duration_seconds or timer_end_at, not both. | [optional] 
**CountsDown** | Pointer to **bool** | Use with type&#x3D;timer. When true or omitted, the timer counts down from duration_seconds. Set false for an elapsed timer; omit duration_seconds for an open-ended elapsed timer. | [optional] [default to true]
**IsRunning** | Pointer to **bool** | Use with type&#x3D;timer. Defaults to true. Set false to pause/freeze via API; set true on a paused timer to resume. | [optional] [default to true]
**Metrics** | Pointer to [**[]ActivityMetric**](ActivityMetric.md) | Use for type&#x3D;metrics or type&#x3D;stats. | [optional] 
**Message** | Pointer to **string** | Required for type&#x3D;alert. | [optional] 
**Icon** | Pointer to [**LiveActivityAlertIcon**](LiveActivityAlertIcon.md) | Optional SF Symbol icon. Supported by alert, progress, segmented_progress, metrics, stats, timer, and value. | [optional] 
**Badge** | Pointer to [**LiveActivityAlertBadge**](LiveActivityAlertBadge.md) | Optional badge. Supported by alert, progress, segmented_progress, and value. | [optional] 
**Type** | **string** |  | 
**Color** | Pointer to **string** | Optional. Accent color for progress, segmented_progress, metrics, timer, and value Live Activities. For Alert Live Activities, this tints action and secondary_action buttons when included. | [optional] 
**StepColor** | Pointer to **string** | Optional. Overrides color for the current step. Only applies to type&#x3D;segmented_progress. | [optional] 
**StepColors** | Pointer to **[]string** | Optional. Colors for completed steps. With segmented_progress, send at least current_step colors and at most number_of_steps. Only the first current_step colors are shown. | [optional] 

## Methods

### NewContentStateStart

`func NewContentStateStart(title string, type_ string, ) *ContentStateStart`

NewContentStateStart instantiates a new ContentStateStart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContentStateStartWithDefaults

`func NewContentStateStartWithDefaults() *ContentStateStart`

NewContentStateStartWithDefaults instantiates a new ContentStateStart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ContentStateStart) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ContentStateStart) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ContentStateStart) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetSubtitle

`func (o *ContentStateStart) GetSubtitle() string`

GetSubtitle returns the Subtitle field if non-nil, zero value otherwise.

### GetSubtitleOk

`func (o *ContentStateStart) GetSubtitleOk() (*string, bool)`

GetSubtitleOk returns a tuple with the Subtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitle

`func (o *ContentStateStart) SetSubtitle(v string)`

SetSubtitle sets Subtitle field to given value.

### HasSubtitle

`func (o *ContentStateStart) HasSubtitle() bool`

HasSubtitle returns a boolean if a field has been set.

### GetNumberOfSteps

`func (o *ContentStateStart) GetNumberOfSteps() int32`

GetNumberOfSteps returns the NumberOfSteps field if non-nil, zero value otherwise.

### GetNumberOfStepsOk

`func (o *ContentStateStart) GetNumberOfStepsOk() (*int32, bool)`

GetNumberOfStepsOk returns a tuple with the NumberOfSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfSteps

`func (o *ContentStateStart) SetNumberOfSteps(v int32)`

SetNumberOfSteps sets NumberOfSteps field to given value.

### HasNumberOfSteps

`func (o *ContentStateStart) HasNumberOfSteps() bool`

HasNumberOfSteps returns a boolean if a field has been set.

### GetCurrentStep

`func (o *ContentStateStart) GetCurrentStep() int32`

GetCurrentStep returns the CurrentStep field if non-nil, zero value otherwise.

### GetCurrentStepOk

`func (o *ContentStateStart) GetCurrentStepOk() (*int32, bool)`

GetCurrentStepOk returns a tuple with the CurrentStep field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentStep

`func (o *ContentStateStart) SetCurrentStep(v int32)`

SetCurrentStep sets CurrentStep field to given value.

### HasCurrentStep

`func (o *ContentStateStart) HasCurrentStep() bool`

HasCurrentStep returns a boolean if a field has been set.

### GetPercentage

`func (o *ContentStateStart) GetPercentage() float32`

GetPercentage returns the Percentage field if non-nil, zero value otherwise.

### GetPercentageOk

`func (o *ContentStateStart) GetPercentageOk() (*float32, bool)`

GetPercentageOk returns a tuple with the Percentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentage

`func (o *ContentStateStart) SetPercentage(v float32)`

SetPercentage sets Percentage field to given value.

### HasPercentage

`func (o *ContentStateStart) HasPercentage() bool`

HasPercentage returns a boolean if a field has been set.

### GetValue

`func (o *ContentStateStart) GetValue() LiveActivityValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ContentStateStart) GetValueOk() (*LiveActivityValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ContentStateStart) SetValue(v LiveActivityValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *ContentStateStart) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetUpperLimit

`func (o *ContentStateStart) GetUpperLimit() float32`

GetUpperLimit returns the UpperLimit field if non-nil, zero value otherwise.

### GetUpperLimitOk

`func (o *ContentStateStart) GetUpperLimitOk() (*float32, bool)`

GetUpperLimitOk returns a tuple with the UpperLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperLimit

`func (o *ContentStateStart) SetUpperLimit(v float32)`

SetUpperLimit sets UpperLimit field to given value.

### HasUpperLimit

`func (o *ContentStateStart) HasUpperLimit() bool`

HasUpperLimit returns a boolean if a field has been set.

### GetDurationSeconds

`func (o *ContentStateStart) GetDurationSeconds() float32`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *ContentStateStart) GetDurationSecondsOk() (*float32, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *ContentStateStart) SetDurationSeconds(v float32)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *ContentStateStart) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.

### GetTimerStartAt

`func (o *ContentStateStart) GetTimerStartAt() time.Time`

GetTimerStartAt returns the TimerStartAt field if non-nil, zero value otherwise.

### GetTimerStartAtOk

`func (o *ContentStateStart) GetTimerStartAtOk() (*time.Time, bool)`

GetTimerStartAtOk returns a tuple with the TimerStartAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimerStartAt

`func (o *ContentStateStart) SetTimerStartAt(v time.Time)`

SetTimerStartAt sets TimerStartAt field to given value.

### HasTimerStartAt

`func (o *ContentStateStart) HasTimerStartAt() bool`

HasTimerStartAt returns a boolean if a field has been set.

### GetTimerEndAt

`func (o *ContentStateStart) GetTimerEndAt() time.Time`

GetTimerEndAt returns the TimerEndAt field if non-nil, zero value otherwise.

### GetTimerEndAtOk

`func (o *ContentStateStart) GetTimerEndAtOk() (*time.Time, bool)`

GetTimerEndAtOk returns a tuple with the TimerEndAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimerEndAt

`func (o *ContentStateStart) SetTimerEndAt(v time.Time)`

SetTimerEndAt sets TimerEndAt field to given value.

### HasTimerEndAt

`func (o *ContentStateStart) HasTimerEndAt() bool`

HasTimerEndAt returns a boolean if a field has been set.

### GetCountsDown

`func (o *ContentStateStart) GetCountsDown() bool`

GetCountsDown returns the CountsDown field if non-nil, zero value otherwise.

### GetCountsDownOk

`func (o *ContentStateStart) GetCountsDownOk() (*bool, bool)`

GetCountsDownOk returns a tuple with the CountsDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountsDown

`func (o *ContentStateStart) SetCountsDown(v bool)`

SetCountsDown sets CountsDown field to given value.

### HasCountsDown

`func (o *ContentStateStart) HasCountsDown() bool`

HasCountsDown returns a boolean if a field has been set.

### GetIsRunning

`func (o *ContentStateStart) GetIsRunning() bool`

GetIsRunning returns the IsRunning field if non-nil, zero value otherwise.

### GetIsRunningOk

`func (o *ContentStateStart) GetIsRunningOk() (*bool, bool)`

GetIsRunningOk returns a tuple with the IsRunning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRunning

`func (o *ContentStateStart) SetIsRunning(v bool)`

SetIsRunning sets IsRunning field to given value.

### HasIsRunning

`func (o *ContentStateStart) HasIsRunning() bool`

HasIsRunning returns a boolean if a field has been set.

### GetMetrics

`func (o *ContentStateStart) GetMetrics() []ActivityMetric`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *ContentStateStart) GetMetricsOk() (*[]ActivityMetric, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *ContentStateStart) SetMetrics(v []ActivityMetric)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *ContentStateStart) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetMessage

`func (o *ContentStateStart) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ContentStateStart) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ContentStateStart) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *ContentStateStart) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetIcon

`func (o *ContentStateStart) GetIcon() LiveActivityAlertIcon`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *ContentStateStart) GetIconOk() (*LiveActivityAlertIcon, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *ContentStateStart) SetIcon(v LiveActivityAlertIcon)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *ContentStateStart) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetBadge

`func (o *ContentStateStart) GetBadge() LiveActivityAlertBadge`

GetBadge returns the Badge field if non-nil, zero value otherwise.

### GetBadgeOk

`func (o *ContentStateStart) GetBadgeOk() (*LiveActivityAlertBadge, bool)`

GetBadgeOk returns a tuple with the Badge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadge

`func (o *ContentStateStart) SetBadge(v LiveActivityAlertBadge)`

SetBadge sets Badge field to given value.

### HasBadge

`func (o *ContentStateStart) HasBadge() bool`

HasBadge returns a boolean if a field has been set.

### GetType

`func (o *ContentStateStart) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContentStateStart) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContentStateStart) SetType(v string)`

SetType sets Type field to given value.


### GetColor

`func (o *ContentStateStart) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *ContentStateStart) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *ContentStateStart) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *ContentStateStart) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetStepColor

`func (o *ContentStateStart) GetStepColor() string`

GetStepColor returns the StepColor field if non-nil, zero value otherwise.

### GetStepColorOk

`func (o *ContentStateStart) GetStepColorOk() (*string, bool)`

GetStepColorOk returns a tuple with the StepColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColor

`func (o *ContentStateStart) SetStepColor(v string)`

SetStepColor sets StepColor field to given value.

### HasStepColor

`func (o *ContentStateStart) HasStepColor() bool`

HasStepColor returns a boolean if a field has been set.

### GetStepColors

`func (o *ContentStateStart) GetStepColors() []string`

GetStepColors returns the StepColors field if non-nil, zero value otherwise.

### GetStepColorsOk

`func (o *ContentStateStart) GetStepColorsOk() (*[]string, bool)`

GetStepColorsOk returns a tuple with the StepColors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColors

`func (o *ContentStateStart) SetStepColors(v []string)`

SetStepColors sets StepColors field to given value.

### HasStepColors

`func (o *ContentStateStart) HasStepColors() bool`

HasStepColors returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# ContentStateEnd

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | **string** |  | 
**Subtitle** | Pointer to **string** |  | [optional] 
**NumberOfSteps** | Pointer to **int32** | Total number of steps. Use for type&#x3D;segmented_progress. Optional on end, and safe to change if the final workflow used more or fewer steps than originally planned. | [optional] 
**CurrentStep** | Pointer to **int32** | Current completed step count. Use for type&#x3D;segmented_progress. Must be less than or equal to number_of_steps when number_of_steps is provided. | [optional] 
**Percentage** | Pointer to **float32** | Progress percentage (0–100). Use for type&#x3D;progress. Takes precedence over value/upper_limit if both are provided. | [optional] 
**Value** | Pointer to [**LiveActivityValue**](LiveActivityValue.md) | For type&#x3D;value, the required prominent readout (string or finite number); strings preserve exact formatting. For type&#x3D;progress, a numeric progress value used with upper_limit. | [optional] 
**UpperLimit** | Pointer to **float32** | Maximum progress value. Use with value for type&#x3D;progress. | [optional] 
**DurationSeconds** | Pointer to **float32** | Timer duration in seconds. For type&#x3D;timer, omit duration_seconds on end to preserve and freeze the latest timer state. | [optional] 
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
**AutoDismissMinutes** | Pointer to **int32** | Optional. Minutes before the ended Live Activity is dismissed. Default 3. Set 0 for immediate dismissal. iOS will dismiss ended Live Activities after ~4 hours max. | [optional] [default to 3]

## Methods

### NewContentStateEnd

`func NewContentStateEnd(title string, ) *ContentStateEnd`

NewContentStateEnd instantiates a new ContentStateEnd object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContentStateEndWithDefaults

`func NewContentStateEndWithDefaults() *ContentStateEnd`

NewContentStateEndWithDefaults instantiates a new ContentStateEnd object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *ContentStateEnd) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ContentStateEnd) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ContentStateEnd) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetSubtitle

`func (o *ContentStateEnd) GetSubtitle() string`

GetSubtitle returns the Subtitle field if non-nil, zero value otherwise.

### GetSubtitleOk

`func (o *ContentStateEnd) GetSubtitleOk() (*string, bool)`

GetSubtitleOk returns a tuple with the Subtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitle

`func (o *ContentStateEnd) SetSubtitle(v string)`

SetSubtitle sets Subtitle field to given value.

### HasSubtitle

`func (o *ContentStateEnd) HasSubtitle() bool`

HasSubtitle returns a boolean if a field has been set.

### GetNumberOfSteps

`func (o *ContentStateEnd) GetNumberOfSteps() int32`

GetNumberOfSteps returns the NumberOfSteps field if non-nil, zero value otherwise.

### GetNumberOfStepsOk

`func (o *ContentStateEnd) GetNumberOfStepsOk() (*int32, bool)`

GetNumberOfStepsOk returns a tuple with the NumberOfSteps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfSteps

`func (o *ContentStateEnd) SetNumberOfSteps(v int32)`

SetNumberOfSteps sets NumberOfSteps field to given value.

### HasNumberOfSteps

`func (o *ContentStateEnd) HasNumberOfSteps() bool`

HasNumberOfSteps returns a boolean if a field has been set.

### GetCurrentStep

`func (o *ContentStateEnd) GetCurrentStep() int32`

GetCurrentStep returns the CurrentStep field if non-nil, zero value otherwise.

### GetCurrentStepOk

`func (o *ContentStateEnd) GetCurrentStepOk() (*int32, bool)`

GetCurrentStepOk returns a tuple with the CurrentStep field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentStep

`func (o *ContentStateEnd) SetCurrentStep(v int32)`

SetCurrentStep sets CurrentStep field to given value.

### HasCurrentStep

`func (o *ContentStateEnd) HasCurrentStep() bool`

HasCurrentStep returns a boolean if a field has been set.

### GetPercentage

`func (o *ContentStateEnd) GetPercentage() float32`

GetPercentage returns the Percentage field if non-nil, zero value otherwise.

### GetPercentageOk

`func (o *ContentStateEnd) GetPercentageOk() (*float32, bool)`

GetPercentageOk returns a tuple with the Percentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentage

`func (o *ContentStateEnd) SetPercentage(v float32)`

SetPercentage sets Percentage field to given value.

### HasPercentage

`func (o *ContentStateEnd) HasPercentage() bool`

HasPercentage returns a boolean if a field has been set.

### GetValue

`func (o *ContentStateEnd) GetValue() LiveActivityValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ContentStateEnd) GetValueOk() (*LiveActivityValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ContentStateEnd) SetValue(v LiveActivityValue)`

SetValue sets Value field to given value.

### HasValue

`func (o *ContentStateEnd) HasValue() bool`

HasValue returns a boolean if a field has been set.

### GetUpperLimit

`func (o *ContentStateEnd) GetUpperLimit() float32`

GetUpperLimit returns the UpperLimit field if non-nil, zero value otherwise.

### GetUpperLimitOk

`func (o *ContentStateEnd) GetUpperLimitOk() (*float32, bool)`

GetUpperLimitOk returns a tuple with the UpperLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperLimit

`func (o *ContentStateEnd) SetUpperLimit(v float32)`

SetUpperLimit sets UpperLimit field to given value.

### HasUpperLimit

`func (o *ContentStateEnd) HasUpperLimit() bool`

HasUpperLimit returns a boolean if a field has been set.

### GetDurationSeconds

`func (o *ContentStateEnd) GetDurationSeconds() float32`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *ContentStateEnd) GetDurationSecondsOk() (*float32, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *ContentStateEnd) SetDurationSeconds(v float32)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *ContentStateEnd) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.

### GetCountsDown

`func (o *ContentStateEnd) GetCountsDown() bool`

GetCountsDown returns the CountsDown field if non-nil, zero value otherwise.

### GetCountsDownOk

`func (o *ContentStateEnd) GetCountsDownOk() (*bool, bool)`

GetCountsDownOk returns a tuple with the CountsDown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountsDown

`func (o *ContentStateEnd) SetCountsDown(v bool)`

SetCountsDown sets CountsDown field to given value.

### HasCountsDown

`func (o *ContentStateEnd) HasCountsDown() bool`

HasCountsDown returns a boolean if a field has been set.

### GetIsRunning

`func (o *ContentStateEnd) GetIsRunning() bool`

GetIsRunning returns the IsRunning field if non-nil, zero value otherwise.

### GetIsRunningOk

`func (o *ContentStateEnd) GetIsRunningOk() (*bool, bool)`

GetIsRunningOk returns a tuple with the IsRunning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRunning

`func (o *ContentStateEnd) SetIsRunning(v bool)`

SetIsRunning sets IsRunning field to given value.

### HasIsRunning

`func (o *ContentStateEnd) HasIsRunning() bool`

HasIsRunning returns a boolean if a field has been set.

### GetMetrics

`func (o *ContentStateEnd) GetMetrics() []ActivityMetric`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *ContentStateEnd) GetMetricsOk() (*[]ActivityMetric, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *ContentStateEnd) SetMetrics(v []ActivityMetric)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *ContentStateEnd) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### GetMessage

`func (o *ContentStateEnd) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ContentStateEnd) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ContentStateEnd) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *ContentStateEnd) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetIcon

`func (o *ContentStateEnd) GetIcon() LiveActivityAlertIcon`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *ContentStateEnd) GetIconOk() (*LiveActivityAlertIcon, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *ContentStateEnd) SetIcon(v LiveActivityAlertIcon)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *ContentStateEnd) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetBadge

`func (o *ContentStateEnd) GetBadge() LiveActivityAlertBadge`

GetBadge returns the Badge field if non-nil, zero value otherwise.

### GetBadgeOk

`func (o *ContentStateEnd) GetBadgeOk() (*LiveActivityAlertBadge, bool)`

GetBadgeOk returns a tuple with the Badge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadge

`func (o *ContentStateEnd) SetBadge(v LiveActivityAlertBadge)`

SetBadge sets Badge field to given value.

### HasBadge

`func (o *ContentStateEnd) HasBadge() bool`

HasBadge returns a boolean if a field has been set.

### GetType

`func (o *ContentStateEnd) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContentStateEnd) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContentStateEnd) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ContentStateEnd) HasType() bool`

HasType returns a boolean if a field has been set.

### GetColor

`func (o *ContentStateEnd) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *ContentStateEnd) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *ContentStateEnd) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *ContentStateEnd) HasColor() bool`

HasColor returns a boolean if a field has been set.

### GetStepColor

`func (o *ContentStateEnd) GetStepColor() string`

GetStepColor returns the StepColor field if non-nil, zero value otherwise.

### GetStepColorOk

`func (o *ContentStateEnd) GetStepColorOk() (*string, bool)`

GetStepColorOk returns a tuple with the StepColor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColor

`func (o *ContentStateEnd) SetStepColor(v string)`

SetStepColor sets StepColor field to given value.

### HasStepColor

`func (o *ContentStateEnd) HasStepColor() bool`

HasStepColor returns a boolean if a field has been set.

### GetStepColors

`func (o *ContentStateEnd) GetStepColors() []string`

GetStepColors returns the StepColors field if non-nil, zero value otherwise.

### GetStepColorsOk

`func (o *ContentStateEnd) GetStepColorsOk() (*[]string, bool)`

GetStepColorsOk returns a tuple with the StepColors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepColors

`func (o *ContentStateEnd) SetStepColors(v []string)`

SetStepColors sets StepColors field to given value.

### HasStepColors

`func (o *ContentStateEnd) HasStepColors() bool`

HasStepColors returns a boolean if a field has been set.

### GetAutoDismissMinutes

`func (o *ContentStateEnd) GetAutoDismissMinutes() int32`

GetAutoDismissMinutes returns the AutoDismissMinutes field if non-nil, zero value otherwise.

### GetAutoDismissMinutesOk

`func (o *ContentStateEnd) GetAutoDismissMinutesOk() (*int32, bool)`

GetAutoDismissMinutesOk returns a tuple with the AutoDismissMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoDismissMinutes

`func (o *ContentStateEnd) SetAutoDismissMinutes(v int32)`

SetAutoDismissMinutes sets AutoDismissMinutes field to given value.

### HasAutoDismissMinutes

`func (o *ContentStateEnd) HasAutoDismissMinutes() bool`

HasAutoDismissMinutes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



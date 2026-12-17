# ScheduledSendAcceptedResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Success** | **bool** |  | 
**Scheduled** | **bool** | Always true. ActivitySmith stored the request and sends it at &#x60;send_at&#x60;. | 
**ScheduleId** | **string** | ID of the scheduled send. Use it to read or cancel this send. | 
**Kind** | **string** | What it sends: a Push Notification, a Live Activity stream update (&#x60;PUT /live-activity/stream/{stream_key}&#x60;), or a stream end (&#x60;DELETE /live-activity/stream/{stream_key}&#x60;). | 
**Status** | **string** | &#x60;scheduled&#x60;: waiting for its send time. &#x60;sending&#x60;: being sent now. &#x60;sent&#x60;: went through. &#x60;failed&#x60;: did not go through. &#x60;cancelled&#x60;: stopped before it went out. | 
**StatusReason** | **NullableString** | Why it failed or was cancelled, such as &#x60;cancelled_by_request&#x60;, &#x60;api_key_deleted&#x60;, or the &#x60;code&#x60; the send returned. Null otherwise. | 
**SendAt** | **time.Time** | The send time. It goes out within a few seconds of it. | 
**StreamKey** | **NullableString** | The Live Activity stream key, or null for Push Notifications. | 
**Request** | **map[string]interface{}** | The request body it will send, without &#x60;send_at&#x60; and &#x60;send_in_seconds&#x60;. | 
**Result** | **map[string]interface{}** | Null until it goes out. Then it holds &#x60;http_status&#x60; and the main fields of the send response, such as &#x60;notification_id&#x60;, &#x60;activity_id&#x60;, &#x60;devices_notified&#x60;, &#x60;code&#x60;, and &#x60;message&#x60;. | 
**CreatedAt** | **time.Time** |  | 
**FinishedAt** | **NullableTime** | When it was sent, failed, or was cancelled. | 
**Message** | **string** |  | 

## Methods

### NewScheduledSendAcceptedResponse

`func NewScheduledSendAcceptedResponse(success bool, scheduled bool, scheduleId string, kind string, status string, statusReason NullableString, sendAt time.Time, streamKey NullableString, request map[string]interface{}, result map[string]interface{}, createdAt time.Time, finishedAt NullableTime, message string, ) *ScheduledSendAcceptedResponse`

NewScheduledSendAcceptedResponse instantiates a new ScheduledSendAcceptedResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledSendAcceptedResponseWithDefaults

`func NewScheduledSendAcceptedResponseWithDefaults() *ScheduledSendAcceptedResponse`

NewScheduledSendAcceptedResponseWithDefaults instantiates a new ScheduledSendAcceptedResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSuccess

`func (o *ScheduledSendAcceptedResponse) GetSuccess() bool`

GetSuccess returns the Success field if non-nil, zero value otherwise.

### GetSuccessOk

`func (o *ScheduledSendAcceptedResponse) GetSuccessOk() (*bool, bool)`

GetSuccessOk returns a tuple with the Success field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccess

`func (o *ScheduledSendAcceptedResponse) SetSuccess(v bool)`

SetSuccess sets Success field to given value.


### GetScheduled

`func (o *ScheduledSendAcceptedResponse) GetScheduled() bool`

GetScheduled returns the Scheduled field if non-nil, zero value otherwise.

### GetScheduledOk

`func (o *ScheduledSendAcceptedResponse) GetScheduledOk() (*bool, bool)`

GetScheduledOk returns a tuple with the Scheduled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduled

`func (o *ScheduledSendAcceptedResponse) SetScheduled(v bool)`

SetScheduled sets Scheduled field to given value.


### GetScheduleId

`func (o *ScheduledSendAcceptedResponse) GetScheduleId() string`

GetScheduleId returns the ScheduleId field if non-nil, zero value otherwise.

### GetScheduleIdOk

`func (o *ScheduledSendAcceptedResponse) GetScheduleIdOk() (*string, bool)`

GetScheduleIdOk returns a tuple with the ScheduleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleId

`func (o *ScheduledSendAcceptedResponse) SetScheduleId(v string)`

SetScheduleId sets ScheduleId field to given value.


### GetKind

`func (o *ScheduledSendAcceptedResponse) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *ScheduledSendAcceptedResponse) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *ScheduledSendAcceptedResponse) SetKind(v string)`

SetKind sets Kind field to given value.


### GetStatus

`func (o *ScheduledSendAcceptedResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ScheduledSendAcceptedResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ScheduledSendAcceptedResponse) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetStatusReason

`func (o *ScheduledSendAcceptedResponse) GetStatusReason() string`

GetStatusReason returns the StatusReason field if non-nil, zero value otherwise.

### GetStatusReasonOk

`func (o *ScheduledSendAcceptedResponse) GetStatusReasonOk() (*string, bool)`

GetStatusReasonOk returns a tuple with the StatusReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReason

`func (o *ScheduledSendAcceptedResponse) SetStatusReason(v string)`

SetStatusReason sets StatusReason field to given value.


### SetStatusReasonNil

`func (o *ScheduledSendAcceptedResponse) SetStatusReasonNil(b bool)`

 SetStatusReasonNil sets the value for StatusReason to be an explicit nil

### UnsetStatusReason
`func (o *ScheduledSendAcceptedResponse) UnsetStatusReason()`

UnsetStatusReason ensures that no value is present for StatusReason, not even an explicit nil
### GetSendAt

`func (o *ScheduledSendAcceptedResponse) GetSendAt() time.Time`

GetSendAt returns the SendAt field if non-nil, zero value otherwise.

### GetSendAtOk

`func (o *ScheduledSendAcceptedResponse) GetSendAtOk() (*time.Time, bool)`

GetSendAtOk returns a tuple with the SendAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendAt

`func (o *ScheduledSendAcceptedResponse) SetSendAt(v time.Time)`

SetSendAt sets SendAt field to given value.


### GetStreamKey

`func (o *ScheduledSendAcceptedResponse) GetStreamKey() string`

GetStreamKey returns the StreamKey field if non-nil, zero value otherwise.

### GetStreamKeyOk

`func (o *ScheduledSendAcceptedResponse) GetStreamKeyOk() (*string, bool)`

GetStreamKeyOk returns a tuple with the StreamKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamKey

`func (o *ScheduledSendAcceptedResponse) SetStreamKey(v string)`

SetStreamKey sets StreamKey field to given value.


### SetStreamKeyNil

`func (o *ScheduledSendAcceptedResponse) SetStreamKeyNil(b bool)`

 SetStreamKeyNil sets the value for StreamKey to be an explicit nil

### UnsetStreamKey
`func (o *ScheduledSendAcceptedResponse) UnsetStreamKey()`

UnsetStreamKey ensures that no value is present for StreamKey, not even an explicit nil
### GetRequest

`func (o *ScheduledSendAcceptedResponse) GetRequest() map[string]interface{}`

GetRequest returns the Request field if non-nil, zero value otherwise.

### GetRequestOk

`func (o *ScheduledSendAcceptedResponse) GetRequestOk() (*map[string]interface{}, bool)`

GetRequestOk returns a tuple with the Request field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequest

`func (o *ScheduledSendAcceptedResponse) SetRequest(v map[string]interface{})`

SetRequest sets Request field to given value.


### GetResult

`func (o *ScheduledSendAcceptedResponse) GetResult() map[string]interface{}`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *ScheduledSendAcceptedResponse) GetResultOk() (*map[string]interface{}, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *ScheduledSendAcceptedResponse) SetResult(v map[string]interface{})`

SetResult sets Result field to given value.


### SetResultNil

`func (o *ScheduledSendAcceptedResponse) SetResultNil(b bool)`

 SetResultNil sets the value for Result to be an explicit nil

### UnsetResult
`func (o *ScheduledSendAcceptedResponse) UnsetResult()`

UnsetResult ensures that no value is present for Result, not even an explicit nil
### GetCreatedAt

`func (o *ScheduledSendAcceptedResponse) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ScheduledSendAcceptedResponse) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ScheduledSendAcceptedResponse) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetFinishedAt

`func (o *ScheduledSendAcceptedResponse) GetFinishedAt() time.Time`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *ScheduledSendAcceptedResponse) GetFinishedAtOk() (*time.Time, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *ScheduledSendAcceptedResponse) SetFinishedAt(v time.Time)`

SetFinishedAt sets FinishedAt field to given value.


### SetFinishedAtNil

`func (o *ScheduledSendAcceptedResponse) SetFinishedAtNil(b bool)`

 SetFinishedAtNil sets the value for FinishedAt to be an explicit nil

### UnsetFinishedAt
`func (o *ScheduledSendAcceptedResponse) UnsetFinishedAt()`

UnsetFinishedAt ensures that no value is present for FinishedAt, not even an explicit nil
### GetMessage

`func (o *ScheduledSendAcceptedResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ScheduledSendAcceptedResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ScheduledSendAcceptedResponse) SetMessage(v string)`

SetMessage sets Message field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# ScheduledSendDetailResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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
**ServerTime** | **time.Time** | The server&#39;s clock. Compare it with &#x60;send_at&#x60; to see how long is left. | 

## Methods

### NewScheduledSendDetailResponse

`func NewScheduledSendDetailResponse(scheduleId string, kind string, status string, statusReason NullableString, sendAt time.Time, streamKey NullableString, request map[string]interface{}, result map[string]interface{}, createdAt time.Time, finishedAt NullableTime, serverTime time.Time, ) *ScheduledSendDetailResponse`

NewScheduledSendDetailResponse instantiates a new ScheduledSendDetailResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledSendDetailResponseWithDefaults

`func NewScheduledSendDetailResponseWithDefaults() *ScheduledSendDetailResponse`

NewScheduledSendDetailResponseWithDefaults instantiates a new ScheduledSendDetailResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduleId

`func (o *ScheduledSendDetailResponse) GetScheduleId() string`

GetScheduleId returns the ScheduleId field if non-nil, zero value otherwise.

### GetScheduleIdOk

`func (o *ScheduledSendDetailResponse) GetScheduleIdOk() (*string, bool)`

GetScheduleIdOk returns a tuple with the ScheduleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleId

`func (o *ScheduledSendDetailResponse) SetScheduleId(v string)`

SetScheduleId sets ScheduleId field to given value.


### GetKind

`func (o *ScheduledSendDetailResponse) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *ScheduledSendDetailResponse) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *ScheduledSendDetailResponse) SetKind(v string)`

SetKind sets Kind field to given value.


### GetStatus

`func (o *ScheduledSendDetailResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ScheduledSendDetailResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ScheduledSendDetailResponse) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetStatusReason

`func (o *ScheduledSendDetailResponse) GetStatusReason() string`

GetStatusReason returns the StatusReason field if non-nil, zero value otherwise.

### GetStatusReasonOk

`func (o *ScheduledSendDetailResponse) GetStatusReasonOk() (*string, bool)`

GetStatusReasonOk returns a tuple with the StatusReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReason

`func (o *ScheduledSendDetailResponse) SetStatusReason(v string)`

SetStatusReason sets StatusReason field to given value.


### SetStatusReasonNil

`func (o *ScheduledSendDetailResponse) SetStatusReasonNil(b bool)`

 SetStatusReasonNil sets the value for StatusReason to be an explicit nil

### UnsetStatusReason
`func (o *ScheduledSendDetailResponse) UnsetStatusReason()`

UnsetStatusReason ensures that no value is present for StatusReason, not even an explicit nil
### GetSendAt

`func (o *ScheduledSendDetailResponse) GetSendAt() time.Time`

GetSendAt returns the SendAt field if non-nil, zero value otherwise.

### GetSendAtOk

`func (o *ScheduledSendDetailResponse) GetSendAtOk() (*time.Time, bool)`

GetSendAtOk returns a tuple with the SendAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendAt

`func (o *ScheduledSendDetailResponse) SetSendAt(v time.Time)`

SetSendAt sets SendAt field to given value.


### GetStreamKey

`func (o *ScheduledSendDetailResponse) GetStreamKey() string`

GetStreamKey returns the StreamKey field if non-nil, zero value otherwise.

### GetStreamKeyOk

`func (o *ScheduledSendDetailResponse) GetStreamKeyOk() (*string, bool)`

GetStreamKeyOk returns a tuple with the StreamKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamKey

`func (o *ScheduledSendDetailResponse) SetStreamKey(v string)`

SetStreamKey sets StreamKey field to given value.


### SetStreamKeyNil

`func (o *ScheduledSendDetailResponse) SetStreamKeyNil(b bool)`

 SetStreamKeyNil sets the value for StreamKey to be an explicit nil

### UnsetStreamKey
`func (o *ScheduledSendDetailResponse) UnsetStreamKey()`

UnsetStreamKey ensures that no value is present for StreamKey, not even an explicit nil
### GetRequest

`func (o *ScheduledSendDetailResponse) GetRequest() map[string]interface{}`

GetRequest returns the Request field if non-nil, zero value otherwise.

### GetRequestOk

`func (o *ScheduledSendDetailResponse) GetRequestOk() (*map[string]interface{}, bool)`

GetRequestOk returns a tuple with the Request field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequest

`func (o *ScheduledSendDetailResponse) SetRequest(v map[string]interface{})`

SetRequest sets Request field to given value.


### GetResult

`func (o *ScheduledSendDetailResponse) GetResult() map[string]interface{}`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *ScheduledSendDetailResponse) GetResultOk() (*map[string]interface{}, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *ScheduledSendDetailResponse) SetResult(v map[string]interface{})`

SetResult sets Result field to given value.


### SetResultNil

`func (o *ScheduledSendDetailResponse) SetResultNil(b bool)`

 SetResultNil sets the value for Result to be an explicit nil

### UnsetResult
`func (o *ScheduledSendDetailResponse) UnsetResult()`

UnsetResult ensures that no value is present for Result, not even an explicit nil
### GetCreatedAt

`func (o *ScheduledSendDetailResponse) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ScheduledSendDetailResponse) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ScheduledSendDetailResponse) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetFinishedAt

`func (o *ScheduledSendDetailResponse) GetFinishedAt() time.Time`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *ScheduledSendDetailResponse) GetFinishedAtOk() (*time.Time, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *ScheduledSendDetailResponse) SetFinishedAt(v time.Time)`

SetFinishedAt sets FinishedAt field to given value.


### SetFinishedAtNil

`func (o *ScheduledSendDetailResponse) SetFinishedAtNil(b bool)`

 SetFinishedAtNil sets the value for FinishedAt to be an explicit nil

### UnsetFinishedAt
`func (o *ScheduledSendDetailResponse) UnsetFinishedAt()`

UnsetFinishedAt ensures that no value is present for FinishedAt, not even an explicit nil
### GetServerTime

`func (o *ScheduledSendDetailResponse) GetServerTime() time.Time`

GetServerTime returns the ServerTime field if non-nil, zero value otherwise.

### GetServerTimeOk

`func (o *ScheduledSendDetailResponse) GetServerTimeOk() (*time.Time, bool)`

GetServerTimeOk returns a tuple with the ServerTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerTime

`func (o *ScheduledSendDetailResponse) SetServerTime(v time.Time)`

SetServerTime sets ServerTime field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



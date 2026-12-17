# ScheduledSendListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Scheduled** | [**[]ScheduledSend**](ScheduledSend.md) |  | 
**Meta** | [**ScheduledSendListResponseMeta**](ScheduledSendListResponseMeta.md) |  | 
**ServerTime** | **time.Time** | The server&#39;s clock. Compare it with &#x60;send_at&#x60; to see how long is left. | 

## Methods

### NewScheduledSendListResponse

`func NewScheduledSendListResponse(scheduled []ScheduledSend, meta ScheduledSendListResponseMeta, serverTime time.Time, ) *ScheduledSendListResponse`

NewScheduledSendListResponse instantiates a new ScheduledSendListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledSendListResponseWithDefaults

`func NewScheduledSendListResponseWithDefaults() *ScheduledSendListResponse`

NewScheduledSendListResponseWithDefaults instantiates a new ScheduledSendListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduled

`func (o *ScheduledSendListResponse) GetScheduled() []ScheduledSend`

GetScheduled returns the Scheduled field if non-nil, zero value otherwise.

### GetScheduledOk

`func (o *ScheduledSendListResponse) GetScheduledOk() (*[]ScheduledSend, bool)`

GetScheduledOk returns a tuple with the Scheduled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduled

`func (o *ScheduledSendListResponse) SetScheduled(v []ScheduledSend)`

SetScheduled sets Scheduled field to given value.


### GetMeta

`func (o *ScheduledSendListResponse) GetMeta() ScheduledSendListResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ScheduledSendListResponse) GetMetaOk() (*ScheduledSendListResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ScheduledSendListResponse) SetMeta(v ScheduledSendListResponseMeta)`

SetMeta sets Meta field to given value.


### GetServerTime

`func (o *ScheduledSendListResponse) GetServerTime() time.Time`

GetServerTime returns the ServerTime field if non-nil, zero value otherwise.

### GetServerTimeOk

`func (o *ScheduledSendListResponse) GetServerTimeOk() (*time.Time, bool)`

GetServerTimeOk returns a tuple with the ServerTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerTime

`func (o *ScheduledSendListResponse) SetServerTime(v time.Time)`

SetServerTime sets ServerTime field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



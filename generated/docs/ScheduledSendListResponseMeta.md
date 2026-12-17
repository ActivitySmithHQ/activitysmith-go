# ScheduledSendListResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Total** | **int32** | Scheduled sends matching the filters. | 
**Limit** | **int32** |  | 
**Offset** | **int32** |  | 
**HasMore** | **bool** |  | 
**NextOffset** | **NullableInt32** | Offset for the next page, or null on the last page. | 

## Methods

### NewScheduledSendListResponseMeta

`func NewScheduledSendListResponseMeta(total int32, limit int32, offset int32, hasMore bool, nextOffset NullableInt32, ) *ScheduledSendListResponseMeta`

NewScheduledSendListResponseMeta instantiates a new ScheduledSendListResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledSendListResponseMetaWithDefaults

`func NewScheduledSendListResponseMetaWithDefaults() *ScheduledSendListResponseMeta`

NewScheduledSendListResponseMetaWithDefaults instantiates a new ScheduledSendListResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotal

`func (o *ScheduledSendListResponseMeta) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *ScheduledSendListResponseMeta) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *ScheduledSendListResponseMeta) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetLimit

`func (o *ScheduledSendListResponseMeta) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ScheduledSendListResponseMeta) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ScheduledSendListResponseMeta) SetLimit(v int32)`

SetLimit sets Limit field to given value.


### GetOffset

`func (o *ScheduledSendListResponseMeta) GetOffset() int32`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *ScheduledSendListResponseMeta) GetOffsetOk() (*int32, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *ScheduledSendListResponseMeta) SetOffset(v int32)`

SetOffset sets Offset field to given value.


### GetHasMore

`func (o *ScheduledSendListResponseMeta) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *ScheduledSendListResponseMeta) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *ScheduledSendListResponseMeta) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetNextOffset

`func (o *ScheduledSendListResponseMeta) GetNextOffset() int32`

GetNextOffset returns the NextOffset field if non-nil, zero value otherwise.

### GetNextOffsetOk

`func (o *ScheduledSendListResponseMeta) GetNextOffsetOk() (*int32, bool)`

GetNextOffsetOk returns a tuple with the NextOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextOffset

`func (o *ScheduledSendListResponseMeta) SetNextOffset(v int32)`

SetNextOffset sets NextOffset field to given value.


### SetNextOffsetNil

`func (o *ScheduledSendListResponseMeta) SetNextOffsetNil(b bool)`

 SetNextOffsetNil sets the value for NextOffset to be an explicit nil

### UnsetNextOffset
`func (o *ScheduledSendListResponseMeta) UnsetNextOffset()`

UnsetNextOffset ensures that no value is present for NextOffset, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



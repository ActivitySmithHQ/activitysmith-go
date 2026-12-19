# ChannelTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channels** | Pointer to **[]string** | Channel slugs. When omitted, API key scope determines recipients. | [optional] 
**Users** | Pointer to **[]string** | Emails of team members on the account. Only their devices get the Push Notification. Supported only by POST /push-notification; every other request returns 400. Cannot be combined with channels. An email that belongs to no team member returns 400 with invalid_users. A channel-scoped API key reaches a named team member only on devices in its assigned channels. | [optional] 

## Methods

### NewChannelTarget

`func NewChannelTarget() *ChannelTarget`

NewChannelTarget instantiates a new ChannelTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChannelTargetWithDefaults

`func NewChannelTargetWithDefaults() *ChannelTarget`

NewChannelTargetWithDefaults instantiates a new ChannelTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannels

`func (o *ChannelTarget) GetChannels() []string`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *ChannelTarget) GetChannelsOk() (*[]string, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *ChannelTarget) SetChannels(v []string)`

SetChannels sets Channels field to given value.

### HasChannels

`func (o *ChannelTarget) HasChannels() bool`

HasChannels returns a boolean if a field has been set.

### GetUsers

`func (o *ChannelTarget) GetUsers() []string`

GetUsers returns the Users field if non-nil, zero value otherwise.

### GetUsersOk

`func (o *ChannelTarget) GetUsersOk() (*[]string, bool)`

GetUsersOk returns a tuple with the Users field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsers

`func (o *ChannelTarget) SetUsers(v []string)`

SetUsers sets Users field to given value.

### HasUsers

`func (o *ChannelTarget) HasUsers() bool`

HasUsers returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



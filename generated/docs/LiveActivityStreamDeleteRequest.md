# LiveActivityStreamDeleteRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | Pointer to [**map[string]MetadataValue**](MetadataValue.md) | Additional information shown in notification and Live Activity details in ActivitySmith. Not displayed in the Push Notification or Live Activity on the device. Values must be strings, finite numbers, or booleans. At most 50 entries and 16 KB of serialized UTF-8 JSON. Omit on updates to preserve existing Metadata; send {} to clear it. | [optional] 
**Tags** | Pointer to **[]string** | Optional tags to organize and filter notification history. | [optional] 
**ContentState** | Pointer to [**StreamContentState**](StreamContentState.md) |  | [optional] 
**Action** | Pointer to [**LiveActivityAction**](LiveActivityAction.md) |  | [optional] 
**SecondaryAction** | Pointer to [**LiveActivityAction**](LiveActivityAction.md) | Optional secondary action button. Supported for alert, progress, segmented_progress, and value Live Activities. Uses the same open_url and webhook shapes as action, including app URL schemes and dismiss_after_action. | [optional] 
**Alert** | Pointer to [**AlertPayload**](AlertPayload.md) |  | [optional] 
**Sound** | Pointer to **string** | Optional sound for the end. Ends are silent unless you set one. iOS plays the sound only while the screen is on. Sounds bundled with the ActivitySmith app: &#x60;arrive&#x60;, &#x60;bell&#x60;, &#x60;bells&#x60;, &#x60;bitflip&#x60;, &#x60;bloom&#x60;, &#x60;callout&#x60;, &#x60;chime&#x60;, &#x60;coin&#x60;, &#x60;corrupt&#x60;, &#x60;crest&#x60;, &#x60;cue&#x60;, &#x60;ding&#x60;, &#x60;drop&#x60;, &#x60;ember&#x60;, &#x60;emblem&#x60;, &#x60;flourish&#x60;, &#x60;glimmer&#x60;, &#x60;glint&#x60;, &#x60;glitch&#x60;, &#x60;lantern&#x60;, &#x60;nightfall&#x60;, &#x60;nudge&#x60;, &#x60;pixel&#x60;, &#x60;pop&#x60;, &#x60;signal&#x60;, &#x60;streak&#x60;, &#x60;tally&#x60;, &#x60;wand&#x60;, &#x60;whoosh&#x60;, &#x60;zip&#x60;. Use &#x60;default&#x60; for the sound picked on the device, or &#x60;none&#x60; for no sound. | [optional] 
**SendAt** | Pointer to **time.Time** | End the stream later, at this time: ISO 8601 with a time zone, such as &#x60;2027-01-05T09:00:00Z&#x60;, up to 30 days ahead. The response is then &#x60;202&#x60; with a &#x60;schedule_id&#x60;, and nothing happens until that time. Send &#x60;send_at&#x60; or &#x60;send_in_seconds&#x60;, not both. | [optional] 
**SendInSeconds** | Pointer to **int32** | End the stream later, after this many seconds, up to 30 days. Use it when you do not know the current time. The response is then &#x60;202&#x60; with a &#x60;schedule_id&#x60;, and nothing happens until that time. | [optional] 

## Methods

### NewLiveActivityStreamDeleteRequest

`func NewLiveActivityStreamDeleteRequest() *LiveActivityStreamDeleteRequest`

NewLiveActivityStreamDeleteRequest instantiates a new LiveActivityStreamDeleteRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLiveActivityStreamDeleteRequestWithDefaults

`func NewLiveActivityStreamDeleteRequestWithDefaults() *LiveActivityStreamDeleteRequest`

NewLiveActivityStreamDeleteRequestWithDefaults instantiates a new LiveActivityStreamDeleteRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *LiveActivityStreamDeleteRequest) GetMetadata() map[string]MetadataValue`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *LiveActivityStreamDeleteRequest) GetMetadataOk() (*map[string]MetadataValue, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *LiveActivityStreamDeleteRequest) SetMetadata(v map[string]MetadataValue)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *LiveActivityStreamDeleteRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetTags

`func (o *LiveActivityStreamDeleteRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *LiveActivityStreamDeleteRequest) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *LiveActivityStreamDeleteRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *LiveActivityStreamDeleteRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetContentState

`func (o *LiveActivityStreamDeleteRequest) GetContentState() StreamContentState`

GetContentState returns the ContentState field if non-nil, zero value otherwise.

### GetContentStateOk

`func (o *LiveActivityStreamDeleteRequest) GetContentStateOk() (*StreamContentState, bool)`

GetContentStateOk returns a tuple with the ContentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentState

`func (o *LiveActivityStreamDeleteRequest) SetContentState(v StreamContentState)`

SetContentState sets ContentState field to given value.

### HasContentState

`func (o *LiveActivityStreamDeleteRequest) HasContentState() bool`

HasContentState returns a boolean if a field has been set.

### GetAction

`func (o *LiveActivityStreamDeleteRequest) GetAction() LiveActivityAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *LiveActivityStreamDeleteRequest) GetActionOk() (*LiveActivityAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *LiveActivityStreamDeleteRequest) SetAction(v LiveActivityAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *LiveActivityStreamDeleteRequest) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetSecondaryAction

`func (o *LiveActivityStreamDeleteRequest) GetSecondaryAction() LiveActivityAction`

GetSecondaryAction returns the SecondaryAction field if non-nil, zero value otherwise.

### GetSecondaryActionOk

`func (o *LiveActivityStreamDeleteRequest) GetSecondaryActionOk() (*LiveActivityAction, bool)`

GetSecondaryActionOk returns a tuple with the SecondaryAction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryAction

`func (o *LiveActivityStreamDeleteRequest) SetSecondaryAction(v LiveActivityAction)`

SetSecondaryAction sets SecondaryAction field to given value.

### HasSecondaryAction

`func (o *LiveActivityStreamDeleteRequest) HasSecondaryAction() bool`

HasSecondaryAction returns a boolean if a field has been set.

### GetAlert

`func (o *LiveActivityStreamDeleteRequest) GetAlert() AlertPayload`

GetAlert returns the Alert field if non-nil, zero value otherwise.

### GetAlertOk

`func (o *LiveActivityStreamDeleteRequest) GetAlertOk() (*AlertPayload, bool)`

GetAlertOk returns a tuple with the Alert field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlert

`func (o *LiveActivityStreamDeleteRequest) SetAlert(v AlertPayload)`

SetAlert sets Alert field to given value.

### HasAlert

`func (o *LiveActivityStreamDeleteRequest) HasAlert() bool`

HasAlert returns a boolean if a field has been set.

### GetSound

`func (o *LiveActivityStreamDeleteRequest) GetSound() string`

GetSound returns the Sound field if non-nil, zero value otherwise.

### GetSoundOk

`func (o *LiveActivityStreamDeleteRequest) GetSoundOk() (*string, bool)`

GetSoundOk returns a tuple with the Sound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSound

`func (o *LiveActivityStreamDeleteRequest) SetSound(v string)`

SetSound sets Sound field to given value.

### HasSound

`func (o *LiveActivityStreamDeleteRequest) HasSound() bool`

HasSound returns a boolean if a field has been set.

### GetSendAt

`func (o *LiveActivityStreamDeleteRequest) GetSendAt() time.Time`

GetSendAt returns the SendAt field if non-nil, zero value otherwise.

### GetSendAtOk

`func (o *LiveActivityStreamDeleteRequest) GetSendAtOk() (*time.Time, bool)`

GetSendAtOk returns a tuple with the SendAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendAt

`func (o *LiveActivityStreamDeleteRequest) SetSendAt(v time.Time)`

SetSendAt sets SendAt field to given value.

### HasSendAt

`func (o *LiveActivityStreamDeleteRequest) HasSendAt() bool`

HasSendAt returns a boolean if a field has been set.

### GetSendInSeconds

`func (o *LiveActivityStreamDeleteRequest) GetSendInSeconds() int32`

GetSendInSeconds returns the SendInSeconds field if non-nil, zero value otherwise.

### GetSendInSecondsOk

`func (o *LiveActivityStreamDeleteRequest) GetSendInSecondsOk() (*int32, bool)`

GetSendInSecondsOk returns a tuple with the SendInSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendInSeconds

`func (o *LiveActivityStreamDeleteRequest) SetSendInSeconds(v int32)`

SetSendInSeconds sets SendInSeconds field to given value.

### HasSendInSeconds

`func (o *LiveActivityStreamDeleteRequest) HasSendInSeconds() bool`

HasSendInSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



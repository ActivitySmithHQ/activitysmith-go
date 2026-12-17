# LiveActivityStreamRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | Pointer to [**map[string]MetadataValue**](MetadataValue.md) | Additional information shown in notification and Live Activity details in ActivitySmith. Not displayed in the Push Notification or Live Activity on the device. Values must be strings, finite numbers, or booleans. At most 50 entries and 16 KB of serialized UTF-8 JSON. Omit on updates to preserve existing Metadata; send {} to clear it. | [optional] 
**ContentState** | [**StreamContentState**](StreamContentState.md) |  | 
**Action** | Pointer to [**LiveActivityAction**](LiveActivityAction.md) |  | [optional] 
**SecondaryAction** | Pointer to [**LiveActivityAction**](LiveActivityAction.md) | Optional secondary action button. Supported for alert, progress, segmented_progress, and value Live Activities. Uses the same open_url and webhook shapes as action, including app URL schemes and dismiss_after_action. | [optional] 
**Alert** | Pointer to [**AlertPayload**](AlertPayload.md) |  | [optional] 
**Channels** | Pointer to **[]string** | Channel slugs. When omitted, API key scope determines recipients. | [optional] 
**Target** | Pointer to [**ChannelTarget**](ChannelTarget.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Optional tags to organize and filter notification history. | [optional] 
**Sound** | Pointer to **string** | Optional sound for this call. A call that starts a Live Activity plays the Live Activities sound picked on the device unless you set one. Updates are silent unless you set one. iOS plays an update sound only while the screen is on. Sounds bundled with the ActivitySmith app: &#x60;arrive&#x60;, &#x60;bell&#x60;, &#x60;bells&#x60;, &#x60;bitflip&#x60;, &#x60;bloom&#x60;, &#x60;callout&#x60;, &#x60;chime&#x60;, &#x60;coin&#x60;, &#x60;corrupt&#x60;, &#x60;crest&#x60;, &#x60;cue&#x60;, &#x60;ding&#x60;, &#x60;drop&#x60;, &#x60;ember&#x60;, &#x60;emblem&#x60;, &#x60;flourish&#x60;, &#x60;glimmer&#x60;, &#x60;glint&#x60;, &#x60;glitch&#x60;, &#x60;lantern&#x60;, &#x60;nightfall&#x60;, &#x60;nudge&#x60;, &#x60;pixel&#x60;, &#x60;pop&#x60;, &#x60;signal&#x60;, &#x60;streak&#x60;, &#x60;tally&#x60;, &#x60;wand&#x60;, &#x60;whoosh&#x60;, &#x60;zip&#x60;. Use &#x60;default&#x60; for the sound picked on the device, or &#x60;none&#x60; for no sound. | [optional] 
**RelevanceScore** | Pointer to **float32** | Optional order when several Live Activities run at once, from 0 to 100. iOS shows the Live Activity with the highest score in the Dynamic Island and first on the Lock Screen. It changes only the order, never delivery. Omit it to keep the stream&#39;s current score; a stream without one uses the iOS default order. The score carries over when the stream starts a new Live Activity. | [optional] 
**SendAt** | Pointer to **time.Time** | Apply this update later, at this time: ISO 8601 with a time zone, such as &#x60;2027-01-05T09:00:00Z&#x60;, up to 30 days ahead. The response is then &#x60;202&#x60; with a &#x60;schedule_id&#x60;, and nothing happens until that time. Send &#x60;send_at&#x60; or &#x60;send_in_seconds&#x60;, not both. | [optional] 
**SendInSeconds** | Pointer to **int32** | Apply this update later, after this many seconds, up to 30 days. Use it when you do not know the current time. The response is then &#x60;202&#x60; with a &#x60;schedule_id&#x60;, and nothing happens until that time. | [optional] 

## Methods

### NewLiveActivityStreamRequest

`func NewLiveActivityStreamRequest(contentState StreamContentState, ) *LiveActivityStreamRequest`

NewLiveActivityStreamRequest instantiates a new LiveActivityStreamRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLiveActivityStreamRequestWithDefaults

`func NewLiveActivityStreamRequestWithDefaults() *LiveActivityStreamRequest`

NewLiveActivityStreamRequestWithDefaults instantiates a new LiveActivityStreamRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *LiveActivityStreamRequest) GetMetadata() map[string]MetadataValue`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *LiveActivityStreamRequest) GetMetadataOk() (*map[string]MetadataValue, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *LiveActivityStreamRequest) SetMetadata(v map[string]MetadataValue)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *LiveActivityStreamRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetContentState

`func (o *LiveActivityStreamRequest) GetContentState() StreamContentState`

GetContentState returns the ContentState field if non-nil, zero value otherwise.

### GetContentStateOk

`func (o *LiveActivityStreamRequest) GetContentStateOk() (*StreamContentState, bool)`

GetContentStateOk returns a tuple with the ContentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentState

`func (o *LiveActivityStreamRequest) SetContentState(v StreamContentState)`

SetContentState sets ContentState field to given value.


### GetAction

`func (o *LiveActivityStreamRequest) GetAction() LiveActivityAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *LiveActivityStreamRequest) GetActionOk() (*LiveActivityAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *LiveActivityStreamRequest) SetAction(v LiveActivityAction)`

SetAction sets Action field to given value.

### HasAction

`func (o *LiveActivityStreamRequest) HasAction() bool`

HasAction returns a boolean if a field has been set.

### GetSecondaryAction

`func (o *LiveActivityStreamRequest) GetSecondaryAction() LiveActivityAction`

GetSecondaryAction returns the SecondaryAction field if non-nil, zero value otherwise.

### GetSecondaryActionOk

`func (o *LiveActivityStreamRequest) GetSecondaryActionOk() (*LiveActivityAction, bool)`

GetSecondaryActionOk returns a tuple with the SecondaryAction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryAction

`func (o *LiveActivityStreamRequest) SetSecondaryAction(v LiveActivityAction)`

SetSecondaryAction sets SecondaryAction field to given value.

### HasSecondaryAction

`func (o *LiveActivityStreamRequest) HasSecondaryAction() bool`

HasSecondaryAction returns a boolean if a field has been set.

### GetAlert

`func (o *LiveActivityStreamRequest) GetAlert() AlertPayload`

GetAlert returns the Alert field if non-nil, zero value otherwise.

### GetAlertOk

`func (o *LiveActivityStreamRequest) GetAlertOk() (*AlertPayload, bool)`

GetAlertOk returns a tuple with the Alert field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlert

`func (o *LiveActivityStreamRequest) SetAlert(v AlertPayload)`

SetAlert sets Alert field to given value.

### HasAlert

`func (o *LiveActivityStreamRequest) HasAlert() bool`

HasAlert returns a boolean if a field has been set.

### GetChannels

`func (o *LiveActivityStreamRequest) GetChannels() []string`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *LiveActivityStreamRequest) GetChannelsOk() (*[]string, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *LiveActivityStreamRequest) SetChannels(v []string)`

SetChannels sets Channels field to given value.

### HasChannels

`func (o *LiveActivityStreamRequest) HasChannels() bool`

HasChannels returns a boolean if a field has been set.

### GetTarget

`func (o *LiveActivityStreamRequest) GetTarget() ChannelTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *LiveActivityStreamRequest) GetTargetOk() (*ChannelTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *LiveActivityStreamRequest) SetTarget(v ChannelTarget)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *LiveActivityStreamRequest) HasTarget() bool`

HasTarget returns a boolean if a field has been set.

### GetTags

`func (o *LiveActivityStreamRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *LiveActivityStreamRequest) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *LiveActivityStreamRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *LiveActivityStreamRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetSound

`func (o *LiveActivityStreamRequest) GetSound() string`

GetSound returns the Sound field if non-nil, zero value otherwise.

### GetSoundOk

`func (o *LiveActivityStreamRequest) GetSoundOk() (*string, bool)`

GetSoundOk returns a tuple with the Sound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSound

`func (o *LiveActivityStreamRequest) SetSound(v string)`

SetSound sets Sound field to given value.

### HasSound

`func (o *LiveActivityStreamRequest) HasSound() bool`

HasSound returns a boolean if a field has been set.

### GetRelevanceScore

`func (o *LiveActivityStreamRequest) GetRelevanceScore() float32`

GetRelevanceScore returns the RelevanceScore field if non-nil, zero value otherwise.

### GetRelevanceScoreOk

`func (o *LiveActivityStreamRequest) GetRelevanceScoreOk() (*float32, bool)`

GetRelevanceScoreOk returns a tuple with the RelevanceScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelevanceScore

`func (o *LiveActivityStreamRequest) SetRelevanceScore(v float32)`

SetRelevanceScore sets RelevanceScore field to given value.

### HasRelevanceScore

`func (o *LiveActivityStreamRequest) HasRelevanceScore() bool`

HasRelevanceScore returns a boolean if a field has been set.

### GetSendAt

`func (o *LiveActivityStreamRequest) GetSendAt() time.Time`

GetSendAt returns the SendAt field if non-nil, zero value otherwise.

### GetSendAtOk

`func (o *LiveActivityStreamRequest) GetSendAtOk() (*time.Time, bool)`

GetSendAtOk returns a tuple with the SendAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendAt

`func (o *LiveActivityStreamRequest) SetSendAt(v time.Time)`

SetSendAt sets SendAt field to given value.

### HasSendAt

`func (o *LiveActivityStreamRequest) HasSendAt() bool`

HasSendAt returns a boolean if a field has been set.

### GetSendInSeconds

`func (o *LiveActivityStreamRequest) GetSendInSeconds() int32`

GetSendInSeconds returns the SendInSeconds field if non-nil, zero value otherwise.

### GetSendInSecondsOk

`func (o *LiveActivityStreamRequest) GetSendInSecondsOk() (*int32, bool)`

GetSendInSecondsOk returns a tuple with the SendInSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendInSeconds

`func (o *LiveActivityStreamRequest) SetSendInSeconds(v int32)`

SetSendInSeconds sets SendInSeconds field to given value.

### HasSendInSeconds

`func (o *LiveActivityStreamRequest) HasSendInSeconds() bool`

HasSendInSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



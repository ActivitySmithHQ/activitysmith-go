# PushNotificationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | Pointer to [**map[string]MetadataValue**](MetadataValue.md) | Additional information shown in notification and Live Activity details in ActivitySmith. Not displayed in the Push Notification or Live Activity on the device. Values must be strings, finite numbers, or booleans. At most 50 entries and 16 KB of serialized UTF-8 JSON. Omit on updates to preserve existing Metadata; send {} to clear it. | [optional] 
**Title** | **string** |  | 
**Message** | Pointer to **string** | Optional message body. Apple limits a notification to 4 KB, so a longer message is shortened on the device. Notification history keeps up to 16 KB. | [optional] 
**Subtitle** | Pointer to **string** |  | [optional] 
**Icon** | Pointer to **string** | Optional HTTPS image URL without credentials for a custom notification icon. If the image cannot be loaded, the app icon is used. iOS may omit subtitle when displaying a custom icon. | [optional] 
**InterruptionLevel** | Pointer to [**PushInterruptionLevel**](PushInterruptionLevel.md) | Optional. How urgently iOS presents the notification: &#x60;passive&#x60; (quiet, no sound or screen wake), &#x60;active&#x60; (default), or &#x60;time-sensitive&#x60; (can break through Focus and Scheduled Summary when allowed). Omit for normal delivery. | [optional] 
**Media** | Pointer to **string** | Optional HTTPS URL for an image, audio file, or video that users can preview or play when they expand the notification. If &#x60;redirection&#x60; is omitted, tapping the notification opens this URL. Cannot be combined with &#x60;actions&#x60;. | [optional] 
**Redirection** | Pointer to **string** | Optional HTTP, HTTPS, Shortcuts, or installed app URL opened when the user taps the notification body. Custom schemes such as spotify:// and spotify:track:123 require an installed handler; no web fallback is provided. Internal and executable schemes are blocked. Overrides the default tap target from media. | [optional] 
**Actions** | Pointer to [**[]PushNotificationAction**](PushNotificationAction.md) | Optional interactive actions shown when users expand the notification. Cannot be combined with &#x60;media&#x60;. | [optional] 
**Payload** | Pointer to **map[string]interface{}** | Optional custom JSON delivered with the notification. It counts toward Apple&#39;s 4 KB limit. Use &#x60;metadata&#x60; for details that only need to appear in the app. | [optional] 
**Badge** | Pointer to **int32** |  | [optional] 
**Sound** | Pointer to **string** | Optional sound for this Push Notification. Omit it to play the Push Notifications sound picked on the device. Passive Push Notifications play no sound. Sounds bundled with the ActivitySmith app: &#x60;arrive&#x60;, &#x60;bell&#x60;, &#x60;bells&#x60;, &#x60;bitflip&#x60;, &#x60;bloom&#x60;, &#x60;callout&#x60;, &#x60;chime&#x60;, &#x60;coin&#x60;, &#x60;corrupt&#x60;, &#x60;crest&#x60;, &#x60;cue&#x60;, &#x60;ding&#x60;, &#x60;drop&#x60;, &#x60;ember&#x60;, &#x60;emblem&#x60;, &#x60;flourish&#x60;, &#x60;glimmer&#x60;, &#x60;glint&#x60;, &#x60;glitch&#x60;, &#x60;lantern&#x60;, &#x60;nightfall&#x60;, &#x60;nudge&#x60;, &#x60;pixel&#x60;, &#x60;pop&#x60;, &#x60;signal&#x60;, &#x60;streak&#x60;, &#x60;tally&#x60;, &#x60;wand&#x60;, &#x60;whoosh&#x60;, &#x60;zip&#x60;. Use &#x60;default&#x60; for the sound picked on the device, or &#x60;none&#x60; for no sound. | [optional] 
**Target** | Pointer to [**ChannelTarget**](ChannelTarget.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Optional tags to organize and filter notification history. | [optional] 
**SendAt** | Pointer to **time.Time** | Send the Push Notification later, at this time: ISO 8601 with a time zone, such as &#x60;2027-01-05T09:00:00Z&#x60;, up to 30 days ahead. The response is then &#x60;202&#x60; with a &#x60;schedule_id&#x60;, and nothing happens until that time. Send &#x60;send_at&#x60; or &#x60;send_in_seconds&#x60;, not both. | [optional] 
**SendInSeconds** | Pointer to **int32** | Send the Push Notification later, after this many seconds, up to 30 days. Use it when you do not know the current time. The response is then &#x60;202&#x60; with a &#x60;schedule_id&#x60;, and nothing happens until that time. | [optional] 

## Methods

### NewPushNotificationRequest

`func NewPushNotificationRequest(title string, ) *PushNotificationRequest`

NewPushNotificationRequest instantiates a new PushNotificationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPushNotificationRequestWithDefaults

`func NewPushNotificationRequestWithDefaults() *PushNotificationRequest`

NewPushNotificationRequestWithDefaults instantiates a new PushNotificationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *PushNotificationRequest) GetMetadata() map[string]MetadataValue`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *PushNotificationRequest) GetMetadataOk() (*map[string]MetadataValue, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *PushNotificationRequest) SetMetadata(v map[string]MetadataValue)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *PushNotificationRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetTitle

`func (o *PushNotificationRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PushNotificationRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PushNotificationRequest) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetMessage

`func (o *PushNotificationRequest) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *PushNotificationRequest) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *PushNotificationRequest) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *PushNotificationRequest) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetSubtitle

`func (o *PushNotificationRequest) GetSubtitle() string`

GetSubtitle returns the Subtitle field if non-nil, zero value otherwise.

### GetSubtitleOk

`func (o *PushNotificationRequest) GetSubtitleOk() (*string, bool)`

GetSubtitleOk returns a tuple with the Subtitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubtitle

`func (o *PushNotificationRequest) SetSubtitle(v string)`

SetSubtitle sets Subtitle field to given value.

### HasSubtitle

`func (o *PushNotificationRequest) HasSubtitle() bool`

HasSubtitle returns a boolean if a field has been set.

### GetIcon

`func (o *PushNotificationRequest) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *PushNotificationRequest) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *PushNotificationRequest) SetIcon(v string)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *PushNotificationRequest) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetInterruptionLevel

`func (o *PushNotificationRequest) GetInterruptionLevel() PushInterruptionLevel`

GetInterruptionLevel returns the InterruptionLevel field if non-nil, zero value otherwise.

### GetInterruptionLevelOk

`func (o *PushNotificationRequest) GetInterruptionLevelOk() (*PushInterruptionLevel, bool)`

GetInterruptionLevelOk returns a tuple with the InterruptionLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterruptionLevel

`func (o *PushNotificationRequest) SetInterruptionLevel(v PushInterruptionLevel)`

SetInterruptionLevel sets InterruptionLevel field to given value.

### HasInterruptionLevel

`func (o *PushNotificationRequest) HasInterruptionLevel() bool`

HasInterruptionLevel returns a boolean if a field has been set.

### GetMedia

`func (o *PushNotificationRequest) GetMedia() string`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *PushNotificationRequest) GetMediaOk() (*string, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *PushNotificationRequest) SetMedia(v string)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *PushNotificationRequest) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### GetRedirection

`func (o *PushNotificationRequest) GetRedirection() string`

GetRedirection returns the Redirection field if non-nil, zero value otherwise.

### GetRedirectionOk

`func (o *PushNotificationRequest) GetRedirectionOk() (*string, bool)`

GetRedirectionOk returns a tuple with the Redirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirection

`func (o *PushNotificationRequest) SetRedirection(v string)`

SetRedirection sets Redirection field to given value.

### HasRedirection

`func (o *PushNotificationRequest) HasRedirection() bool`

HasRedirection returns a boolean if a field has been set.

### GetActions

`func (o *PushNotificationRequest) GetActions() []PushNotificationAction`

GetActions returns the Actions field if non-nil, zero value otherwise.

### GetActionsOk

`func (o *PushNotificationRequest) GetActionsOk() (*[]PushNotificationAction, bool)`

GetActionsOk returns a tuple with the Actions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActions

`func (o *PushNotificationRequest) SetActions(v []PushNotificationAction)`

SetActions sets Actions field to given value.

### HasActions

`func (o *PushNotificationRequest) HasActions() bool`

HasActions returns a boolean if a field has been set.

### GetPayload

`func (o *PushNotificationRequest) GetPayload() map[string]interface{}`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *PushNotificationRequest) GetPayloadOk() (*map[string]interface{}, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *PushNotificationRequest) SetPayload(v map[string]interface{})`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *PushNotificationRequest) HasPayload() bool`

HasPayload returns a boolean if a field has been set.

### GetBadge

`func (o *PushNotificationRequest) GetBadge() int32`

GetBadge returns the Badge field if non-nil, zero value otherwise.

### GetBadgeOk

`func (o *PushNotificationRequest) GetBadgeOk() (*int32, bool)`

GetBadgeOk returns a tuple with the Badge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadge

`func (o *PushNotificationRequest) SetBadge(v int32)`

SetBadge sets Badge field to given value.

### HasBadge

`func (o *PushNotificationRequest) HasBadge() bool`

HasBadge returns a boolean if a field has been set.

### GetSound

`func (o *PushNotificationRequest) GetSound() string`

GetSound returns the Sound field if non-nil, zero value otherwise.

### GetSoundOk

`func (o *PushNotificationRequest) GetSoundOk() (*string, bool)`

GetSoundOk returns a tuple with the Sound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSound

`func (o *PushNotificationRequest) SetSound(v string)`

SetSound sets Sound field to given value.

### HasSound

`func (o *PushNotificationRequest) HasSound() bool`

HasSound returns a boolean if a field has been set.

### GetTarget

`func (o *PushNotificationRequest) GetTarget() ChannelTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *PushNotificationRequest) GetTargetOk() (*ChannelTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *PushNotificationRequest) SetTarget(v ChannelTarget)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *PushNotificationRequest) HasTarget() bool`

HasTarget returns a boolean if a field has been set.

### GetTags

`func (o *PushNotificationRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *PushNotificationRequest) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *PushNotificationRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *PushNotificationRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetSendAt

`func (o *PushNotificationRequest) GetSendAt() time.Time`

GetSendAt returns the SendAt field if non-nil, zero value otherwise.

### GetSendAtOk

`func (o *PushNotificationRequest) GetSendAtOk() (*time.Time, bool)`

GetSendAtOk returns a tuple with the SendAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendAt

`func (o *PushNotificationRequest) SetSendAt(v time.Time)`

SetSendAt sets SendAt field to given value.

### HasSendAt

`func (o *PushNotificationRequest) HasSendAt() bool`

HasSendAt returns a boolean if a field has been set.

### GetSendInSeconds

`func (o *PushNotificationRequest) GetSendInSeconds() int32`

GetSendInSeconds returns the SendInSeconds field if non-nil, zero value otherwise.

### GetSendInSecondsOk

`func (o *PushNotificationRequest) GetSendInSecondsOk() (*int32, bool)`

GetSendInSecondsOk returns a tuple with the SendInSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendInSeconds

`func (o *PushNotificationRequest) SetSendInSeconds(v int32)`

SetSendInSeconds sets SendInSeconds field to given value.

### HasSendInSeconds

`func (o *PushNotificationRequest) HasSendInSeconds() bool`

HasSendInSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



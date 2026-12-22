## 1.20.0

Adds team member targeting. Set `Users` on `PushNotificationInput` to the emails of team members on your account, and only their devices get the Push Notification. It works with `Send` and `Schedule`. `Users` cannot be combined with `Channels`, and an empty `Users` list returns an error instead of sending to the whole account.

## 1.19.0

Adds scheduling. Set `SendAt` or `SendInSeconds` and call `Notifications.Schedule`, `LiveActivities.ScheduleStream`, or `LiveActivities.ScheduleEndStream` to send it later, up to 30 days ahead. Use `Scheduled.List`, `Scheduled.Get`, and `Scheduled.Cancel` to check on a scheduled send or cancel it before it goes out.

## 1.18.0

Adds `RelevanceScore` to Live Activity start, update, and stream requests, so the Live Activity with the highest score shows first in the Dynamic Island and on the Lock Screen.

## 1.17.0

Live Activity `open_url` buttons can now open installed apps through their URL scheme, such as `spotify://` or `claude://code`. Set `DismissAfterAction: true` on an `open_url` `LiveActivityActionInput` to end the Live Activity when someone taps it.

## 1.16.0

Adds sounds for Push Notifications and Live Activities. Set `Sound` to one of the 30 sounds bundled with the ActivitySmith app, such as `coin` or `glitch`, to `default` for the sound picked in the app, or to `none` for no sound.

## 1.15.0

Adds Push Notification dismissal. Pass a notification ID to `Notifications.Dismiss` to clear a Push Notification you already sent from the Lock Screen and Notification Center. History keeps it. Also adds `Metrics.Create` to create a Lock Screen Widget metric and set its label and format, such as currency or percent, and `Devices.List` to list the iPhones and iPads paired to your account.

## 1.14.0

Adds the ability to replace a Push Notification you already sent with a new one.

## 1.13.0

Adds custom icons and interruption levels for Push Notifications. Set `Icon` to show a service logo or avatar on the notification, and `InterruptionLevel` to deliver it as `passive`, `active`, or `time-sensitive`.

## 1.12.0

Adds the new `value` Live Activity type.

## 1.11.0

This version adds support for Metadata and iOS deep links, and expands Tags support when updating or ending Live Activities.

## 1.10.0

### New Features

- **New Feature: Tags** — Organize and filter your Push Notification and Live Activity history using one or more tags.

## 1.9.0

### New Features

- **New Feature: App Icon Badge Count** - Show MRR, user counts, stock prices, and more on your ActivitySmith app icon.

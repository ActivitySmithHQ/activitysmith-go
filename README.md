# ActivitySmith Go SDK

[Documentation](https://activitysmith.com/docs/sdks/go)

## Installation

Install the ActivitySmith Go SDK with `go get`:

```bash
go get github.com/ActivitySmithHQ/activitysmith-go
```

## Quickstart

1. [Create an API key](https://activitysmith.com/app/keys)
2. Pass the API key into `activitysmithsdk.New`.

```go
package main

import (
	"os"

	activitysmithsdk "github.com/ActivitySmithHQ/activitysmith-go"
)

func main() {
	activitysmith, _ := activitysmithsdk.New(os.Getenv("ACTIVITYSMITH_API_KEY"))
}
```

## Push Notifications

### Send a Push Notification

Send an immediate notification for a completed task or event.

![Push Notification example for a new subscription event](https://cdn.activitysmith.com/features/new-subscription-push-notification.png)

```go
input := activitysmithsdk.PushNotificationInput{
	Title:   "New subscription 💸",
	Message: "Customer upgraded to Pro plan",
}

activitysmith.Notifications.Send(input)
```

### Custom Push Notification Icons

![Push Notifications with custom icons](https://cdn.activitysmith.com/features/push-notifications-with-custom-icons.png)

Set `Icon` to a publicly accessible HTTPS image URL to show a logo or avatar alongside a smaller ActivitySmith app icon. Host the image anywhere, such as on your own website or CDN. With a custom icon, iOS may omit the subtitle from the notification.

```go
input := activitysmithsdk.PushNotificationInput{
	Title:   "MRR just crossed $10,000 🎉",
	Message: "Up 18% this month from 31 new subscriptions.",
	Icon:    "https://example.com/icons/stripe.png",
}

activitysmith.Notifications.Send(input)
```

### Rich Push Notifications with Media

![Rich Push Notification with image](https://cdn.activitysmith.com/features/rich-push-notification-with-image-v2.png)

```go
input := activitysmithsdk.PushNotificationInput{
	Title:   "Homepage ready",
	Message: "Your agent finished the redesign.",
	Media:   "https://cdn.example.com/homepage-v2.png",
}

activitysmith.Notifications.Send(input)
```

Attach images, videos, or audio to your Push Notifications. Press and hold the notification to preview the media.

![Rich Push Notification with audio](https://cdn.activitysmith.com/features/rich-push-notification-with-audio-v2.png)

What will work:

- direct image URL: `.jpg`, `.png`, `.gif`, etc.
- direct audio file URL: `.mp3`, `.m4a`, etc.
- direct video file URL: `.mp4`, `.mov`, etc.
- URL that responds with a proper media `Content-Type`, even if the path has no extension

`Media` cannot be combined with `Actions`.

### Push Notifications with Redirection

Open a web page, run an iOS Shortcut, or open an app when someone taps the notification. `Redirection` supports:

- **HTTP/HTTPS:** Web pages, e.g. `https://example.com`
- **Shortcuts:** Run Jarvis with `shortcuts://run-shortcut?name=Jarvis` <!-- full-width -->
- **App deep links:** Installed apps or specific content within them
  - **Spotify:** A track, e.g. `spotify:track:6rqhFgbbKwnb9MLmUQDhG6`
  - **Termius:** `termius://` to open the app
  - **Claude:** `claude://code` to open the Code tab
  - **ChatGPT:** `chatgpt://` to open the app <!-- Verify ChatGPT URL scheme on iOS before publishing -->

```go
input := activitysmithsdk.PushNotificationInput{
	Title:       "Homepage ready",
	Message:     "Your agent finished the redesign.",
	Redirection: "https://github.com/acme/web/pull/482",
}

activitysmith.Notifications.Send(input)
```

### Actionable Push Notifications

![Actionable Push Notification with redirection and actions](https://cdn.activitysmith.com/features/actionable-push-notifications-2.png)

`open_url` actions open a web page, run an iOS Shortcut, or open an app when someone taps the button. Supported links:

- **HTTP/HTTPS:** Web pages, e.g. `https://example.com`
- **Shortcuts:** Run Jarvis with `shortcuts://run-shortcut?name=Jarvis` <!-- full-width -->
- **App deep links:** Installed apps or specific content within them
  - **Spotify:** A track, e.g. `spotify:track:6rqhFgbbKwnb9MLmUQDhG6`
  - **Termius:** `termius://` to open the app
  - **Claude:** `claude://code` to open the Code tab
  - **ChatGPT:** `chatgpt://` to open the app <!-- Verify ChatGPT URL scheme on iOS before publishing -->

Webhooks are executed by the ActivitySmith backend and must use HTTPS.

```go
input := activitysmithsdk.PushNotificationInput{
	Title:       "New subscription 💸",
	Message:     "Customer upgraded to Pro plan",
	Actions: []activitysmithsdk.PushNotificationAction{
		activitysmithsdk.PushAction(
			"Open CRM",
			"open_url",
			"https://crm.example.com/customers/cus_9f3a1d",
		),
		activitysmithsdk.PushAction(
			"Chat with Jarvis",
			"open_url",
			"shortcuts://run-shortcut?name=Jarvis",
		),
		activitysmithsdk.PushAction(
			"Start Onboarding Workflow",
			"webhook",
			"https://hooks.example.com/activitysmith/onboarding/start",
			activitysmithsdk.PushActionMethod("POST"),
			activitysmithsdk.PushActionBody(map[string]interface{}{
				"customer_id": "cus_9f3a1d",
				"plan":        "pro",
			}),
		),
	},
}

activitysmith.Notifications.Send(input)
```

### Interruption Levels

![Time Sensitive Push Notification](https://cdn.activitysmith.com/features/time-sensitive-push-notifications-v2.png)

Use `InterruptionLevel` to choose how urgently iOS presents a Push Notification. Omit it for normal delivery. Explicit `active` has the same behavior as the default.

| Value | Behavior |
| --- | --- |
| `passive` | Appears quietly in the notification list, without sound or waking the screen. |
| `active` | Normal delivery, subject to the device's notification settings and Focus. This is the default. |
| `time-sensitive` | Can bypass Scheduled Summary and Focus when the user allows Time Sensitive Notifications for ActivitySmith. |

See Apple's [interruption levels](https://developer.apple.com/documentation/usernotifications/unnotificationinterruptionlevel) for the system behavior.

The SDK also exports these values as `activitysmithsdk.PushInterruptionLevelPassive`, `activitysmithsdk.PushInterruptionLevelActive`, and `activitysmithsdk.PushInterruptionLevelTimeSensitive`.

#### Passive

```go
input := activitysmithsdk.PushNotificationInput{
	Title:             "Daily summary",
	Message:           "All scheduled jobs completed successfully.",
	InterruptionLevel: "passive",
}

activitysmith.Notifications.Send(input)
```

#### Active (default)

```go
input := activitysmithsdk.PushNotificationInput{
	Title:             "Deployment complete",
	Message:           "Your latest changes are live.",
	InterruptionLevel: "active",
}

activitysmith.Notifications.Send(input)
```

Removing the interruption level from this example produces the same delivery behavior.

#### Time Sensitive

```go
input := activitysmithsdk.PushNotificationInput{
	Title:             "🚨 checkout-api is down",
	Message:           "500 errors on 62% of requests. Customers can't complete payments.",
	InterruptionLevel: "time-sensitive",
}

activitysmith.Notifications.Send(input)
```

### Push Notification Sounds

Use `Sound` to choose the sound a Push Notification plays. Omit it to play the Push Notifications sound picked in the ActivitySmith app under Settings > Sounds.

| Value | Behavior |
| --- | --- |
| `default` | Plays the sound picked on the device. This is the same as omitting `Sound`. |
| `none` | Plays no sound. |
| A sound name | Plays one of the sounds bundled with the app: `arrive`, `bell`, `bells`, `bitflip`, `bloom`, `callout`, `chime`, `coin`, `corrupt`, `crest`, `cue`, `ding`, `drop`, `ember`, `emblem`, `flourish`, `glimmer`, `glint`, `glitch`, `lantern`, `nightfall`, `nudge`, `pixel`, `pop`, `signal`, `streak`, `tally`, `wand`, `whoosh`, or `zip`. |

Passive Push Notifications play no sound.

```go
input := activitysmithsdk.PushNotificationInput{
	Title:   "💸 New sale",
	Message: "Pro plan, $29/month",
	Sound:   "coin",
}

activitysmith.Notifications.Send(input)
```

### Replace a Push Notification

Every send returns a `notification_id`. Pass it to `replace` to update a Push Notification you already sent, for example when an incident you alerted on is resolved. The replacement takes the old notification's place on the Lock Screen and in history instead of stacking a second one. It arrives silently, without sound or waking the screen, and goes to the same recipients as the original.

Omit `metadata` or `tags` to keep their stored values.

```go
sent, err := activitysmith.Notifications.Send(activitysmithsdk.PushNotificationInput{
	Title:   "🚨 checkout-api is down",
	Message: "500 errors on 62% of requests.",
})
if err != nil {
	log.Fatal(err)
}

_, err = activitysmith.Notifications.Replace(sent.GetNotificationId(), activitysmithsdk.PushNotificationReplaceInput{
	Title:   "✅ checkout-api recovered",
	Message: "Error rate is back to normal. Incident resolved.",
})
```

### Dismiss a Push Notification

Pass the `notification_id` to `dismiss` when a Push Notification no longer needs attention, for example after you answered an agent's question somewhere else.

Dismissing clears it from the Lock Screen and Notification Center on every device it was sent to. History keeps it.

Devices clear the notification in the background, so it can take a moment.

```go
sent, err := activitysmith.Notifications.Send(activitysmithsdk.PushNotificationInput{
	Title:   "🙋 Agent needs your input",
	Message: "Approve the database migration?",
})
if err != nil {
	log.Fatal(err)
}

_, err = activitysmith.Notifications.Dismiss(sent.GetNotificationId())
```

## Live Activities

Choose the Live Activity type that matches what you want to show:

![Value Live Activity showing revenue with a growth badge](https://cdn.activitysmith.com/features/value-live-activity.png)

**Value**: Show a single value on your Lock Screen, such as revenue, a queue count, or a temperature.

![Stats Live Activity with six labeled sales metrics](https://cdn.activitysmith.com/features/stats-live-activity.png)

**Stats**: Show up to 8 labeled values on your Lock Screen, from revenue and orders to uptime and conversion.

![Alert Live Activity showing a customer reactivation update](https://cdn.activitysmith.com/features/alert-live-activity.png)

**Alert**: Show status updates with a clear message, badge, and icon. When you add an action button, `color` controls the button tint.

![Metrics Live Activity with CPU and memory values](https://cdn.activitysmith.com/features/metrics-live-activity-start.png)

**Metrics**: Track two related values with segmented bars, such as CPU and memory.

![Segmented Progress Live Activity showing a workflow step](https://cdn.activitysmith.com/features/update-live-activity.png)

**Segmented Progress**: Show progress through a known set of steps, like build, test, deploy, and verify.

![Progress Live Activity showing percentage completion](https://cdn.activitysmith.com/features/progress-live-activity.png)

**Progress**: Show percentage progress for jobs that move continuously toward completion.

![Timer Live Activity showing a benchmark run countdown](https://cdn.activitysmith.com/features/timer-live-activity.png)

**Timer**: Count down from a duration, or count up from 00:00 while a job runs.

### Start & Update Live Activity

Use a stable `streamKey` to identify the metric, job, deployment, or system you want to keep visible. The first `Stream(...)` call starts the Live Activity. Later calls with the same `streamKey` update it.

> [!WARNING]
> iOS limits how often a Live Activity can update. Short bursts that end, like deployment steps, are fine. If one Live Activity keeps updating more often than every couple of minutes, iOS throttles it until the budget refills, roughly an hour, even though the API still returns `200`. [Learn more](https://activitysmith.com/docs/live-activities#update-frequency-and-ios-limits)

#### Value

![Value Live Activity example](https://cdn.activitysmith.com/features/value-live-activity.png)

```go
activitysmith.LiveActivities.Stream(
	"revenue-today",
	activitysmithsdk.LiveActivityStreamInput{
		Title: "Revenue",
		Type:  "value",
		Value: "$1,240",
		Color: "green",
		Icon:  activitysmithsdk.AlertIcon("dollarsign.circle", "green"),
		Badge: activitysmithsdk.AlertBadge("↑ 18%", "purple"),
	},
)
```

Send a string or number in `value`. Strings keep their formatting, including currency symbols, units, and decimal places.

#### Stats

![Stats Live Activity example](https://cdn.activitysmith.com/features/stats-live-activity.png)

```go
activitysmith.LiveActivities.Stream(
	"sales-hourly",
	activitysmithsdk.LiveActivityStreamInput{
		Title:    "Sales",
		Subtitle: "last hour",
		Type:     "stats",
		Metrics: []activitysmithsdk.ActivityMetric{
			activitysmithsdk.Metric("Revenue", "$2430", activitysmithsdk.MetricColor("blue")),
			activitysmithsdk.Metric("Orders", "37", activitysmithsdk.MetricColor("green")),
			activitysmithsdk.Metric("Conversion", "4.8%", activitysmithsdk.MetricColor("magenta")),
			activitysmithsdk.Metric("Avg Order", "$65.68", activitysmithsdk.MetricColor("yellow")),
			activitysmithsdk.Metric("Refunds", "$84", activitysmithsdk.MetricColor("red")),
			activitysmithsdk.Metric("New Buyers", "18", activitysmithsdk.MetricColor("cyan")),
		},
	},
)
```

#### Alert

![Alert Live Activity example](https://cdn.activitysmith.com/features/alert-live-activity.png)

```go
activitysmith.LiveActivities.Stream(
	"customer-ops",
	activitysmithsdk.LiveActivityStreamInput{
		Title:   "Reactivation",
		Message: "Lumen came back after 2 weeks",
		Type:    activitysmithsdk.LiveActivityTypeAlert,
		Icon:    activitysmithsdk.AlertIcon("cloud.sun", "yellow"),
		Badge:   activitysmithsdk.AlertBadge("Customer", "magenta"),
	},
)
```

#### Metrics

![Metrics Live Activity example](https://cdn.activitysmith.com/features/metrics-live-activity-start.png)

```go
activitysmith.LiveActivities.Stream(
	"prod-web-1",
	activitysmithsdk.LiveActivityStreamInput{
		Title:    "Server Health",
		Subtitle: "prod-web-1",
		Type:     "metrics",
		Metrics: []activitysmithsdk.ActivityMetric{
			activitysmithsdk.Metric("CPU", 9, activitysmithsdk.MetricUnit("%")),
			activitysmithsdk.Metric("MEM", 45, activitysmithsdk.MetricUnit("%")),
		},
	},
)
```

#### Segmented Progress

![Segmented Progress Live Activity example](https://cdn.activitysmith.com/features/update-live-activity.png)

```go
activitysmith.LiveActivities.Stream(
	"nightly-backup",
	activitysmithsdk.LiveActivityStreamInput{
		Title:         "Nightly Backup",
		Subtitle:      "upload archive",
		Type:          "segmented_progress",
		NumberOfSteps: 3,
		CurrentStep:   2,
	},
)
```

#### Progress

![Progress Live Activity example](https://cdn.activitysmith.com/features/progress-live-activity.png)

```go
activitysmith.LiveActivities.Stream(
	"search-reindex",
	activitysmithsdk.LiveActivityStreamInput{
		Title:      "Search Reindex",
		Subtitle:   "catalog-v2",
		Type:       "progress",
		Percentage: 42,
	},
)
```

#### Timer

![Timer Live Activity example](https://cdn.activitysmith.com/features/timer-live-activity.png)

```go
activitysmith.LiveActivities.Stream(
	"benchmark-run",
	activitysmithsdk.LiveActivityStreamInput{
		Title:           "Benchmark Run",
		Subtitle:        "sampling",
		Type:            "timer",
		DurationSeconds: 300,
		Color:           "cyan",
	},
)
```

For a countdown, send `DurationSeconds`. You can update `Title`, `Subtitle`, `Color`, or any other visible field as the work changes. Leave `DurationSeconds` out unless you want to change the timer.

To start at 00:00 and count up, set `CountsDown` to `false` and leave out `DurationSeconds`.

To count down to a set time, send `TimerEndAt` instead of `DurationSeconds`. If the timer started earlier, also send `TimerStartAt`. The progress bar then shows the time already gone.

```go
startedAt := time.Date(2026, 11, 19, 1, 0, 0, 0, time.UTC)

activitysmith.LiveActivities.Stream(
	"nightly-backup",
	activitysmithsdk.LiveActivityStreamInput{
		Title:        "Nightly Backup",
		Subtitle:     "uploading archive",
		Type:         "timer",
		TimerStartAt: startedAt,
		TimerEndAt:   startedAt.Add(time.Hour),
	},
)
```

### End Live Activity

Call `EndStream(...)` with the same `streamKey` to dismiss the Live Activity. You can include final values before it is removed. Set `AutoDismissSeconds` or `AutoDismissMinutes` on `ContentState` to delay dismissal. Seconds take precedence when both are supplied. Use `WithAutoDismissSeconds(0)` or `WithAutoDismissMinutes(0)` for immediate dismissal.

```go
activitysmith.LiveActivities.EndStream(
    "prod-web-1",
    activitysmithsdk.LiveActivityStreamEndInput{
        ContentState: activitysmithsdk.LiveActivityContentStateInput{
            Title: "Server Health",
            Subtitle: "prod-web-1",
            Type: "metrics",
            Metrics: []activitysmithsdk.ActivityMetric{
                activitysmithsdk.Metric("CPU", 7, activitysmithsdk.MetricUnit("%")),
                activitysmithsdk.Metric("MEM", 38, activitysmithsdk.MetricUnit("%")),
            },
            AutoDismissSeconds: 30,
        },
    },
)
```

### Icons and Badges

Add more context to Live Activities with icons and badges.

#### Icon

Supported Live Activity types: `value`, `stats`, `alert`, `metrics`, `segmented_progress`, `progress`, and `timer`.

![Metrics Live Activity with an SF Symbol icon on the iPhone Lock Screen](https://cdn.activitysmith.com/features/metrics-live-activity-with-icon.png)

```go
activitysmith.LiveActivities.Stream(
	"prod-web-1",
	activitysmithsdk.LiveActivityStreamInput{
		Title:    "Server Health",
		Subtitle: "prod-web-1",
		Type:     "metrics",
		Icon:     activitysmithsdk.AlertIcon("server.rack", "blue"),
		Metrics: []activitysmithsdk.ActivityMetric{
			activitysmithsdk.Metric("CPU", 18, activitysmithsdk.MetricUnit("%")),
			activitysmithsdk.Metric("MEM", 42, activitysmithsdk.MetricUnit("%")),
		},
	},
)
```

The `Icon` symbol value is an Apple SF Symbol name. Browse the catalog with one of these tools:

- [ActivitySmith app](https://apps.apple.com/us/app/activitysmith/id6752254835) - Open Settings -> SF Symbols to browse 45 hand-picked icons ready to use
- [SF Symbols](https://developer.apple.com/sf-symbols/) - Apple's official macOS app
- [Interactful](https://apps.apple.com/app/interactful/id1528095640) - free third-party iOS app listing all SF Symbols under Foundations -> Iconography

#### Badge

Badges are supported by `value`, `alert`, `segmented_progress`, and `progress` Live Activities.

![Progress Live Activity with a badge on the iPhone Lock Screen](https://cdn.activitysmith.com/features/progress-live-activity-with-badge.png)

```go
activitysmith.LiveActivities.Stream(
	"nightly-database-backup",
	activitysmithsdk.LiveActivityStreamInput{
		Title:      "Nightly Database Backup",
		Subtitle:   "verify restore",
		Type:       "progress",
		Badge:      activitysmithsdk.AlertBadge("S3", "cyan"),
		Percentage: 62,
	},
)
```

### Colors

Choose from these colors for the Live Activity accent, including progress bars and action buttons, or apply them to an individual icon or badge:

`lime`, `green`, `cyan`, `blue`, `purple`, `magenta`, `red`, `orange`, `yellow`, `gray`

### Actions

![Metrics Live Activity with action](https://cdn.activitysmith.com/features/metrics-live-activity-action.png)

Live Activities can include an action button.

- `open_url`: Open a web page, run an iOS Shortcut, or open an app
- `webhook`: Trigger a backend GET/POST workflow

#### Open URL action

Open a web page, run an iOS Shortcut, or open an app when someone taps the button. Supported links:

- **HTTP/HTTPS:** Web pages, e.g. `https://example.com`
- **Shortcuts:** Run Jarvis with `shortcuts://run-shortcut?name=Jarvis` <!-- full-width -->
- **App deep links:** Installed apps or specific content within them
  - **Spotify:** A track, e.g. `spotify:track:6rqhFgbbKwnb9MLmUQDhG6`
  - **Termius:** `termius://` to open the app
  - **Claude:** `claude://code` to open the Code tab
  - **ChatGPT:** `chatgpt://` to open the app <!-- Verify ChatGPT URL scheme on iOS before publishing -->

```go
activitysmith.LiveActivities.Stream(
	"prod-web-1",
	activitysmithsdk.LiveActivityStreamInput{
		Title:    "Server Health",
		Subtitle: "prod-web-1",
		Type:     "metrics",
		Metrics: []activitysmithsdk.ActivityMetric{
			activitysmithsdk.Metric("CPU", 76, activitysmithsdk.MetricUnit("%")),
			activitysmithsdk.Metric("MEM", 52, activitysmithsdk.MetricUnit("%")),
		},
		Action: &activitysmithsdk.LiveActivityActionInput{
			Title: "Dashboard",
			Type:  "open_url",
			URL:   "https://status.example.com/servers/prod-web-1",
		},
	},
)
```

#### Apple Shortcut action

```go
activitysmith.LiveActivities.Stream(
	"prod-web-1",
	activitysmithsdk.LiveActivityStreamInput{
		Title:    "Server Health",
		Subtitle: "prod-web-1",
		Type:     "metrics",
		Metrics: []activitysmithsdk.ActivityMetric{
			activitysmithsdk.Metric("CPU", 76, activitysmithsdk.MetricUnit("%")),
			activitysmithsdk.Metric("MEM", 52, activitysmithsdk.MetricUnit("%")),
		},
		Action: &activitysmithsdk.LiveActivityActionInput{
			Title: "Chat with Jarvis",
			Type:  "open_url",
			URL:   "shortcuts://run-shortcut?name=Jarvis",
		},
	},
)
```

#### End after the tap

Set `dismiss_after_action` on an `open_url` button to end the Live Activity when someone taps it. The button opens its link, then the Live Activity ends.

```go
activitysmith.LiveActivities.Stream(
	"agent-review",
	activitysmithsdk.LiveActivityStreamInput{
		Title:   "Review Ready",
		Message: "Claude finished the checkout refactor.",
		Type:    "alert",
		Color:   "green",
		Action: &activitysmithsdk.LiveActivityActionInput{
			Title:              "Open Claude",
			Type:               "open_url",
			URL:                "claude://code",
			DismissAfterAction: true,
		},
	},
)
```

#### Webhook action

```go
activitysmith.LiveActivities.Stream(
	"search-reindex",
	activitysmithsdk.LiveActivityStreamInput{
		Title:         "Reindexing product search",
		Subtitle:      "Shard 7 of 12",
		Type:          "segmented_progress",
		NumberOfSteps: 12,
		CurrentStep:   7,
		Action: &activitysmithsdk.LiveActivityActionInput{
			Title:  "Pause Reindex",
			Type:   "webhook",
			URL:    "https://ops.example.com/hooks/search/reindex/pause",
			Method: "POST",
			Body: map[string]interface{}{
				"job_id":       "reindex-2026-03-19",
				"requested_by": "activitysmith-go",
			},
		},
	},
)
```

#### Secondary action

![Segmented Progress Live Activity with View Logs and Rollback buttons](https://cdn.activitysmith.com/features/live-activity-guide/secondary-action.png)

Use `secondary_action` when you want a second button beside the primary `action`.

The secondary action button is supported for `value`, `alert`, `segmented_progress`, and `progress` Live Activities. Both buttons use the same `open_url`, `webhook`, and Apple Shortcut payload shapes.

```go
activitysmith.LiveActivities.Stream(
	"deploy-payments-api",
	activitysmithsdk.LiveActivityStreamInput{
		Title:         "Deploying payments-api",
		Subtitle:      "Running database migrations",
		Type:          "segmented_progress",
		NumberOfSteps: 5,
		CurrentStep:   3,
		Color:         "blue",
		Icon:          activitysmithsdk.AlertIcon("shippingbox", "purple"),
		Badge:         activitysmithsdk.AlertBadge("Prod", "green"),
		Action: &activitysmithsdk.LiveActivityActionInput{
			Title: "View Logs",
			Type:  "open_url",
			URL:   "https://ci.example.com/deploys/482",
		},
		SecondaryAction: &activitysmithsdk.LiveActivityActionInput{
			Title:  "Rollback",
			Type:   "webhook",
			URL:    "https://deploy.example.com/hooks/rollback",
			Method: "POST",
			Body: map[string]interface{}{
				"service":   "payments-api",
				"deploy_id": "482",
			},
		},
	},
)
```

### Live Activity Sounds

Starting a Live Activity plays the Live Activities sound picked in the ActivitySmith app. Updates and ends are silent. Set `Sound` on a start, update, or end to choose its sound, with the same values as [Push Notification Sounds](#push-notification-sounds). A sound on an update or end plays only while the screen is on. Use it for moments that need attention, such as a failed step.

```go
activitysmith.LiveActivities.Stream(
	"deploy-api",
	activitysmithsdk.LiveActivityStreamInput{
		Title:         "Deploying API",
		Subtitle:      "Step 3 failed",
		Type:          "segmented_progress",
		NumberOfSteps: 4,
		CurrentStep:   3,
		Color:         "red",
		Sound:         "glitch",
	},
)
```

### Live Activity Priority

When several Live Activities run at once, iOS shows one in the Dynamic Island and lists the rest on the Lock Screen. Set `RelevanceScore` when you start or update a Live Activity to choose the order. Send a number from 0 to 100. Higher numbers show first. Leave it out, and iOS picks the order. The score changes only the order. Every Live Activity is still delivered. A Live Activity keeps its score until you send a new one.

```go
relevanceScore := float32(90)

activitysmith.LiveActivities.Stream(
	"deploy-api",
	activitysmithsdk.LiveActivityStreamInput{
		Title:          "Deploying API",
		Subtitle:       "Step 2 of 4",
		Type:           "segmented_progress",
		NumberOfSteps:  4,
		CurrentStep:    2,
		RelevanceScore: &relevanceScore,
	},
)
```

## Lock Screen Widgets

![Lock screen widgets](https://cdn.activitysmith.com/features/lock-screen-widgets.png)

ActivitySmith lets you display any value on your Lock Screen with widgets - SaaS metrics, revenue, signups, uptime, habits, or anything else you want to track. Send a value to a metric key, add a widget to your Lock Screen, and it fetches the latest value automatically.

Use the metric key to update its value. The first value creates the metric.

```go
activitysmith.Metrics.Update("deploy.success_rate", 99.9)
```

String metric values work too.

```go
activitysmith.Metrics.Update("prod.status", "healthy")
```

### Create a metric

Use `create` to set the label and how widgets show the value, such as currency, percent, or a unit. Omitted fields keep their current values, so you can call it every time your app starts.

```go
activitysmith.Metrics.Create("mrr", activitysmithsdk.MetricInput{
	Label:        "MRR",
	Format:       "currency",
	CurrencyCode: "USD",
})

activitysmith.Metrics.Update("mrr", 12450)
```

You can also create and edit metrics in the [web app](https://activitysmith.com/app/widgets).

![Create widget metric](https://cdn.activitysmith.com/features/create-widget-metric-v2.png)

## App Icon Badge

![ActivitySmith app icon with an App Icon Badge](https://cdn.activitysmith.com/features/badge-count.png)

Show the number you care about on your ActivitySmith app icon. Track MRR, a customer count, a stock price, or any other value you want to keep in view.

App Icon Badge requires Push Notifications enabled. On your iPhone, open Settings > ActivitySmith > Notifications and turn on Allow Notifications.

### Set or update the badge value

```go
activitysmith.BadgeCount(8333)
```

### Clear the badge

Pass `0` to clear the badge.

```go
activitysmith.BadgeCount(0)
```

## Scheduling

Send a Push Notification or a Live Activity update later instead of right now. ActivitySmith stores the request and sends it at the time you pick, so your script can exit right after it schedules. See [Scheduling](https://activitysmith.com/docs/scheduling) for how scheduled sends work.

### Schedule a Push Notification

Call `Schedule` with `SendInSeconds` to send it after a delay. `Send` sends right away and refuses timing fields:

```go
scheduled, err := activitysmith.Notifications.Schedule(activitysmithsdk.PushNotificationInput{
	Title:         "Standup in 5 minutes",
	SendInSeconds: 300,
})
if err != nil {
	log.Fatal(err)
}

fmt.Println(scheduled.GetScheduleId())
```

Nothing is sent yet. The result is the scheduled send. Keep its schedule ID to check on it or cancel it.

To send at an exact time, set `SendAt` instead. Choose a time up to 30 days ahead. Set `SendAt` or `SendInSeconds`, not both.

```go
_, err = activitysmith.Notifications.Schedule(activitysmithsdk.PushNotificationInput{
	Title:  "Your trial ends tomorrow",
	SendAt: time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC),
})
```

### Schedule Live Activity Updates

`ScheduleStream` and `ScheduleEndStream` take the same inputs as `Stream` and `EndStream`. This starts a 15-minute timer in one minute and ends it 16 minutes from now:

```go
_, err = activitysmith.LiveActivities.ScheduleStream(
	"standup-timer",
	activitysmithsdk.LiveActivityStreamInput{
		Title:           "Standup",
		Type:            "timer",
		DurationSeconds: 900,
		SendInSeconds:   60,
	},
)

_, err = activitysmith.LiveActivities.ScheduleEndStream(
	"standup-timer",
	activitysmithsdk.LiveActivityStreamEndInput{
		SendInSeconds: 960,
	},
)
```

Updates to the same stream go out in order of their send times.

### List and Cancel Scheduled Sends

List what is still waiting:

```go
result, err := activitysmith.Scheduled.List(activitysmithsdk.ScheduledListInput{
	Status: activitysmithsdk.ScheduledStatusScheduled,
})
if err != nil {
	log.Fatal(err)
}
for _, send := range result.GetScheduled() {
	fmt.Println(send.GetScheduleId(), send.GetKind(), send.GetSendAt())
}
```

Cancel a scheduled send before it goes out:

```go
_, err = activitysmith.Scheduled.Cancel("sch_4f2a9c1e7b3d5a8e6c0f1b2d")
```

After it goes out, `Get` shows the result, such as the `notification_id` it created:

```go
send, err := activitysmith.Scheduled.Get("sch_4f2a9c1e7b3d5a8e6c0f1b2d")
if err != nil {
	log.Fatal(err)
}
fmt.Println(send.GetStatus(), send.GetResult())
```

## Metadata

Metadata adds extra information to Push Notification and Live Activity details in ActivitySmith. It does not appear in the notification or Live Activity on your device.

```go
activitysmith.Notifications.Send(activitysmithsdk.PushNotificationInput{
    Title: "New subscription 💸",
    Message: "Customer upgraded to Pro plan",
    Metadata: map[string]any{
        "customer_id": "382",
        "plan": "Pro",
        "amount": 29,
        "trial": false,
    },
})

activitysmith.LiveActivities.Stream("customer-import", activitysmithsdk.LiveActivityStreamInput{
    ContentState: activitysmithsdk.LiveActivityContentStateInput{
        Title: "Customer Import",
        Type: "progress",
        Percentage: 60,
    },
    Metadata: map[string]any{
        "job_id": "import-382",
        "records": 1200,
    },
})
```

Values can be strings, numbers, or booleans. Metadata supports up to 50 entries and 16 KB of JSON, with keys up to 100 characters and strings up to 4,000 characters. Nested objects, arrays, and null values are not supported.

## Tags

Use Tags to organize and filter Push Notification and Live Activity history. Tags are created automatically when you first use them.

```go
activitysmith.Notifications.Send(activitysmithsdk.PushNotificationInput{
    Title: "New subscription 💸",
    Message: "Customer upgraded to Pro plan",
    Tags: []string{"user:382", "billing"},
})
```

When you update or end a Live Activity, leave `Tags` nil to keep existing Tags, supply a slice to replace them, or pass `Tags: []string{}` to clear them.

```go
activitysmith.LiveActivities.Update(activitysmithsdk.LiveActivityUpdateInput{
    ActivityID: "YOUR_ACTIVITY_ID",
    ContentState: activitysmithsdk.LiveActivityContentStateInput{
        Title: "Customer Import",
        Percentage: 60,
    },
    Tags: []string{},
})
```

## Channels

Use `Channels` to target specific team members or devices when sending Push Notifications, Live Activities, or App Icon Badge updates. Omit it for account-wide delivery.

```go
activitysmith.Notifications.Send(activitysmithsdk.PushNotificationInput{
	Title:    "New subscription 💸",
	Message:  "Customer upgraded to Pro plan",
	Channels: []string{"sales", "customer-success"},
})

activitysmith.LiveActivities.Stream(
	"nightly-backup",
	activitysmithsdk.LiveActivityStreamInput{
		Title:         "Nightly database backup",
		NumberOfSteps: 3,
		CurrentStep:   1,
		Type:          "segmented_progress",
		Channels:      []string{"ios-builds"},
	},
)

activitysmith.BadgeCount(3, "sales", "customer-success")
```

To send a Push Notification only to named [team members](https://activitysmith.com/docs/team#send-to-one-team-member), use `Users` with the email each one signs in with. It works for Push Notifications only. Do not combine it with `Channels`.

```go
activitysmith.Notifications.Send(activitysmithsdk.PushNotificationInput{
	Title:   "Northwind is yours",
	Message: "Wants a demo for 25 people.",
	Users:   []string{"maria@example.com"},
})
```

## Paired Devices

List the iPhones and iPads paired to your account, for example to check that a device is paired before you send. Active devices come first:

```go
result, err := activitysmith.Devices.List(activitysmithsdk.DeviceListInput{})
if err != nil {
	log.Fatal(err)
}

for _, device := range result.GetDevices() {
	fmt.Println(device.GetDeviceName(), device.GetSystemName(), device.GetIsActive())
}
```

An empty list means no device is paired. Install ActivitySmith on your iPhone, sign in with the same account, and allow notifications. Channel-scoped API keys cannot list devices.

Pass `IncludeInactive` to also list devices that can no longer receive deliveries:

```go
result, err := activitysmith.Devices.List(activitysmithsdk.DeviceListInput{
	IncludeInactive: true,
})
```

## Error Handling

SDK calls return `response, err`, so check `err` after every call.

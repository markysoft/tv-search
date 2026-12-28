package components

import (
	"fmt"
	"time"

	"tv-search/internal/search"
)

func uniqueChannels(events []search.Event) []search.Event {
	seen := make(map[string]struct{}, len(events))
	channels := make([]search.Event, 0, len(events))
	for _, event := range events {
		if _, ok := seen[event.ChannelUUID]; ok {
			continue
		}
		seen[event.ChannelUUID] = struct{}{}
		channels = append(channels, event)
	}
	return channels
}

func hasChannel(events []search.Event, channelUUID string) bool {
	for _, event := range events {
		if event.ChannelUUID == channelUUID {
			return true
		}
	}
	return false
}

func channelTagClass(selectedChannel, channelUUID string) string {
	if selectedChannel == channelUUID {
		return "is-primary"
	}
	return "is-secondary"
}

func channelTagAction(channelUUID, selectedChannel string) string {
	if channelUUID == selectedChannel {
		return "$channel = ''; @get('/search')"
	}
	return fmt.Sprintf("$channel = %q; @get('/search')", channelUUID)
}

func fmtTime(ts int64) string {
	return time.Unix(ts, 0).Format("15:04")
}

func fmtDay(ts int64) string {
	t := time.Unix(ts, 0)
	now := time.Now()
	ty, tm, td := now.Date()
	today := time.Date(ty, tm, td, 0, 0, 0, 0, time.Local)
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)

	switch {
	case day.Equal(today):
		return "Today"
	case day.Equal(today.AddDate(0, 0, 1)):
		return "Tomorrow"
	default:
		return t.Format("Mon 2 Jan")
	}
}

// buttonClass returns the Bulma modifiers for a record button in a given state.
func buttonClass(state string) string {
	switch state {
	case "scheduled":
		return "is-success"
	case "failed":
		return "is-danger"
	default:
		return "is-link"
	}
}

func buttonLabel(state string) string {
	switch state {
	case "scheduled":
		return "Scheduled ✓"
	case "failed":
		return "Retry"
	default:
		return "Record"
	}
}

package tvh

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchEpgReturnsAllChannelsFull(t *testing.T) {
	client := New("http://192.168.0.233:9981", http.DefaultClient)
	ctx := context.Background()
	matches, err := client.SearchEPG(ctx, "hobbs", "title", "", 5)

	assert.NoError(t, err)
	assert.NotEmpty(t, matches)

	// minimal check that we got all required fields for each recording
	for i, match := range matches {
		assert.NotEmpty(t, match.EventID, "match %d: UUID", i)
		assert.NotEmpty(t, match.ChannelName, "match %d: ChannelName", i)
		assert.NotEmpty(t, match.ChannelUUID, "match %d: ChannelUUID", i)
		assert.NotEmpty(t, match.Start, "match %d: Start", i)
		assert.NotEmpty(t, match.Stop, "match %d: Stop", i)
		assert.NotEmpty(t, match.Title, "match %d: Title", i)
		assert.NotEmpty(t, match.Summary, "match %d: Summary", i)
	}
	assert.NotEmpty(t, matches)
	assert.NoError(t, err)
}

func TestGetScheduledRecordings(t *testing.T) {
	client := New("http://192.168.0.233:9981", http.DefaultClient)
	ctx := context.Background()
	recs, err := client.GetScheduledRecordings(ctx)

	assert.NoError(t, err)
	assert.NotEmpty(t, recs)

	// minimal check that we got all required fields for each recording
	for i, match := range recs {
		assert.NotEmpty(t, match.EventID, "match %d: UUID", i)
		assert.NotEmpty(t, match.UUID, "match %d: UUID", i)
		assert.NotEmpty(t, match.ChannelName, "match %d: ChannelName", i)
		assert.NotEmpty(t, match.ChannelUUID, "match %d: ChannelUUID", i)
		assert.NotEmpty(t, match.Start, "match %d: Start", i)
		assert.NotEmpty(t, match.Stop, "match %d: Stop", i)
		assert.NotEmpty(t, match.Title, "match %d: Title", i)
		assert.NotEmpty(t, match.Summary, "match %d: Summary", i)
	}
}

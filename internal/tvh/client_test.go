package tvh

import (
	"context"
	_ "embed"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

//go:embed testdata/title-search.json
var titleSearchResponse []byte

func TestSearchEpgMapsEvents(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/epg/events/grid", r.URL.Path)
		assert.Equal(t, "5", r.URL.Query().Get("limit"))
		assert.JSONEq(t, `[{"field":"title","type":"string","value":"hobbs"}]`, r.URL.Query().Get("filter"))
		assert.Empty(t, r.URL.Query().Get("channel"))
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(titleSearchResponse); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()

	client := New(server.URL, server.Client())
	matches, err := client.SearchEPG(context.Background(), "hobbs", "title", "", 5)

	assert.NoError(t, err)
	assert.Len(t, matches, 4)

	// minimal check that we got all required fields for each match
	for i, match := range matches {
		assert.NotEmpty(t, match.EventID, "match %d: EventID", i)
		assert.NotEmpty(t, match.EventID, "match %d: EventID", i)
		assert.NotEmpty(t, match.ChannelName, "match %d: ChannelName", i)
		assert.NotEmpty(t, match.ChannelUUID, "match %d: ChannelUUID", i)
		assert.NotEmpty(t, match.Start, "match %d: Start", i)
		assert.NotEmpty(t, match.Stop, "match %d: Stop", i)
		assert.NotEmpty(t, match.Title, "match %d: Title", i)
		assert.NotEmpty(t, match.Summary, "match %d: Summary", i)
	}
}

package search

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tv-search/internal/config"
	"tv-search/internal/tvh"
)

func TestSearchMarksScheduledEvents(t *testing.T) {
	now := time.Now().Unix()
	var recordingRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var entries any
		switch r.URL.Path {
		case "/api/epg/events/grid":
			var filters []tvh.Filter
			if err := json.Unmarshal([]byte(r.URL.Query().Get("filter")), &filters); err != nil || len(filters) != 1 {
				t.Errorf("invalid filter: %q", r.URL.Query().Get("filter"))
				http.Error(w, "invalid filter", http.StatusBadRequest)
				return
			}
			if filters[0].Field == "title" {
				entries = []tvh.Event{
					{EventID: 2, Start: now + 20, Stop: now + 200},
					{EventID: 1, Start: now + 10, Stop: now + 100},
					{EventID: 0, Start: now + 30, Stop: now + 300},
				}
			} else {
				entries = []tvh.Event{
					{EventID: 1, Start: now + 10, Stop: now + 100},
					{EventID: 3, Start: now + 40, Stop: now + 400},
					{EventID: 4, Start: now - 20, Stop: now - 10},
				}
			}
		case "/api/dvr/entry/grid_upcoming":
			recordingRequests.Add(1)
			entries = []tvh.Entry{{EventID: 1}, {EventID: 0}, {EventID: 99}}
		default:
			http.NotFound(w, r)
			return
		}
		if err := json.NewEncoder(w).Encode(struct {
			Entries any `json:"entries"`
		}{Entries: entries}); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()

	svc := New(tvh.New(server.URL, server.Client()), &config.Config{})
	events, err := svc.Search(context.Background(), "hobbs", "", true, 3)
	require.NoError(t, err)
	require.Len(t, events, 3)
	assert.Equal(t, []int64{1, 2, 0}, []int64{events[0].EventID, events[1].EventID, events[2].EventID})
	assert.True(t, events[0].Scheduled)
	assert.False(t, events[1].Scheduled)
	assert.False(t, events[2].Scheduled)
	assert.EqualValues(t, 1, recordingRequests.Load())
}

func TestSearchReturnsScheduledRecordingsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/epg/events/grid":
			err := json.NewEncoder(w).Encode(struct {
				Entries []tvh.Event `json:"entries"`
			}{Entries: []tvh.Event{{EventID: 1, Stop: time.Now().Add(time.Hour).Unix()}}})
			if err != nil {
				t.Errorf("write response: %v", err)
			}
		case "/api/dvr/entry/grid_upcoming":
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	svc := New(tvh.New(server.URL, server.Client()), &config.Config{})
	events, err := svc.Search(context.Background(), "hobbs", "", false, 5)
	assert.ErrorContains(t, err, "/api/dvr/entry/grid_upcoming")
	assert.Nil(t, events)
}

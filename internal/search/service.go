package search

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"tv-search/internal/config"
	"tv-search/internal/tvh"
)

type Service struct {
	tvh       *tvh.Client
	preferred string

	mu   sync.Mutex
	uuid string // cached DVR config uuid
}

type Event struct {
	tvh.Event
	Scheduled bool
}

func New(c *tvh.Client, cfg *config.Config) *Service {
	return &Service{tvh: c, preferred: cfg.DVRConfig}
}

// Search finds upcoming events matching the query in the title and optionally
// the summary, limited to the channel identified by channel when provided.
// Tvheadend's string filters are case-insensitive regexes, so user input is
// quoted before it goes into the filter.
func (s *Service) Search(ctx context.Context, query, channel string, includeSummary bool, limit int) ([]Event, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}

	fields := []string{"title"}
	if includeSummary {
		fields = append(fields, "summary")
	}

	events := make([]tvh.Event, 0)
	seen := make(map[int64]struct{})
	for _, field := range fields {

		matches, err := s.tvh.SearchEPG(ctx, query, field, channel, limit)
		if err != nil {
			return nil, err
		}
		for _, event := range matches {
			if _, ok := seen[event.EventID]; ok {
				continue
			}
			seen[event.EventID] = struct{}{}
			events = append(events, event)
		}
	}

	now := time.Now().Unix()
	upcoming := make([]tvh.Event, 0, len(events))
	for _, e := range events {
		if e.Stop > now {
			upcoming = append(upcoming, e)
		}
	}
	sort.SliceStable(upcoming, func(i, j int) bool { return upcoming[i].Start < upcoming[j].Start })
	if limit >= 0 && len(upcoming) > limit {
		upcoming = upcoming[:limit]
	}

	if len(upcoming) == 0 {
		return []Event{}, nil
	}
	recordings, err := s.tvh.GetScheduledRecordings(ctx)
	if err != nil {
		return nil, err
	}
	scheduled := make(map[int64]struct{}, len(recordings))
	for _, recording := range recordings {
		if recording.EventID != 0 {
			scheduled[recording.EventID] = struct{}{}
		}
	}
	results := make([]Event, 0, len(upcoming))
	for _, event := range upcoming {
		_, isScheduled := scheduled[event.EventID]
		results = append(results, Event{Event: event, Scheduled: isScheduled})
	}
	return results, nil
}

// Record schedules a one-off recording for an EPG event.
func (s *Service) Record(ctx context.Context, eventID int64) error {
	uuid, err := s.configUUID(ctx)
	if err != nil {
		return err
	}
	return s.tvh.CreateByEvent(ctx, uuid, eventID)
}

func (s *Service) configUUID(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.uuid != "" {
		return s.uuid, nil
	}
	cfgs, err := s.tvh.DVRConfigs(ctx)
	if err != nil {
		return "", err
	}
	if len(cfgs) == 0 {
		return "", errors.New("tvh: no DVR configurations returned")
	}

	chosen := cfgs[0]
	for _, c := range cfgs {
		if s.preferred != "" && c.Name == s.preferred {
			chosen = c
		}
	}
	// Full uuid on purpose: create_by_event accepts a truncated prefix and
	// then quietly falls back to the default profile.
	s.uuid = chosen.UUID
	return s.uuid, nil
}

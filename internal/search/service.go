package search

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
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

func New(c *tvh.Client, cfg *config.Config) *Service {
	return &Service{tvh: c, preferred: cfg.DVRConfig}
}

// Search finds upcoming events whose title matches query and optionally belong
// to the channel identified by channel.
// Tvheadend's string filters are case-insensitive regexes, so user input is
// quoted before it goes into the filter.
func (s *Service) Search(ctx context.Context, query, channel string, limit int) ([]tvh.Event, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}

	filters, err := json.Marshal([]map[string]string{{
		"field": "title",
		"type":  "string",
		"value": regexp.QuoteMeta(query),
	}})
	if err != nil {
		return nil, err
	}

	events, err := s.tvh.SearchEPG(ctx, string(filters), channel, limit)
	if err != nil {
		return nil, err
	}

	// The grid returns past events too; keep only things still running or ahead.
	now := time.Now().Unix()
	upcoming := make([]tvh.Event, 0, len(events))
	for _, e := range events {
		if e.Stop > now {
			upcoming = append(upcoming, e)
		}
	}
	sort.Slice(upcoming, func(i, j int) bool { return upcoming[i].Start < upcoming[j].Start })

	return upcoming, nil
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

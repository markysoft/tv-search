package tvh

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	base string
	http *http.Client
}

func New(base string) *Client {
	return &Client{
		base: strings.TrimRight(base, "/"),
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

// Event is one EPG entry. Only the fields we need are declared; the decoder
// ignores the rest (genre, channelNumber, etc.).
type Event struct {
	EventID     int64  `json:"eventId"`
	ChannelName string `json:"channelName"`
	ChannelUUID string `json:"channelUuid"`
	Start       int64  `json:"start"`
	Stop        int64  `json:"stop"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
}

type DVRConfig struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type grid[T any] struct {
	Entries    []T `json:"entries"`
	TotalCount int `json:"totalCount"`
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	u := c.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("tvh: GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("tvh: GET %s: %s: %s", path, resp.Status, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// SearchEPG queries /api/epg/events/grid. filterJSON is the raw value for the
// `filter` parameter, e.g. [{"field":"title","type":"string","value":"news"}];
// an empty string means no filter (every event).
func (c *Client) SearchEPG(ctx context.Context, filterJSON string, limit int) ([]Event, error) {
	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	if filterJSON != "" {
		q.Set("filter", filterJSON)
	}

	var g grid[Event]
	if err := c.get(ctx, "/api/epg/events/grid", q, &g); err != nil {
		return nil, err
	}
	return g.Entries, nil
}

func (c *Client) DVRConfigs(ctx context.Context) ([]DVRConfig, error) {
	var g grid[DVRConfig]
	if err := c.get(ctx, "/api/dvr/config/grid", nil, &g); err != nil {
		return nil, err
	}
	return g.Entries, nil
}

// CreateByEvent schedules a one-off timer for an EPG event.
// Parameters are sent form-encoded, which Tvheadend's HTTP API accepts.
func (c *Client) CreateByEvent(ctx context.Context, configUUID string, eventID int64) error {
	form := url.Values{}
	form.Set("config_uuid", configUUID)
	form.Set("event_id", strconv.FormatInt(eventID, 10))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.base+"/api/dvr/entry/create_by_event", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("tvh: create_by_event: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tvh: create_by_event: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

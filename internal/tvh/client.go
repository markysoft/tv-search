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
)

type Client struct {
	base       string
	httpClient *http.Client
}

func New(base string, client *http.Client) *Client {
	return &Client{
		base:       strings.TrimRight(base, "/"),
		httpClient: client,
	}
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
	resp, err := c.httpClient.Do(req)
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
// `filter` parameter; channel optionally restricts results by exact channel
// name or UUID.
func (c *Client) SearchEPG(ctx context.Context, filterJSON, channel string, limit int) ([]Event, error) {
	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	if filterJSON != "" {
		q.Set("filter", filterJSON)
	}
	if channel != "" {
		q.Set("channel", channel)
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

	resp, err := c.httpClient.Do(req)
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

package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const calendarDay = 24 * time.Hour

var dashboardParts = map[string]time.Duration{"summary": 15 * time.Second, "ranks": 30 * time.Second, "trend": time.Minute}

type dashboardWindow struct {
	Name          string `json:"name"`
	From          int64  `json:"from"`
	Until         int64  `json:"until"` // exclusive, including only elapsed time today
	Previous      int64  `json:"previous"`
	PreviousUntil int64  `json:"previous_until"`
}

func parseWindow(q url.Values, now time.Time) (dashboardWindow, error) {
	now = now.UTC()
	today := now.Truncate(calendarDay)
	start, end := today, today.Add(calendarDay)
	win := dashboardWindow{Name: q.Get("range")}
	invalid := errors.New("invalid calendar range")
	if mode := q.Get("compare"); mode != "" && mode != "previous" && mode != "year" {
		return win, invalid
	}
	switch win.Name {
	case "", "all":
		win.Name = "all"
		return win, nil
	case "today":
	case "yesterday":
		start, end = today.Add(-calendarDay), today
	case "7d":
		start = today.Add(-6 * calendarDay)
	case "30d":
		start = today.Add(-29 * calendarDay)
	case "90d":
		start = today.Add(-89 * calendarDay)
	case "custom":
		var err error
		if start, err = time.Parse(time.DateOnly, q.Get("from")); err != nil {
			return win, invalid
		}
		if end, err = time.Parse(time.DateOnly, q.Get("to")); err != nil {
			return win, invalid
		}
		if start.UnixMilli() < 0 || end.Before(start) || end.After(today) || end.Sub(start) >= 366*calendarDay {
			return win, invalid
		}
		end = end.Add(calendarDay)
	default:
		return win, invalid
	}
	width := end.Sub(start).Milliseconds()
	win.From, win.Until = start.UnixMilli(), min(now.UnixMilli()+1, end.UnixMilli())
	win.Previous, win.PreviousUntil = win.From-width, win.Until-width
	if q.Get("compare") == "year" {
		year := start.Year() - 1
		lastDay := time.Date(year, start.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		win.Previous = time.Date(year, start.Month(), min(start.Day(), lastDay), 0, 0, 0, 0, time.UTC).UnixMilli()
		win.PreviousUntil = win.Previous + (win.Until - win.From)
	}
	return win, nil
}

// Immutable query results, never HTTP responses: locale, session data and
// address attribution are not shared. An invalidated flight may finish for
// its caller, but cannot publish into the next generation of the cache.
type dashboardKey struct {
	part, name, metric         string
	start, day, last, previous int64
}
type dashboardEntry struct {
	ready   chan struct{}
	data    *dashboardData
	expires time.Time
}
type dashboardCache struct {
	mu    sync.Mutex
	items map[dashboardKey]*dashboardEntry
}

func (c *dashboardCache) invalidate() { c.mu.Lock(); c.items = nil; c.mu.Unlock() }

func (c *dashboardCache) get(ctx context.Context, key dashboardKey, ttl time.Duration, load func() (*dashboardData, error)) (*dashboardData, error) {
	for {
		c.mu.Lock()
		if e := c.items[key]; e != nil {
			if wait := e.ready; wait != nil {
				c.mu.Unlock()
				select {
				case <-wait:
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			if time.Now().Before(e.expires) {
				c.mu.Unlock()
				return e.data, nil
			}
			delete(c.items, key)
		}
		if len(c.items) >= 16 {
			var first dashboardKey
			var oldest time.Time
			for k, e := range c.items {
				if e.ready == nil && (oldest.IsZero() || e.expires.Before(oldest)) {
					first, oldest = k, e.expires
				}
			}
			if oldest.IsZero() {
				c.mu.Unlock()
				return nil, errors.New("dashboard busy")
			}
			delete(c.items, first)
		}
		if c.items == nil {
			c.items = make(map[dashboardKey]*dashboardEntry)
		}
		entry := &dashboardEntry{ready: make(chan struct{})}
		c.items[key] = entry
		c.mu.Unlock()
		data, err := load()
		c.mu.Lock()
		close(entry.ready)
		entry.ready = nil
		if err != nil && c.items[key] == entry {
			delete(c.items, key)
		}
		entry.data = data
		entry.expires = time.Now().Add(ttl)
		c.mu.Unlock()
		return data, err
	}
}

type dashboardData struct {
	Window   dashboardWindow `json:"window"`
	Stored   StoredStats     `json:"stored"`
	Delayed  int64           `json:"total_delayed_ms"`
	Verified int64           `json:"total_verified_post_auth_ms"`
	Traffic  TrafficTotals   `json:"traffic"`
	Before   *dashboardData  `json:"before,omitempty"`
	Partial  bool            `json:"partial,omitempty"`
	Delays   []IPDelay       `json:"ip_delays,omitempty"`
	Bucket   string          `json:"bucket,omitempty"`
}

func (w *Web) dashboardPart(rw http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	part := q.Get("part")
	now := time.Now().UTC()
	if part == "live" {
		live := map[string]any{}
		if w.snapshot != nil {
			live = w.snapshot()
		}
		sendJSON(rw, 200, map[string]any{"runtime": live, "ip_geo": w.statsGeo(StoredStats{}, live, nil), "timezone": "UTC"})
		return
	}
	if part == "" {
		part = "summary"
	}
	ttl := dashboardParts[part]
	win, err := parseWindow(q, now)
	metric := q.Get("metric")
	if ttl == 0 || err != nil || !validTrend(metric) {
		sendJSON(rw, 400, map[string]string{"error": "统计范围或指标无效"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 13*time.Second)
	defer cancel()
	key := dashboardKey{part: part, name: win.Name, metric: metric, start: win.From, day: now.Unix() / 86400, last: (win.Until - 1) / calendarDay.Milliseconds(), previous: win.Previous}
	data, err := w.store.dashboard.get(ctx, key, ttl, func() (*dashboardData, error) {
		var active []liveDelay
		if (part != "trend" || metric == "delay" || metric == "traffic") && w.snapshot != nil {
			if snapshot, ok := w.snapshot()["live"].(LiveStats); ok {
				active = snapshot.measured
			}
		}
		return w.store.readDashboard(ctx, part, metric, win, active, now)
	})
	if err != nil {
		sendJSON(rw, 503, map[string]string{"error": "统计暂不可用，请重试或缩短日期范围"})
		return
	}
	if part == "ranks" {
		sendJSON(rw, 200, struct {
			*dashboardData
			Geo map[string]IPAttribution `json:"ip_geo"`
		}{data, w.statsGeo(data.Stored, nil, data.Delays)})
		return
	}
	sendJSON(rw, 200, data)
}

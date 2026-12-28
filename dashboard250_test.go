package main

import (
	"container/list"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func sampleStore250(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(filepath.Join(t.TempDir(), "sample.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func seed250(t *testing.T, s *Store, ip string, at time.Time, seconds int, sent int) int64 {
	t.Helper()
	id, err := s.Start(ip+":1234", ip, "ssh", at)
	if err != nil {
		t.Fatal(err)
	}
	if seconds > 0 {
		if err = s.finish(id, time.Duration(seconds)*time.Second, "closed", "finished", uint64(sent), 2, 200*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.Exec("UPDATE connections SET ended_at=started_at+duration_ms WHERE id=?", id); err != nil {
			t.Fatal(err)
		}
	}
	return id
}
func TestDashboard250Periods(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 30, 0, 0, time.UTC)
	midnight := now.Truncate(calendarDay)
	ctx := context.Background()
	s := sampleStore250(t)
	for _, bad := range []string{"range=bad", "range=custom&from=2026-03-01&to=2026-03-02", "range=custom&from=2026-03-01&to=2026-02-28", "range=custom&from=2024-01-01&to=2026-01-01"} {
		q, _ := url.ParseQuery(bad)
		if _, err := parseWindow(q, now); err == nil {
			t.Fatal(bad)
		}
	}
	for _, name := range []string{"today", "yesterday", "7d", "30d", "90d", "custom"} {
		win, err := parseWindow(url.Values{"range": {name}, "from": {"2026-02-01"}, "to": {"2026-03-01"}}, now)
		if err != nil || win.Until-win.From != win.PreviousUntil-win.Previous || win.PreviousUntil > win.From {
			t.Fatalf("%s %v %+v", name, err, win)
		}
	}
	seed250(t, s, "192.0.2.3", midnight.Add(-23*time.Hour), 2, 8)
	seed250(t, s, "192.0.2.4", midnight.Add(-time.Hour), 1, 3)
	id := seed250(t, s, "192.0.2.1", midnight, 60, 12)
	seed250(t, s, "192.0.2.1", midnight.Add(time.Minute), 3, 8)
	ongoing := seed250(t, s, "192.0.2.2", midnight.Add(time.Hour), 0, 0)
	aid, err := s.Attempt(AuthRecord{ConnectionID: id, At: midnight.UnixMilli() + 1, Username: "sample", Method: "publickey"})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.AttemptResult(aid, "rejected"); err != nil {
		t.Fatal(err)
	}
	samples := []liveDelay{{ID: ongoing, DelayedMS: 500, BytesSent: 15, VerifiedPostAuthMS: 200}, {ID: ongoing, DelayedMS: 50}, {ID: id, DelayedMS: 100, BytesSent: 4}, {ID: 9999, DelayedMS: 88}}
	win, _ := parseWindow(url.Values{"range": {"today"}}, now)
	read := func(part, metric string) *dashboardData {
		t.Helper()
		d, err := s.readDashboard(ctx, part, metric, win, samples, now)
		if err != nil {
			t.Fatal(part, metric, err)
		}
		return d
	}
	d := read("summary", "")
	if d.Stored.Connections != 3 || d.Before.Stored.Connections != 1 || d.Stored.AuthRejected != 1 || d.Stored.UniqueIPs != 2 || d.Delayed != 900 || d.Verified != 200 || d.Traffic.BytesSent != 35 || d.Traffic.BytesReceived != 4 {
		t.Fatalf("wrong current/previous totals: %+v", d)
	}
	d = read("ranks", "")
	if len(d.Delays) != 2 || d.Delays[0].IP != "192.0.2.2" || d.Stored.Sources[0].Count != 2 || len(d.Stored.Methods) != 1 {
		t.Fatal("rank mismatch")
	}
	for metric, expected := range map[string]int64{"counts": 3, "delay": 900, "traffic": 35, "ips": 2, "peak": 1} {
		d = read("trend", metric)
		var total int64
		for _, p := range d.Stored.Daily {
			if metric == "peak" {
				total = max(total, p.Connections)
			} else {
				total += p.Connections
			}
		}
		if total != expected {
			t.Fatal(metric, total, expected)
		}
	}
	win = dashboardWindow{Name: "all"}
	if read("summary", "").Stored.Connections != 5 || read("ranks", "").Stored.Sources[0].Count != 2 {
		t.Fatal("all failed")
	}
	var total int64
	for _, p := range read("trend", "counts").Stored.Daily {
		total += p.Connections
	}
	if total != 5 {
		t.Fatal(total)
	}
}

func TestDashboard250LeapDay(t *testing.T) {
	now := time.Date(2024, 2, 29, 4, 30, 0, 0, time.UTC)
	w, err := parseWindow(url.Values{"range": {"today"}, "compare": {"year"}}, now)
	if err != nil || time.UnixMilli(w.Previous).UTC().Format(time.DateOnly) != "2023-02-28" || w.Until-w.From != w.PreviousUntil-w.Previous {
		t.Fatal(w, err)
	}
}

func TestDashboard250PeakBoundary(t *testing.T) {
	s := sampleStore250(t)
	day := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	now := day.Add(4 * time.Hour)
	seed250(t, s, "192.0.2.1", day.Add(-time.Hour), 3*3600, 5)
	seed250(t, s, "192.0.2.2", day.Add(time.Minute), 3590, 5)
	seed250(t, s, "192.0.2.3", day.Add(2*time.Hour), 10, 5)
	win, _ := parseWindow(url.Values{"range": {"today"}}, now)
	d, err := s.readDashboard(context.Background(), "trend", "peak", win, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	for i, n := range []int64{2, 2, 1, 0, 0} {
		if d.Stored.Daily[i].Connections != n {
			t.Fatal(i, d.Stored.Daily)
		}
	}
}

func TestDashboard250Cache(t *testing.T) {
	s := sampleStore250(t)
	ctx := context.Background()
	var n atomic.Int32
	var wg sync.WaitGroup
	get := func() {
		defer wg.Done()
		_, err := s.dashboard.get(ctx, dashboardKey{}, time.Minute, func() (*dashboardData, error) { n.Add(1); return &dashboardData{}, nil })
		if err != nil {
			t.Error(err)
		}
	}
	for range 16 {
		wg.Add(1)
		go get()
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatal("cache miss")
	}
	seed250(t, s, "192.0.2.1", time.Now().Add(-48*time.Hour), 1, 1)
	wg.Add(1)
	get()
	if n.Load() != 2 {
		t.Fatal("write")
	}
	if err := s.Prune(time.Now(), 1); err != nil {
		t.Fatal(err)
	}
	wg.Add(1)
	get()
	if n.Load() != 3 {
		t.Fatal("prune")
	}
	if _, _, err := s.ClearRecords(ctx); err != nil {
		t.Fatal(err)
	}
	wg.Add(1)
	get()
	if n.Load() != 4 {
		t.Fatal("clear")
	}
}

func TestDashboard250InvalidatedFlight(t *testing.T) {
	var cache dashboardCache
	started, finish, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	key := dashboardKey{part: "summary"}
	ctx := context.Background()
	go func() {
		defer close(done)
		_, _ = cache.get(ctx, key, time.Minute, func() (*dashboardData, error) { close(started); <-finish; return &dashboardData{Delayed: 1}, nil })
	}()
	<-started
	cache.invalidate()
	next := func() (*dashboardData, error) { return &dashboardData{Delayed: 2}, nil }
	v, err := cache.get(ctx, key, time.Minute, next)
	close(finish)
	<-done
	if err != nil || v.Delayed != 2 {
		t.Fatal(err)
	}
	cached, err := cache.get(ctx, key, time.Minute, next)
	if err != nil || cached != v {
		t.Fatal("stale result replaced newer data")
	}
	for i := range 30 {
		_, _ = cache.get(ctx, dashboardKey{start: int64(i)}, time.Minute, next)
	}
	if len(cache.items) > 16 {
		t.Fatal("cache not bounded")
	}
}

func TestDashboard250LocalAttribution(t *testing.T) {
	s := sampleStore250(t)
	now := time.Now()
	ctx := context.Background()
	geo := &GeoDB{cfg: GeoConfig{Enabled: true, CacheSize: 4, CacheTTL: time.Hour}, cache: map[string]*list.Element{}, order: list.New()}
	for i, ip := range []string{"192.0.2.1", "192.0.2.2"} {
		seed250(t, s, ip, now.Add(-time.Minute), 1, 10)
		geo.cache[ip] = geo.order.PushFront(&geoCacheEntry{key: ip, used: now, value: IPAttribution{CountryISO: "EX", Province: "Example", ASN: uint(64512 + i)}})
	}
	w := Web{store: s, geo: geo}
	q := url.Values{"country": {"ex"}, "asn": {"AS64513"}, "online": {"0"}}
	f, ok := w.recordFilter(ctx, httptest.NewRecorder(), q)
	if !ok {
		t.Fatal("filter")
	}
	p, err := s.ListIPs(ctx, f)
	if err != nil || len(p.Items) != 1 || p.Items[0].IP != "192.0.2.2" {
		t.Fatal(p.Total, err)
	}
}

func TestDashboard250Records(t *testing.T) {
	s := sampleStore250(t)
	now := time.Now().UTC()
	ctx := context.Background()
	seed250(t, s, "192.0.2.1", now.Add(-time.Minute), 10, 7)
	id := seed250(t, s, "192.0.2.2", now.Add(-10*time.Second), 0, 0)
	if _, err := s.Attempt(AuthRecord{ConnectionID: id, At: now.UnixMilli(), Method: "publickey", Username: "sample"}); err != nil {
		t.Fatal(err)
	}
	w := &Web{store: s, snapshot: func() map[string]any {
		return map[string]any{"live": LiveStats{measured: []liveDelay{{ID: id, BytesSent: 300, DelayedMS: 800}}}}
	}}
	parse := func(params string) RecordFilter {
		t.Helper()
		q, _ := url.ParseQuery(params)
		f, ok := w.recordFilter(ctx, httptest.NewRecorder(), q)
		if !ok {
			t.Fatal(params)
		}
		return f
	}
	for _, tc := range []struct {
		q string
		n int64
	}{{"online=1&method=publickey&username=sample&delay_min=800&traffic_max=300&traffic_min=300", 1}, {"online=0&reason=finished&duration_min=9999&duration_max=10000", 1}, {"delay_max=100", 0}, {"from=2000-01-01&to=2001-01-01", 0}, {"traffic_min=10", 1}, {"online=1&method=password", 0}} {
		f := parse(tc.q)
		out, err := s.ListIPs(ctx, f)
		if err != nil || out.Total != tc.n || int64(len(out.Items)) != tc.n {
			t.Fatal(tc.q, err, out.Total)
		}
		records, err := s.List(ctx, f)
		if err != nil || records.Total != tc.n {
			t.Fatal(tc.q, err, records.Total)
		}
	}
	for sort := range recordSorts {
		for _, dir := range []string{"asc", "desc"} {
			f := parse("sort=" + sort + "&dir=" + dir + "&limit=1")
			out, err := s.ListIPs(ctx, f)
			if err != nil || len(out.Items) != 1 || out.Total != 2 {
				t.Fatal(sort, dir, err)
			}
			if sort == "traffic" && (out.Items[0].LatestID == id) != (dir == "desc") {
				t.Fatal(dir)
			}
			if _, err = s.List(ctx, f); err != nil {
				t.Fatal(sort, err)
			}
		}
	}
	for _, bad := range []string{"from=oops", "delay_min=-1", "duration_min=90&duration_max=0", "sort=unsupported", "dir=other", "online=2", "asn=oops"} {
		q, _ := url.ParseQuery(bad)
		if _, ok := w.recordFilter(ctx, httptest.NewRecorder(), q); ok {
			t.Fatal(bad)
		}
	}
}

func TestDashboard250Builds(t *testing.T) {
	build := BuildInfo{"20", strings.Repeat("a", 40), "2026-12-28T01:00:00Z"}
	remote := build
	remote.Number = "21"
	meta, _ := json.Marshal(remote)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") != "" {
			w.WriteHeader(304)
			return
		}
		w.Header().Set("ETag", `"test"`)
		fmt.Fprintf(w, `{"tag_name":"v2.5.0","body":%q}`, buildPrefix+string(meta)+" -->")
	}))
	defer upstream.Close()
	c := NewReleaseChecker("2.5.0")
	defer c.Close()
	c.status.Build = build
	c.endpoint = upstream.URL
	for range 2 {
		c.Refresh(true)
		c.wg.Wait()
		s := c.Snapshot()
		if !s.UpdateAvailable || s.Kind != "rebuild" || s.LatestBuild != remote {
			t.Fatal(s.Kind, s.Error)
		}
		c.attempted = time.Time{}
		c.next = time.Time{}
	}
	for n, kind := range map[string]string{"19": "ahead", "20": "current", "": "unknown", "21": "rebuild"} {
		s := c.Snapshot()
		s.LatestBuild.Number = n
		s.compare()
		if s.Kind != kind {
			t.Fatal(n, s.Kind)
		}
	}
	s := c.Snapshot()
	s.Build = BuildInfo{}
	s.compare()
	if s.Kind != "custom" || s.UpdateAvailable {
		t.Fatal(s.Kind)
	}
}

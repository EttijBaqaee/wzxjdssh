package main

import (
	"container/heap"
	"context"
	"database/sql"
	"time"
)

func validTrend(metric string) bool {
	switch metric {
	case "", "counts", "ips", "traffic", "delay", "peak":
		return true
	}
	return false
}

// The first two series are compatible with DailyPoint on the existing API.
// Other metrics use the same two columns internally and are labelled at the UI.
func (d *dashboardData) trend(ctx context.Context, tx *sql.Tx, metric string, now time.Time, active []liveDelay) error {
	w := d.Window
	start, until := w.From, w.Until
	if w.Name == "all" {
		until = now.UnixMilli() + 1
		var first string
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MIN(day),'') FROM analytics_days WHERE connections>0 OR attempts>0`).Scan(&first); err != nil {
			return err
		}
		f, err := time.Parse(time.DateOnly, first)
		if err != nil || f.After(now) {
			f = now.Truncate(calendarDay)
		}
		start = min(f.UnixMilli(), now.Truncate(calendarDay).Add(-29*calendarDay).UnixMilli())
	}
	step := calendarDay.Milliseconds()
	fmt := time.DateOnly
	d.Bucket = "day"
	if until-start <= step {
		step = time.Hour.Milliseconds()
		fmt = "2006-01-02 15:04"
		d.Bucket = "hour"
	} else if until-start > 93*step {
		step *= 7
		d.Bucket = "week"
	}
	// Bound response size even when retention is disabled for years.
	if until-start > 120*step {
		step *= ((until-start-1)/(120*step) + 1)
		d.Bucket = "weeks"
	}
	points := make([]DailyPoint, (until-start+step-1)/step)
	for i := range points {
		points[i].Day = time.UnixMilli(start + int64(i)*step).UTC().Format(fmt)
	}
	d.Stored.Daily = points
	if metric == "peak" {
		return peakTrend(ctx, tx, points, start, until, step)
	}
	query := `SELECT (started_at-?)/?,COUNT(DISTINCT ip),0 FROM connections WHERE started_at>=? AND started_at<? GROUP BY 1`
	args := []any{start, step, start, until}
	switch metric {
	case "counts", "":
		if d.Bucket == "hour" {
			query = `SELECT (started_at-?)/?,COUNT(*),0 FROM connections WHERE started_at>=? AND started_at<? GROUP BY 1
    UNION ALL SELECT (at-?)/?,0,COUNT(*) FROM auth_attempts WHERE at>=? AND at<? GROUP BY 1`
			args = append(args, args...)
		} else {
			query = `SELECT (unixepoch(day)*1000-?)/?,SUM(connections),SUM(attempts) FROM analytics_days WHERE day>=? AND day<=? GROUP BY 1`
			args = []any{start, step, time.UnixMilli(start).UTC().Format(time.DateOnly), time.UnixMilli(until - 1).UTC().Format(time.DateOnly)}
		}
	case "traffic", "delay":
		columns := `SUM(MAX(0,c.bytes_sent,COALESCE(l.sent,0))),SUM(MAX(0,c.bytes_received,COALESCE(l.received,0)))`
		if metric == "delay" {
			columns = `SUM(MAX(0,c.delayed_ms,COALESCE(l.delay,0))),0`
		}
		query = `WITH ` + dashboardLive + ` SELECT (c.started_at-?)/?,` + columns + ` FROM connections c LEFT JOIN live l ON l.id=c.id WHERE c.started_at>=? AND c.started_at<? GROUP BY 1`
		args = append([]any{sampleJSON(active)}, args...)
	}
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var i int
		var a, b int64
		if err = rows.Scan(&i, &a, &b); err != nil {
			return err
		}
		if i >= 0 && i < len(points) {
			points[i].Connections += a
			points[i].Attempts += b
		}
	}
	return rows.Err()
}

type endTimes []int64

func (h endTimes) Len() int           { return len(h) }
func (h endTimes) Less(i, j int) bool { return h[i] < h[j] }
func (h endTimes) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *endTimes) Push(v any)        { *h = append(*h, v.(int64)) }
func (h *endTimes) Pop() any          { old := *h; last := old[len(old)-1]; *h = old[:len(old)-1]; return last }

// Each peak occurs either at a bucket boundary or when a connection starts.
// Scan in index order and retain only the end times of concurrent sessions.
func peakTrend(ctx context.Context, tx *sql.Tx, points []DailyPoint, start, until, step int64) error {
	rows, err := tx.QueryContext(ctx, `SELECT MAX(started_at,?1),COALESCE(ended_at,?2) FROM connections
 WHERE started_at<?2 AND (ended_at IS NULL OR ended_at>?1) ORDER BY started_at,id`, start, until)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ends endTimes
	expire := func(at int64) {
		for len(ends) > 0 && ends[0] <= at {
			heap.Pop(&ends)
		}
	}
	next := 0
	carry := func(limit int) {
		for ; next < limit; next++ {
			expire(start + int64(next)*step)
			points[next].Connections = int64(len(ends))
		}
	}
	for rows.Next() {
		var a, b int64
		if err = rows.Scan(&a, &b); err != nil {
			return err
		}
		if b <= a {
			continue
		}
		i := int((a - start) / step)
		carry(i + 1)
		expire(a)
		heap.Push(&ends, b)
		points[i].Connections = max(points[i].Connections, int64(len(ends)))
	}
	carry(len(points))
	return rows.Err()
}

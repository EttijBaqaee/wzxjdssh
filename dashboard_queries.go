package main

import (
	"context"
	"database/sql"
	"time"
)

// Durations and traffic belong to the connection's start cohort. Authentication
// events have their own timestamps. Do not interpolate traffic across dates.
var verifiedSQL = verifiedExpression("t")

// Reduce duplicate live samples before joining to a record. An obsolete sample
// can neither resurrect a pruned row nor double count already committed bytes.
const dashboardLive = `live AS (SELECT CAST(json_extract(value,'$.id') AS INTEGER) AS id,
 MAX(json_extract(value,'$.delayed_ms')) AS delay, MAX(json_extract(value,'$.verified_post_auth_ms')) AS verified,
 MAX(json_extract(value,'$.bytes_sent')) AS sent,MAX(json_extract(value,'$.bytes_received')) AS received
 FROM json_each(?) GROUP BY 1)`

func (s *Store) readDashboard(ctx context.Context, part, metric string, win dashboardWindow, active []liveDelay, now time.Time) (*dashboardData, error) {
	tx, err := s.reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	d := &dashboardData{Window: win}
	switch part {
	case "trend":
		err = d.trend(ctx, tx, metric, now, active)
	case "ranks":
		err = d.rankings(ctx, tx, active, now)
	case "summary":
		if err = d.totals(ctx, tx, active); err != nil {
			return nil, err
		}
		if err = tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT connections FROM analytics_days WHERE day=?),0)`, now.Format(time.DateOnly)).Scan(&d.Stored.Today); err != nil {
			return nil, err
		}
		if win.Name != "all" {
			d.Before = &dashboardData{Window: dashboardWindow{Name: "previous", From: win.Previous, Until: win.PreviousUntil}}
			if err = d.Before.totals(ctx, tx, active); err != nil {
				return nil, err
			}
			err = tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM analytics_days WHERE day<=? AND (connections>0 OR attempts>0))`, time.UnixMilli(win.Previous).UTC().Format(time.DateOnly)).Scan(&d.Partial)
		}
	}
	if err != nil {
		return nil, err
	}
	return d, tx.Commit()
}

func (d *dashboardData) totals(ctx context.Context, tx *sql.Tx, active []liveDelay) error {
	s, w := &d.Stored, d.Window
	if w.Name == "all" {
		rows, err := tx.QueryContext(ctx, `SELECT key,value FROM analytics_totals`)
		if err != nil {
			return err
		}
		values := map[string]*int64{"connections": &s.Connections, "active": &s.Active, "attempts": &s.Attempts, "rejected": &s.Rejected, "auth_rejected": &s.AuthRejected, "probe_blocked": &s.ProbeBlocked, "delayed_ms": &d.Delayed, "verified_ms": &d.Verified, "bytes_sent": &d.Traffic.BytesSent, "bytes_received": &d.Traffic.BytesReceived}
		for rows.Next() {
			var k string
			var n int64
			if err = rows.Scan(&k, &n); err != nil {
				rows.Close()
				return err
			}
			if v := values[k]; v != nil {
				*v = n
			}
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM analytics_ips`).Scan(&s.UniqueIPs); err != nil {
			return err
		}
	} else {
		err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(DISTINCT c.ip),COUNT(*) FILTER(WHERE c.ended_at IS NULL),
  COUNT(*) FILTER(WHERE status='rejected'),COUNT(*) FILTER(WHERE status='probe_blocked'),COALESCE(SUM(MAX(0,c.delayed_ms)),0),
  COALESCE(SUM(MAX(0,c.bytes_sent)),0),COALESCE(SUM(MAX(0,c.bytes_received)),0),COALESCE(SUM(`+verifiedSQL+`),0)
  FROM connections c LEFT JOIN simulated_sessions t ON t.connection_id=c.id WHERE c.started_at>=? AND c.started_at<?`, w.From, w.Until).Scan(&s.Connections, &s.UniqueIPs, &s.Active, &s.Rejected, &s.ProbeBlocked, &d.Delayed, &d.Traffic.BytesSent, &d.Traffic.BytesReceived, &d.Verified)
		if err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(*) FILTER(WHERE result='rejected') FROM auth_attempts WHERE at>=? AND at<?`, w.From, w.Until).Scan(&s.Attempts, &s.AuthRejected); err != nil {
			return err
		}
	}
	if len(active) == 0 {
		return nil
	}
	var delay, verified, sent, received int64
	err := tx.QueryRowContext(ctx, `WITH `+dashboardLive+` SELECT COALESCE(SUM(MAX(0,l.delay-MAX(0,c.delayed_ms))),0),
 COALESCE(SUM(MAX(0,l.verified-(`+verifiedSQL+`))),0),COALESCE(SUM(MAX(0,l.sent-MAX(0,c.bytes_sent))),0),COALESCE(SUM(MAX(0,l.received-MAX(0,c.bytes_received))),0)
 FROM live l CROSS JOIN connections c ON c.id=l.id LEFT JOIN simulated_sessions t ON t.connection_id=c.id
 WHERE ? OR (c.started_at>=? AND c.started_at<?)`, sampleJSON(active), w.Name == "all", w.From, w.Until).Scan(&delay, &verified, &sent, &received)
	if err != nil {
		return err
	}
	d.Delayed += delay
	d.Verified += verified
	d.Traffic.BytesSent += sent
	d.Traffic.BytesReceived += received
	return nil
}

func (d *dashboardData) rankings(ctx context.Context, tx *sql.Tx, active []liveDelay, now time.Time) error {
	s, w := &d.Stored, d.Window
	for _, g := range []struct {
		kind  string
		dest  *[]Ranking
		query string
	}{
		{"sources", &s.Sources, ""},
		{"clients", &s.ClientVersions, `SELECT client_version,COUNT(*) FROM connections WHERE started_at>=? AND started_at<? AND client_version<>'' GROUP BY client_version`},
		{"methods", &s.Methods, `SELECT method,COUNT(*) FROM auth_attempts WHERE at>=? AND at<? GROUP BY method`},
		{"usernames", &s.Usernames, `SELECT username,COUNT(*) FROM auth_attempts WHERE at>=? AND at<? GROUP BY username`},
		{"passwords", &s.Passwords, `SELECT CASE WHEN enc='base64' THEN '[Base64] '||name ELSE name END,COUNT(*) FROM (SELECT ` + passwordExpression("") + ` AS name,CASE WHEN method='password' THEN encoding ELSE 'utf8' END AS enc FROM auth_attempts WHERE at>=? AND at<?) WHERE name IS NOT NULL GROUP BY name,enc`},
	} {
		if g.kind == "sources" && w.Name != "all" {
			continue
		}
		query := g.query + ` ORDER BY 2 DESC,1 LIMIT 10`
		args := []any{w.From, w.Until}
		if w.Name == "all" {
			query = `SELECT CASE WHEN encoding='base64' THEN '[Base64] '||name ELSE name END,n FROM analytics_groups WHERE kind=? ORDER BY n DESC,id LIMIT 10`
			args = []any{g.kind}
			if g.kind == "sources" {
				query = `SELECT ip,connections FROM analytics_ips ORDER BY connections DESC,ip LIMIT 10`
				args = nil
			}
		}
		rows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		*g.dest = []Ranking{}
		for rows.Next() {
			var item Ranking
			if err = rows.Scan(&item.Name, &item.Count); err != nil {
				rows.Close()
				return err
			}
			*g.dest = append(*g.dest, item)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
	}
	if w.Name == "all" {
		var err error
		d.Delays, err = allDelayRanks(ctx, tx, active)
		return err
	}
	// Materialize one row per IP, not one ranked row per connection. Resolve the
	// exact winning ID only for the ten winners using the IP/time index.
	pre, join, delay := "WITH ", "", "MAX(0,c.delayed_ms)"
	args := []any{}
	if len(active) != 0 {
		pre += dashboardLive + ", "
		join = " LEFT JOIN live l ON l.id=c.id "
		delay = "MAX(0,c.delayed_ms,COALESCE(l.delay,0))"
		args = append(args, sampleJSON(active))
	}
	args = append(args, now.UnixMilli(), w.From, w.Until, w.From, w.Until, now.UnixMilli())
	rows, err := tx.QueryContext(ctx, pre+`grouped AS MATERIALIZED (
 SELECT c.ip,COUNT(*) AS n,SUM(`+delay+`) AS delayed, MAX(`+delay+`) AS best,
 MAX(CASE WHEN c.ended_at IS NULL THEN MAX(0,?-c.started_at) ELSE c.duration_ms END) AS longest
 FROM connections c `+join+` WHERE c.started_at>=? AND c.started_at<? GROUP BY c.ip),
 busiest AS (SELECT ip,n FROM grouped ORDER BY n DESC,ip LIMIT 10),
 winners AS MATERIALIZED (SELECT * FROM grouped WHERE delayed>0 ORDER BY longest DESC,delayed DESC,ip LIMIT 10)
 SELECT ip,n,0,0,0,0 FROM busiest UNION ALL
 SELECT g.ip,0,g.delayed,g.longest,(SELECT id FROM connections WHERE ip=g.ip AND started_at>=? AND started_at<?
 ORDER BY CASE WHEN ended_at IS NULL THEN MAX(0,?-started_at) ELSE duration_ms END DESC,id DESC LIMIT 1),g.best FROM winners g
 ORDER BY 2 DESC,4 DESC,3 DESC,1`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	s.Sources = []Ranking{}
	for rows.Next() {
		var item IPDelay
		var n int64
		if err = rows.Scan(&item.IP, &n, &item.DelayedMS, &item.LongestMS, &item.LongestConnectionID, &item.MaxDelayedMS); err != nil {
			return err
		}
		if n > 0 {
			s.Sources = append(s.Sources, Ranking{Name: item.IP, Count: n})
		} else {
			d.Delays = append(d.Delays, item)
		}
	}
	return rows.Err()
}

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type recordOptions struct {
	enabled          bool
	where            string
	args             []any
	now              int64
	order, direction string
	samples          []liveDelay
}

// Only these internal identifiers can ever become part of ORDER BY.
var recordSorts = map[string][2]string{
	"last": {"last_seen", "started_at"}, "first": {"first_seen", "started_at"}, "connections": {"n", "started_at"},
	"active": {"online", "(ended_at IS NULL)"}, "attempts": {"attempts", "auth_attempts"}, "duration": {"longest", "elapsed"},
	"delay": {"total_delay", "delay"}, "traffic": {"traffic", "(sent+received)"},
}

func (w *Web) recordFilter(ctx context.Context, rw http.ResponseWriter, q url.Values) (RecordFilter, bool) {
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	f := RecordFilter{Page: page, Limit: limit, Last: q.Get("page") == "last", IP: q.Get("ip"), Username: q.Get("username"), Status: q.Get("status")}
	fail := func(msg string) (RecordFilter, bool) {
		sendJSON(rw, 400, map[string]string{"error": msg})
		return f, false
	}
	if len(f.IP) > 128 || len(f.Username) > 4096 || len(f.Status) > 64 || len(q.Get("reason")) > 128 || len(q.Get("method")) > 64 || len(q.Get("country")) > 80 {
		return fail("筛选条件过长")
	}
	const invalid = "筛选条件无效，请检查日期、范围和排序。"
	a := &f.Advanced
	a.now = time.Now().UnixMilli()
	a.order = q.Get("sort")
	if a.order == "" {
		a.order = "last"
	}
	if _, ok := recordSorts[a.order]; !ok {
		return fail(invalid)
	}
	switch q.Get("dir") {
	case "", "desc":
		a.direction = "DESC"
	case "asc":
		a.direction = "ASC"
	default:
		return fail(invalid)
	}
	a.enabled = a.order != "last" || a.direction != "DESC"
	add := func(condition string, args ...any) {
		a.enabled = true
		a.where += " AND " + condition
		a.args = append(a.args, args...)
	}
	if v := q.Get("method"); v != "" {
		add("EXISTS (SELECT 1 FROM auth_attempts a WHERE a.connection_id=connections.id AND a.method=?)", v)
	}
	if v := q.Get("reason"); v != "" {
		add("reason=?", v)
	}
	switch q.Get("online") {
	case "":
	case "1":
		add("ended_at IS NULL")
	case "0":
		add("ended_at IS NOT NULL")
	default:
		return fail(invalid)
	}
	var from int64
	if v := q.Get("from"); v != "" {
		d, err := time.Parse(time.DateOnly, v)
		if err != nil || d.UnixMilli() < 0 {
			return fail(invalid)
		}
		from = d.UnixMilli()
		add("started_at>=?", from)
	}
	if v := q.Get("to"); v != "" {
		d, err := time.Parse(time.DateOnly, v)
		if err != nil || d.UnixMilli() < from {
			return fail(invalid)
		}
		add("started_at<?", d.Add(calendarDay).UnixMilli())
	}
	overlay := a.order == "delay" || a.order == "traffic"
	for _, pair := range [][2]string{{"duration", "elapsed"}, {"delay", "delay"}, {"traffic", "(sent+received)"}} {
		var low int64
		for _, bound := range [][2]string{{"_min", ">="}, {"_max", "<="}} {
			v := q.Get(pair[0] + bound[0])
			if v == "" {
				continue
			}
			n, err := strconv.ParseInt(v, 10, 63)
			if err != nil || n < low {
				return fail(invalid)
			}
			low = n
			add(pair[1]+bound[1]+"?", n)
			if pair[0] != "duration" {
				overlay = true
			}
		}
	}
	if overlay && w.snapshot != nil {
		if live, ok := w.snapshot()["live"].(LiveStats); ok {
			a.samples = live.measured
		}
	}
	country, as := strings.TrimSpace(q.Get("country")), q.Get("asn")
	if country != "" || as != "" {
		var asn uint64
		var err error
		if as != "" {
			asn, err = strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(as), "AS"), 10, 32)
			if err != nil || asn == 0 {
				return fail(invalid)
			}
		}
		if w.geo == nil || !w.geo.cfg.Enabled {
			return fail("IP 归属查询未启用")
		}
		ips, err := w.matchAttribution(ctx, f, country, uint(asn))
		if err != nil {
			return fail("归属查询过大或超时，请缩小查询范围。")
		}
		add("ip IN (SELECT value FROM json_each(?))", ips)
	}
	return f, true
}

// Resolve once per distinct address, not per connection or visible page.
func (w *Web) matchAttribution(ctx context.Context, f RecordFilter, country string, asn uint) (string, error) {
	query := "SELECT ip FROM analytics_ips"
	var args []any
	if f.IP != "" {
		query += " WHERE ip=?"
		args = append(args, f.IP)
	} else if f.Username != "" || f.Status != "" || f.Advanced.where != "" {
		query, args = f.matched()
		query += "SELECT DISTINCT ip FROM matched"
	}
	rows, err := w.store.reader.QueryContext(ctx, query, args...)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	matches := []string{}
	for rows.Next() {
		var addr string
		if err = rows.Scan(&addr); err != nil {
			return "", err
		}
		g := w.geo.Lookup(addr)
		if (asn == 0 || g.ASN == asn) && (country == "" || strings.EqualFold(country, g.CountryISO) || strings.EqualFold(country, g.Country) || strings.EqualFold(country, g.Province)) {
			if len(matches) >= 100000 {
				return "", errors.New("attribution limit")
			}
			matches = append(matches, addr)
		}
	}
	if err = rows.Err(); err != nil {
		return "", err
	}
	data, err := json.Marshal(matches)
	return string(data), err
}

// Shared by the IP aggregate and drill-down. Projection is narrow so the
// temporary sort never includes authentication payloads or trace documents.
func (f RecordFilter) matched() (string, []any) {
	a := f.Advanced
	where, args := recordWhere(f)
	prefix := "WITH "
	join := ""
	values := []any{}
	delay, sent, received := "delayed_ms", "bytes_sent", "bytes_received"
	if len(a.samples) > 0 {
		prefix += dashboardLive + ", "
		values = append(values, sampleJSON(a.samples))
		join = " LEFT JOIN (SELECT id AS link,delay AS live_delay,sent AS live_sent,received AS live_received FROM live) l ON l.link=connections.id"
		delay = "MAX(delayed_ms,COALESCE(l.live_delay,0))"
		sent = "MAX(bytes_sent,COALESCE(l.live_sent,0))"
		received = "MAX(bytes_received,COALESCE(l.live_received,0))"
	}
	values = append(values, a.now)
	values = append(values, args...)
	values = append(values, a.args...)
	query := prefix + `matched AS (SELECT connections.id,ip,ended_at,started_at,auth_attempts,
 CASE WHEN ended_at IS NULL THEN MAX(0,?-started_at) ELSE duration_ms END AS elapsed,
 ` + delay + ` AS delay,` + sent + ` AS sent,` + received + ` AS received FROM connections` + join + ` WHERE ` + where + a.where + `) `
	return query, values
}

func (s *Store) filteredIPs(ctx context.Context, f RecordFilter) (IPRecordPage, error) {
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 25
	}
	out := IPRecordPage{Items: []IPRecord{}, Limit: f.Limit}
	tx, err := s.reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	a := f.Advanced
	prefix, args := f.matched()
	prefix += `, grouped AS (SELECT ip,COUNT(*) AS n,SUM(ended_at IS NULL) AS online,SUM(auth_attempts) AS attempts,MIN(started_at) AS first_seen,
 MAX(started_at) AS last_seen,MAX(elapsed) AS longest,SUM(delay) AS total_delay,SUM(sent+received) AS traffic,
 MAX(printf('%020d:%020d',started_at,id)) AS last_key FROM matched GROUP BY ip) `
	// Count and page share this snapshot, even while a writer commits.
	if err = tx.QueryRowContext(ctx, prefix+`SELECT COUNT(DISTINCT ip) FROM matched`, args...).Scan(&out.Total); err != nil {
		return out, err
	}
	out.Page = recordPage(f, out.Total)
	order := recordSorts[a.order][0] + " " + a.direction + ",last_key DESC,ip"
	rows, err := tx.QueryContext(ctx, prefix+`, page AS (SELECT * FROM grouped ORDER BY `+order+` LIMIT ? OFFSET ?)
 SELECT p.ip,p.n,p.online,p.attempts,p.first_seen,p.last_seen,p.longest,c.id,c.status,COALESCE(m.label,''),p.total_delay,p.traffic
 FROM page p JOIN connections c ON c.id=CAST(substr(p.last_key,22) AS INTEGER) LEFT JOIN connection_marks m ON m.connection_id=c.id ORDER BY p.`+recordSorts[a.order][0]+` `+a.direction+`,p.last_key DESC,p.ip`, append(args, f.Limit, (out.Page-1)*f.Limit)...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var i IPRecord
		if err = rows.Scan(&i.IP, &i.Connections, &i.Active, &i.AuthAttempts, &i.FirstSeen, &i.LastSeen, &i.LongestMS, &i.LatestID, &i.LatestStatus, &i.ClientMark, &i.Delay, &i.Traffic); err != nil {
			return out, err
		}
		out.Items = append(out.Items, i)
	}
	return out, rows.Err()
}

func (s *Store) filteredRecords(ctx context.Context, f RecordFilter) (RecordPage, error) {
	out := RecordPage{Items: []ConnectionRecord{}, Limit: f.Limit}
	tx, err := s.reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	a := f.Advanced
	prefix, args := f.matched()
	if err = tx.QueryRowContext(ctx, prefix+`SELECT COUNT(*) FROM matched`, args...).Scan(&out.Total); err != nil {
		return out, err
	}
	out.Page = recordPage(f, out.Total)
	order := recordSorts[a.order][1] + " " + a.direction + ",id DESC"
	rows, err := tx.QueryContext(ctx, prefix+`, page AS (SELECT *,ROW_NUMBER() OVER (ORDER BY `+order+`) AS pos FROM matched ORDER BY `+order+` LIMIT ? OFFSET ?)
 SELECT c.id,c.peer,c.ip,c.mode,c.started_at,c.ended_at,p.elapsed,p.delay,c.status,c.reason,c.client_version,c.username,p.sent,p.received,c.auth_attempts,COALESCE(m.label,''),COALESCE(m.expires_at,0)
 FROM page p JOIN connections c ON c.id=p.id LEFT JOIN connection_marks m ON m.connection_id=c.id ORDER BY p.pos`, append(args, f.Limit, (out.Page-1)*f.Limit)...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		i, err := scanConnection(rows)
		if err != nil {
			return out, err
		}
		if i.EndedAt == nil {
			i.DurationMS = max(0, a.now-i.StartedAt)
		}
		out.Items = append(out.Items, i)
	}
	return out, rows.Err()
}

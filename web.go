package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web/*
var webFiles embed.FS

type Web struct {
	bannerMu           sync.Mutex
	bannerFailures     int
	bannerFailureUntil time.Time
	releases           *ReleaseChecker
	clearMu            sync.Mutex
	clearStatus        DatabaseClearStatus
	clearCancel        context.CancelFunc
	clearWG            sync.WaitGroup
	clearClosing       bool
	clearFailures      int
	clearFailureUntil  time.Time
	geo                *GeoDB
	cfg                RuntimeConfig
	store              *Store
	snapshot           func() map[string]any
	emergency          *Server
	liveDetail         func(int64) (LiveRecordSnapshot, bool)
	secret             [32]byte
	password           [32]byte
	server             *http.Server
	errors             chan error
	mu                 sync.Mutex
	failures           map[string]loginFailures
	sessions           map[[32]byte]time.Time
	idleNanos          atomic.Int64
	settingsMu         sync.Mutex
}
type loginFailures struct {
	Count int
	Until time.Time
}

func NewWeb(c RuntimeConfig, s *Store, snapshot func() map[string]any, detail ...func(int64) (LiveRecordSnapshot, bool)) (*Web, error) {
	if c.AdminUsername == "" {
		c.AdminUsername = "admin"
	}
	if issues := deploymentIssues(c); len(issues) != 0 {
		return nil, &deploymentConfigError{Issues: issues}
	}
	w := &Web{cfg: c, store: s, snapshot: snapshot, errors: make(chan error, 1), failures: map[string]loginFailures{}, password: sha256.Sum256([]byte(c.AdminPassword))}
	if len(detail) > 0 {
		w.liveDetail = detail[0]
	}
	w.cfg.AdminPassword = ""
	w.releases = NewReleaseChecker(version)
	minutes, err := s.WebIdleMinutes()
	if err != nil {
		return nil, err
	}
	w.idleNanos.Store(int64(time.Duration(minutes) * time.Minute))
	w.sessions = make(map[[32]byte]time.Time)
	if _, err := rand.Read(w.secret[:]); err != nil {
		return nil, err
	}
	w.server = &http.Server{Handler: w.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	return w, nil
}
func (w *Web) Start() error {
	l, err := net.Listen("tcp", w.cfg.WebListen)
	if err != nil {
		return err
	}
	go func() {
		err := w.server.Serve(l)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			w.errors <- err
		}
	}()
	return nil
}
func (w *Web) Close() {
	w.releases.Close()
	w.clearMu.Lock()
	w.clearClosing = true
	if w.clearCancel != nil {
		w.clearCancel()
	}
	w.clearMu.Unlock()
	defer w.clearWG.Wait()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if w.server.Shutdown(ctx) != nil {
		w.server.Close()
	}
}
func (w *Web) sessionCookieName() string {
	const name = "wzxjdssh_session"
	if !w.cfg.SecureCookie {
		return name
	}
	if w.cfg.WebBasePath == "" {
		return "__Host-" + name
	}
	return "__Secure-" + name
}

func (w *Web) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: w.sessionCookieName(), Value: value, Path: w.cfg.WebBasePath + "/", HttpOnly: true, Secure: w.cfg.SecureCookie, SameSite: http.SameSiteStrictMode, MaxAge: maxAge}
}
func (w *Web) idleTimeout() time.Duration { return time.Duration(w.idleNanos.Load()) }
func (w *Web) sessionToken() (string, error) {
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	payload := strconv.FormatInt(time.Now().Unix(), 10) + "." + base64.RawURLEncoding.EncodeToString(nonce[:])
	m := hmac.New(sha256.New, w.secret[:])
	m.Write([]byte(payload))
	token := payload + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now()
	for k, v := range w.sessions {
		if !v.After(now) {
			delete(w.sessions, k)
		}
	}
	if len(w.sessions) >= 4096 {
		return "", errors.New("too many active sessions")
	}
	w.sessions[sha256.Sum256([]byte(token))] = now.Add(w.idleTimeout())
	return token, nil
}
func (w *Web) authenticated(r *http.Request) bool {
	cookie, err := r.Cookie(w.sessionCookieName())
	if err != nil || len(cookie.Value) > 256 {
		return false
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 3 {
		return false
	}
	issued, err := strconv.ParseInt(parts[0], 10, 64)
	now := time.Now().Unix()
	if err != nil || issued > now+60 {
		return false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	m := hmac.New(sha256.New, w.secret[:])
	m.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(signature, m.Sum(nil)) {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	key := sha256.Sum256([]byte(cookie.Value))
	until, ok := w.sessions[key]
	if ok && !until.After(time.Now()) {
		delete(w.sessions, key)
		return false
	}
	return ok && until.After(time.Now())
}
func sendJSON(rw http.ResponseWriter, status int, v any) {
	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	rw.WriteHeader(status)
	json.NewEncoder(rw).Encode(v)
}
func (w *Web) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if w.store.Health(ctx) != nil {
			sendJSON(rw, 503, map[string]bool{"ok": false})
			return
		}
		sendJSON(rw, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/login", w.login)
	mux.HandleFunc("POST /api/activity", func(rw http.ResponseWriter, r *http.Request) {
		if !w.authenticated(r) {
			sendJSON(rw, 401, map[string]string{"error": "请先登录"})
			return
		}
		cookie, _ := r.Cookie(w.sessionCookieName())
		key := sha256.Sum256([]byte(cookie.Value))
		now := time.Now()
		w.mu.Lock()
		until, ok := w.sessions[key]
		valid := ok && until.After(now)
		if valid {
			w.sessions[key] = now.Add(w.idleTimeout())
		}
		w.mu.Unlock()
		if !valid {
			sendJSON(rw, 401, map[string]string{"error": "请先登录"})
			return
		}
		http.SetCookie(rw, w.sessionCookie(cookie.Value, int(w.idleTimeout().Seconds())))
		sendJSON(rw, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/logout", func(rw http.ResponseWriter, r *http.Request) {
		if !w.authenticated(r) {
			sendJSON(rw, 401, map[string]string{"error": "请先登录"})
			return
		}
		cookie, _ := r.Cookie(w.sessionCookieName())
		w.mu.Lock()
		delete(w.sessions, sha256.Sum256([]byte(cookie.Value)))
		w.mu.Unlock()
		http.SetCookie(rw, w.sessionCookie("", -1))
		sendJSON(rw, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/session", func(rw http.ResponseWriter, r *http.Request) {
		if !w.authenticated(r) {
			sendJSON(rw, 401, map[string]string{"error": "请先登录"})
			return
		}
		sendJSON(rw, 200, map[string]any{"username": w.cfg.AdminUsername, "retention_days": w.cfg.RetentionDays, "version": version, "idle_timeout_seconds": int(w.idleTimeout().Seconds())})
	})
	mux.HandleFunc("GET /api/emergency", w.protected(w.emergencyState))
	mux.HandleFunc("GET /api/version", w.protected(w.releaseState))
	mux.HandleFunc("POST /api/version/check", w.protected(w.releaseCheck))
	mux.HandleFunc("POST /api/emergency", w.protected(w.emergencyAction))
	mux.HandleFunc("GET /api/ipdb", w.protected(w.geoState))
	mux.HandleFunc("GET /api/visitor", w.protected(w.visitor))
	mux.HandleFunc("POST /api/ipdb/update", w.protected(w.geoUpdate))
	mux.HandleFunc("GET /api/database/clear", w.protected(w.databaseClearState))
	mux.HandleFunc("GET /api/database/storage", w.protected(w.storageState))
	mux.HandleFunc("POST /api/database/clear", w.protected(w.databaseClearAction))
	mux.HandleFunc("GET /api/banner", w.protected(w.bannerState))
	mux.HandleFunc("POST /api/banner", w.protected(w.bannerAction))
	mux.HandleFunc("GET /api/settings", w.protected(w.settings))
	mux.HandleFunc("POST /api/settings", w.protected(w.settings))
	mux.HandleFunc("GET /api/stats", w.protected(w.stats))
	mux.HandleFunc("GET /api/connections", w.protected(w.connections))
	mux.HandleFunc("GET /api/ips", w.protected(w.ips))
	mux.HandleFunc("GET /api/connections/{id}", w.protected(w.detail))
	files, _ := fs.Sub(webFiles, "web")
	for name, kind := range map[string]string{"logo.svg": "image/svg+xml", "logo-light.svg": "image/svg+xml", "favicon.svg": "image/svg+xml", "favicon.ico": "image/x-icon", "apple-touch-icon.png": "image/png"} {
		mux.HandleFunc("GET /"+name, func(rw http.ResponseWriter, r *http.Request) {
			data, _ := fs.ReadFile(files, name)
			rw.Header().Set("Content-Type", kind)
			rw.Write(data)
		})
	}
	mux.HandleFunc("GET /", func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(rw, r)
			return
		}
		data, _ := fs.ReadFile(files, "index.html")
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		rw.Write([]byte(strings.ReplaceAll(string(data), "__WZXJDSSH_VERSION__", html.EscapeString(version))))
	})
	mux.HandleFunc("GET /app.js", func(rw http.ResponseWriter, r *http.Request) {
		data, _ := fs.ReadFile(files, "app.js")
		rw.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		rw.Write(data)
	})
	for _, name := range []string{"geo.js", "admin.js", "releases.js", "i18n.js", "visitor.js"} {
		mux.HandleFunc("GET /"+name, func(rw http.ResponseWriter, r *http.Request) {
			data, _ := fs.ReadFile(files, name)
			rw.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			rw.Write(data)
		})
	}
	mux.HandleFunc("GET /theme.js", func(rw http.ResponseWriter, r *http.Request) {
		data, _ := fs.ReadFile(files, "theme.js")
		rw.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		rw.Write(data)
	})
	mux.HandleFunc("GET /style.css", func(rw http.ResponseWriter, r *http.Request) {
		data, _ := fs.ReadFile(files, "style.css")
		rw.Header().Set("Content-Type", "text/css; charset=utf-8")
		rw.Write(data)
	})
	var handler http.Handler = mux
	base := w.cfg.WebBasePath
	if base != "" {
		handler = http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.URL.Path == base {
				http.Redirect(rw, r, base+"/", http.StatusPermanentRedirect)
				return
			}
			if !strings.HasPrefix(r.URL.Path, base+"/") {
				http.NotFound(rw, r)
				return
			}
			http.StripPrefix(base, mux).ServeHTTP(rw, r)
		})
	}
	connectSources := "'self'"
	if origin, err := visitorEndpointOrigin(w.cfg.VisitorIPURL); err == nil && origin != "" {
		connectSources += " " + origin
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("X-Session-Idle-Seconds", strconv.Itoa(int(w.idleTimeout().Seconds())))
		rw.Header().Set("Cache-Control", "no-store")
		rw.Header().Set("X-Content-Type-Options", "nosniff")
		rw.Header().Set("Referrer-Policy", "no-referrer")
		rw.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src "+connectSources+"; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		if r.Method == http.MethodPost {
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != r.Host || (u.Scheme != "http" && u.Scheme != "https") {
					sendJSON(rw, 403, map[string]string{"error": "来源校验失败"})
					return
				}
			}
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				sendJSON(rw, 403, map[string]string{"error": "来源校验失败"})
				return
			}
		}
		handler.ServeHTTP(rw, r)
	})
}
func (w *Web) protected(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		if !w.authenticated(r) {
			sendJSON(rw, 401, map[string]string{"error": "请先登录"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		next(rw, r.WithContext(ctx))
	}
}

const (
	loginFailureLimit = 10
	loginSourceLimit  = 4096
	loginWindow       = 5 * time.Minute
)

// Reserve an attempt before reading the body so simultaneous requests from
// one source share the same limit. A successful login clears its own entry.
func (w *Web) reserveLogin(ip string, now time.Time) time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	entry, exists := w.failures[ip]
	if exists && now.Before(entry.Until) {
		if entry.Count >= loginFailureLimit {
			return entry.Until.Sub(now)
		}
		entry.Count++
		w.failures[ip] = entry
		return 0
	}
	if !exists && len(w.failures) >= loginSourceLimit {
		// Keep repeated failures in preference to one-off entries. Capacity
		// limits memory use, never admission for every new source.
		var victim string
		var best loginFailures
		for key, candidate := range w.failures {
			if !now.Before(candidate.Until) {
				victim = key
				break
			}
			if best.Count == 0 || candidate.Count < best.Count ||
				(candidate.Count == best.Count && candidate.Until.Before(best.Until)) {
				victim, best = key, candidate
			}
		}
		delete(w.failures, victim)
	}
	w.failures[ip] = loginFailures{Count: 1, Until: now.Add(loginWindow)}
	return 0
}

func (w *Web) login(rw http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		sendJSON(rw, 415, map[string]string{"error": "需要 JSON 请求"})
		return
	}
	ip, _ := w.requestVisitorIP(r)
	if wait := w.reserveLogin(ip, time.Now()); wait > 0 {
		seconds := (wait + time.Second - 1) / time.Second
		rw.Header().Set("Retry-After", strconv.Itoa(int(seconds)))
		sendJSON(rw, 429, map[string]string{"error": "登录尝试过多，请稍后重试"})
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(rw, r.Body, 16384)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		sendJSON(rw, 400, map[string]string{"error": "请求格式错误"})
		return
	}
	given := sha256.Sum256([]byte(body.Password))
	name := sha256.Sum256([]byte(body.Username))
	expected := sha256.Sum256([]byte(w.cfg.AdminUsername))
	if subtle.ConstantTimeCompare(given[:], w.password[:])&subtle.ConstantTimeCompare(name[:], expected[:]) != 1 {
		sendJSON(rw, 401, map[string]string{"error": "用户名或密码错误"})
		return
	}
	token, err := w.sessionToken()
	if err != nil {
		sendJSON(rw, 503, map[string]string{"error": "暂时无法创建会话"})
		return
	}
	w.mu.Lock()
	delete(w.failures, ip)
	w.mu.Unlock()
	http.SetCookie(rw, w.sessionCookie(token, int(w.idleTimeout().Seconds())))
	sendJSON(rw, 200, map[string]bool{"ok": true})
}
func (w *Web) databaseUsage() (map[string]any, error) {
	size, err := w.store.DatabaseBytes()
	if err != nil {
		return nil, err
	}
	return map[string]any{"bytes": size, "max_bytes": w.store.maxBytes.Load(), "capacity_deleted": w.store.capacityDeleted.Load()}, nil
}

func (w *Web) storageState(rw http.ResponseWriter, r *http.Request) {
	usage, err := w.databaseUsage()
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取数据库容量"})
		return
	}
	usage["retention_days"] = w.cfg.RetentionDays
	sendJSON(rw, 200, usage)
}

func (w *Web) stats(rw http.ResponseWriter, r *http.Request) {
	live := map[string]any{}
	var measured []liveDelay
	if w.snapshot != nil {
		live = w.snapshot()
		if snapshot, ok := live["live"].(LiveStats); ok {
			measured = snapshot.measured
		}
	}
	stats, err := w.store.Stats(r.Context())
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取统计数据"})
		return
	}
	delays, err := w.store.DelayRanking(r.Context(), measured)
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取拖延排行"})
		return
	}
	totalDelay, err := w.store.TotalDelay(r.Context(), measured)
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取累计拖延时间"})
		return
	}
	totalVerified, err := w.store.TotalVerifiedPostAuth(r.Context(), measured)
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取已确认仿真在线时长"})
		return
	}
	traffic, err := w.store.TotalTraffic(r.Context(), measured)
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取流量统计"})
		return
	}
	usage, err := w.databaseUsage()
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取数据库容量"})
		return
	}
	sendJSON(rw, 200, map[string]any{"ip_geo": w.statsGeo(stats, live, delays), "ipdb": w.geo.Status(), "stored": stats, "runtime": live, "ip_delays": delays, "total_delayed_ms": totalDelay, "total_verified_post_auth_ms": totalVerified, "traffic": traffic, "database": usage, "retention_days": w.cfg.RetentionDays, "timezone": "UTC"})
}

func (w *Web) settings(rw http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			sendJSON(rw, 415, map[string]string{"error": "需要 JSON 请求"})
			return
		}
		var body struct {
			Minutes int `json:"idle_timeout_minutes"`
		}
		r.Body = http.MaxBytesReader(rw, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Minutes < 1 || body.Minutes > 1440 {
			sendJSON(rw, 400, map[string]string{"error": "闲置退出时间须为 1–1440 分钟"})
			return
		}
		w.settingsMu.Lock()
		defer w.settingsMu.Unlock()
		if err := w.store.SetWebIdleMinutes(r.Context(), body.Minutes); err != nil {
			sendJSON(rw, 500, map[string]string{"error": "无法保存管理设置"})
			return
		}
		cookie, _ := r.Cookie(w.sessionCookieName())
		current := sha256.Sum256([]byte(cookie.Value))
		now := time.Now()
		next := time.Duration(body.Minutes) * time.Minute
		w.mu.Lock()
		previous := w.idleTimeout()
		activeUntil, active := w.sessions[current]
		active = active && activeUntil.After(now)
		w.idleNanos.Store(int64(next))
		for key, until := range w.sessions {
			if !until.After(now) {
				delete(w.sessions, key)
				continue
			}
			updated := until.Add(-previous).Add(next)
			if !updated.After(now) {
				delete(w.sessions, key)
			} else {
				w.sessions[key] = updated
			}
		}
		if active {
			w.sessions[current] = now.Add(next)
		}
		w.mu.Unlock()
		if !active {
			sendJSON(rw, 401, map[string]string{"error": "请先登录"})
			return
		}
		http.SetCookie(rw, w.sessionCookie(cookie.Value, int(next.Seconds())))
	}
	result := map[string]any{"idle_timeout_minutes": int(w.idleTimeout() / time.Minute), "idle_timeout_seconds": int(w.idleTimeout() / time.Second)}
	if r.Method == http.MethodGet && w.emergency != nil {
		result["strategy"] = w.emergency.strategySnapshot()
	}
	sendJSON(rw, 200, result)
}
func (w *Web) connections(rw http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	f := RecordFilter{Page: page, Limit: limit, Last: q.Get("page") == "last", IP: q.Get("ip"), Username: q.Get("username"), Status: q.Get("status")}
	if len(f.IP) > 128 || len(f.Username) > 4096 || len(f.Status) > 64 {
		sendJSON(rw, 400, map[string]string{"error": "筛选条件过长"})
		return
	}
	out, err := w.store.List(r.Context(), f)
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取连接记录"})
		return
	}
	for i := range out.Items {
		out.Items[i].Geo = w.geo.Lookup(out.Items[i].IP)
	}
	sendJSON(rw, 200, out)
}
func (w *Web) ips(rw http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	f := RecordFilter{Page: page, Limit: limit, Last: q.Get("page") == "last", IP: q.Get("ip"), Username: q.Get("username"), Status: q.Get("status")}
	if len(f.IP) > 128 || len(f.Username) > 4096 || len(f.Status) > 64 {
		sendJSON(rw, 400, map[string]string{"error": "筛选条件过长"})
		return
	}
	out, err := w.store.ListIPs(r.Context(), f)
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取 IP 记录"})
		return
	}
	for i := range out.Items {
		out.Items[i].Geo = w.geo.Lookup(out.Items[i].IP)
	}
	sendJSON(rw, 200, out)
}
func (w *Web) detail(rw http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		sendJSON(rw, 400, map[string]string{"error": "无效连接编号"})
		return
	}
	c, a, err := w.store.Detail(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		sendJSON(rw, 404, map[string]string{"error": "记录不存在"})
		return
	}
	if err != nil {
		sendJSON(rw, 500, map[string]string{"error": "无法读取详情"})
		return
	}
	if c.EndedAt == nil && w.liveDetail != nil {
		if live, ok := w.liveDetail(id); ok {
			c.DurationMS, c.DelayedMS = live.DurationMS, live.DelayedMS
			c.BytesSent, c.BytesReceived = live.BytesSent, live.BytesReceived
			c.Liveness = live.Liveness
			if live.Session != nil {
				c.Session = live.Session
			}
		} else {
			c, a, err = w.store.Detail(r.Context(), id)
			if err != nil {
				sendJSON(rw, 500, map[string]string{"error": "无法读取连接结束记录"})
				return
			}
		}
	}
	c.Geo = w.geo.Lookup(c.IP)
	sendJSON(rw, 200, map[string]any{"connection": c, "attempts": a})
}

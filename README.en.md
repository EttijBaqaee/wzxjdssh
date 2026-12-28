# <img src="web/apple-touch-icon.png" alt="" width="32" height="32" align="absmiddle" /> wzxjdssh · SSH Tarpit · 2.5.0

[![简体中文](https://img.shields.io/badge/简体中文-说明文档-lightgrey)](README.md) [![English](https://img.shields.io/badge/English-Current_page-blue)](README.en.md)

**wzxjdssh** is a self-hosted SSH honeypot. Its name comes from the initials of “我这系假的SSH”. It listens on a separate port and shows how long connections last, where they come from and when traffic peaks. It runs no system commands and offers no real shell, SFTP or port forwarding.

- **SSH tarpitting:** real SSHv2 negotiation, persistent host keys, delayed rejection and optional slow banners.
- **Persistent console:** SQLite history, IP attribution, eight rankings, charts and bilingual administration.
- **Reporting periods:** all retained data, today, yesterday, 7/30/90 days, custom dates and year-over-year or prior-period comparison.
- **Record search:** combine date, status, method, location, ASN, reason, duration and traffic filters with eight sort orders.
- **Independent live refresh:** live metrics do not wait for historical statistics. Build metadata distinguishes newer versions from same-version rebuilds.
- **Docker and 1Panel:** Linux amd64 release image, complete Compose file and offline archive.

**Quick navigation**

- **Project:** [Preview](#section-1) · [Release notes](#release-2-5-0) · [Changelog](CHANGELOG.md)
- **Deployment:** [Docker image](#section-2) · [1Panel](#section-5) · [Offline package](#section-10)
- **Configuration:** [Compose file](#section-3) · [Environment](#section-4) · [Ports and paths](#section-7) · [Nginx](#section-8)
- **Operations:** [Statistics and filters](#section-6) · [Storage](#section-9) · [Upgrades and backups](#section-11) · [FAQ](#section-12)
- **Terms:** [License](#section-13) · [Privacy](#section-14) · [Disclaimer](#section-15)

<a id="release-2-5-0"></a>

## 2.5.0 Release notes

2026-12-28 · [GitHub release and downloads](https://github.com/EttijBaqaee/wzxjdssh/releases/tag/v2.5.0)

- **Reporting periods and comparisons:** UTC all-time, today, yesterday, 7/30/90 days and custom dates. Compare equal intervals with the previous period or the same date last year; February 29 maps to February 28. Charts cover connections, attempts, distinct IPs, delay, traffic and peak concurrency.
- **Separate live and historical reads:** Live metrics and both live rankings do not depend on history queries. Historical totals, rankings and trends refresh independently. Committed writes, retention, capacity cleanup and database clearing invalidate cached results. Slow or failed historical queries do not block live data.
- **Advanced record search:** Filter by time, online state, method, country/region/province, ASN, close reason, duration, delay and transferred bytes. Sort by eight metrics, page by 25/50/100 items, and carry the same filters into connection details.
- **Build identity:** Settings shows each official build's increasing number, revision and time. Update checks recognize a newer build of the same version. Custom builds and missing metadata are labeled separately; release edit times are not used to guess updates.
- **Upgrade compatibility:** Keep the Compose project, both volumes and administrator configuration. SQLite remains at schema version 4. No new container privileges or runtime environment variables. Upgrading from 2.4.x needs no database migration.
- **Metric boundaries:** Durations and traffic use connection start dates; authentication attempts use event times. Retention can leave gaps, in which case year-over-year or prior-period percentages are suppressed. Records and authentication attempts contain sensitive data; restrict console access and redact screenshots.

<details>
<summary>Previous release notes (2.0.0–2.4.4)</summary>

<a id="release-2-4-4"></a>

## 2.4.4 Release notes

First published 2026-12-26 · Reissued 2026-12-28 under the same version

- **Overview:** Wide screens show twelve metrics in six columns. Phones initially show four current metrics. Switch between all and fewer metrics, or select an underlined duration to see its exact value.
- **Rankings:** All eight panels are visible. Panels align within each row, and longer lists scroll independently.
- **Sensitive data:** Authentication rankings include attempted usernames and passwords after sign-in. Redact shared screens and screenshots; sign out when finished.
- **Refresh:** Reading position and trend focus are retained. Longest per-IP connection and total active delay are separate measures.
- **Compatibility:** No changes to SSH behavior, metric definitions, database schema or Compose parameters.

<a id="release-2-4-3"></a>

## 2.4.3 Release notes

2026-12-26

- **Console layout** Overview cards adapt to screen width. Settings uses two columns on desktop and one on phones. Use “Show parameters” for full policy details. Emergency protection and database clearing are grouped at the bottom.
- **Refresh** Choose Off, 5, 10, 30, 60 or 300 seconds. The default is 10 seconds. Manual navigation takes precedence over stale responses. Editing a filter, hiding the tab or going offline pauses automatic list updates.
- **Settings** Sections load independently without fetching full dashboard statistics. Storage shows database size including WAL and SHM, the cleanup threshold, retention days and the count of entries pruned for space this run.
- **Database maintenance** The console retries status reads after transient network errors and displays completion time. It never retries the clear operation itself.
- **Deployment** Bilingual guidance lists common configuration errors together and reloads when the service is ready. Existing volumes, database schema and retention defaults are unchanged.

<a id="release-2-4-2"></a>

## 2.4.2 Release notes

2026-12-14

- **Admin sign-in** Login limits use the client IP resolved through trusted proxies. When the table fills up, expired entries and sources with fewer failures are removed first. The server returns the remaining wait in seconds.
- **HTTPS sessions** Secure cookies use `__Host-` at the root and `__Secure-` under a path prefix. The cookie path stays the same.
- **Connection records** Filters and details now say “Client-reported username”. A client can supply a username without credentials. Username rankings still count authentication attempts.
- **Configuration and storage** Double quotes preserve `#` in `ServerVersion` and `HostKeyDirectory` in the configuration file. Background maintenance retries busy SQLite checkpoints.
- **Smaller image** The runtime image uses two filesystem layers. License texts are gzip-compressed under `/licenses/`. Source archives retain the plain text.

## 2.4.1 Release notes

2026-12-14

- **Reinforced snail icon** The gold terminal now sits above the shell on the left, clear of the antennae. The sign-in page, console and deployment guidance page switch icons with the theme.
- **Small icons** Heavier strokes and fewer details keep the spiral, support and terminal prompt distinct. The ICO file includes eight sizes from 16 to 256 pixels.
- **Homepage preview** Both READMEs now display a logo on white. Click it to open the 1024 px square image. Console screenshots show version 2.4.1.

## 2.4.0 Release notes

2026-12-10

- **Administrator configuration**: `WZXJDSSH_ADMIN_PASSWORD` is required, must contain at least 8 characters and must not contain whitespace. `WZXJDSSH_ADMIN_USERNAME` must not contain whitespace and defaults to `admin` when empty.
- **Deployment guidance**: Invalid configuration keeps the container running while pausing SSH and database initialization. The management URL displays bilingual correction steps in the project style. Bilingual errors appear at startup and every minute; the paused state is shown in red.
- **Sign-in and identity**: The reinforced snail icon appears on sign-in, console, configuration and browser surfaces. The sign-in title and description sit beside the icon, with the current version centered below the card.
- **Whitespace handling**: Clicking Sign in or pressing Enter removes all whitespace from the username and password. Typing and pasting preserve the original input until submission.
- **Smaller runtime image**: The build includes only required source and resources and removes unused styles. The non-root scratch runtime image is about 21.6 MiB for Linux amd64; the offline compressed archive is about 6.4 MiB.
- **Documentation and previews**: Both READMEs show the current management console on the homepage and explain the sign-in layout, configuration rules and same-version image updates. Historical notes contain text only.

## 2.3.1 Release notes

2026-11-09

- **Visitor IP and ASN**: The header shows IPv4/IPv6, location, ASN and organization. Browser and trusted server observations are compared; matches hide the notice, mismatches show both addresses and failures retain one result.
- **Console appearance**: Compact neutral light and dark themes distinguish connection states, sources and credentials with color while preserving desktop and mobile functions.
- **Database sources and previews**: GeoCN tries ljxi/GeoCN first and falls back to PBH-BTN. Both READMEs add a console screenshot with example data.

## 2.3.0 Release notes

2026-11-07

- **Traffic totals**: The overview totals retained and live SSH traffic, highlights the larger sent or received value and adjusts totals when records are removed.
- **Interactive trends**: Mouse, touch and keyboard selection shows UTC dates and counts, preserving the selected day across refreshes and resizing.
- **License update**: The project moves from MIT to GNU AGPLv3 (`AGPL-3.0-only`), updating documents and image labels while retaining third-party licenses.

## 2.2.0 Release notes

2026-11-06

- **SQLite storage**: Transactional summaries, bounded batched writes, read-only queries and covering indexes reduce repeated aggregation. Capacity and retention cleanup use short batches.
- **Database failure handling**: Schema version 4 checks existing databases and initialization markers. Missing or damaged initialized storage is preserved and startup is refused; permanent runtime storage failures stop the service.
- **Live banner changes**: Settings displays the active SSH banner and accepts password-confirmed changes for new connections. Restart or configuration reload restores configured values.
- **Identification and runtime**: The default identification becomes `SSH-2.0-OpenSSH_10.6p1`. SQLite temporary files use the records volume and health checks allow a five-minute startup period.
- **Upgrade requirements**: Stop the service and back up the complete records volume before upgrading. Older programs cannot open schema version 4; rollback requires the matching database backup.

## 2.1.1 Release notes

2026-11-05

- **Chinese and English**: Sign-in and console language follows the browser initially and remembers manual choices. Raw captured authentication content stays unchanged.
- **Themes and documentation**: Gentle theme transitions respect reduced motion. An English README, language links and the project-name explanation are added.

## 2.1.0 Release notes

2026-11-02

- **Release notifications**: Automatic and manual GitHub checks show a red `new` badge for newer stable releases, linking to the latest release page.
- **Check behavior**: Semantic version comparison, an eight-second timeout, ETag and caching bound requests. Failures retain prior results without extending idle sessions.

## 2.0.6 Release notes

2026-11-02

- **Simulated-session liveness**: SSH reply checks begin immediately after simulated authentication, even without a channel, and continue with configured heartbeat intervals.
- **Confirmed duration**: Details and rankings separate confirmed simulated time from the unconfirmed tail. Only valid SSH replies advance it; older records are not estimated.
- **Bounded waiting**: One outstanding request per connection and a hard total wait bound prevent deliberate response delays from keeping unresponsive connections indefinitely.

## 2.0.5 Release notes

2026-10-31

- **Local IP attribution**: City, ASN and GeoCN lookups provide IPv4/IPv6 attribution with bounded caching and background database downloads and updates.
- **Management and statistics**: Client identification rankings, database status and password-confirmed record cleanup are added while preserving settings, host keys and IP databases.
- **Credential deadline**: Connections without qualifying credentials are reclaimed individually after 20 seconds by default, without marking the IP or affecting its other connections.
- **Duration definitions**: The historical IP ranking uses the longest single connection, while accumulated server delay is shown separately.

## 2.0.4 Release notes

2026-10-30

- **Emergency protection**: Settings can close TCP connections and pause new SSH handling for 60 seconds while keeping the console available, without extra capabilities or firewall rules.
- **Connection records**: Post-authentication traffic and duration reporting is corrected, bounded session-stage events are recorded and cooldown authentication interruptions receive a distinct status.
- **Adaptive slow policy**: Repeated one-attempt departures can trigger cooldown. Interrupted waits adjust the next baseline in memory without extending mark expiry.
- **Jitter and rankings**: Independent jitter defaults to ±10% for authentication, banners and concurrent slow responses. Rankings are grouped with content-sized rows and fully visible top-ten entries.

## 2.0.3 Release notes

2026-10-30

- **No fixed slow-stage lifetime**: Banner, authentication-delay and simulated stages no longer expire by total connection age. Handshake, actual client-idle, write and shutdown conditions still apply.
- **Admission-driven eviction**: A qualifying new connection triggers eviction only when capacity is full. Per-IP pressure evicts within that IP without creating authentication-timeout marks.
- **Cooldown and timekeeping**: Concurrent-policy cooldown starts after the last connection leaves. Durations use server calculations to avoid browser clock skew.
- **Layout and defaults**: Trends move below the statistic cards, long-content and resize behavior is corrected and the default per-IP admission rate becomes 2048 per minute.

## 2.0.2 Release notes

2026-10-30

- **Configurable administrator**: `WZXJDSSH_ADMIN_USERNAME` defaults to `admin` when absent or empty and is supported in host-network examples.
- **Rankings and pagination**: Password and IP-delay rankings are added. IP-grouped connection pages expand to individual ports and details with newest and oldest navigation.
- **Concurrency and attempts**: Overlapping connections prioritize the concurrent slow policy. Authentication attempts are unlimited by default with an optional Compose limit.
- **Database capacity**: `WZXJDSSH_DATABASE_MAX_MB` optionally limits the database, WAL and SHM total by removing the oldest history.

## 2.0.1 Release notes

2026-10-29

- **Isolated simulated sessions**: Marked reconnections remain in a delayed virtual session instead of closing immediately after authentication success. Input is discarded and SFTP and forwarding are refused.
- **Delay accounting and sign-in**: Simulated waits count toward delay totals. Sign-in submission trims leading and trailing whitespace without changing typing behavior.

## 2.0.0 Release notes

2026-10-29

- **Persistent console**: SQLite stores connection and authentication history for 90 days by default. A web console provides trends, rankings, filters and details with path-prefix support.
- **Administrator sessions**: Compose credentials, login rate limits, logout and configurable idle expiry accompany light/dark themes and mobile layouts.
- **Live slow-policy reporting**: The console shows held IPs, connections and rankings. Interrupted authentication can create cooldown marks tied to IP and client identification.
- **Deployment**: A records volume is added beside hostkeys. GHCR images and offline GitHub Release archives begin with this version.

</details>

---

<a id="section-1"></a>
<a id="preview"></a>

## Console preview

<p align="center">
  <img src="docs/images/admin-console-2.5.0.en.png" alt="Seven-day overview, previous period comparison and eight rankings" width="100%" />
  <img src="docs/images/records-2.5.0.en.png" alt="Advanced filters and connections grouped by IP" width="100%" />
</p>

Statistics and connection records in 2.5.0. Data and the `new` notification are simulated. Redact addresses and authentication details before sharing live screenshots.

<a id="section-2"></a>
<a id="deployment"></a>

## 1. Get the Docker image (recommended)

The **Linux amd64** image needs neither Go nor an external database on the host. Use this pinned reference in 1Panel:

```text
ghcr.io/ettijbaqaee/wzxjdssh:2.5.0
```

`ghcr.io/ettijbaqaee/wzxjdssh:latest` follows new releases. Pin a version for repeatable upgrades. If GHCR is unavailable, use the [offline package](#section-10).

<a id="section-3"></a>
<a id="compose"></a>

## 2. Complete Compose file

Use [compose.release.yaml](compose.release.yaml) or copy the same file below. Supply the administrator password separately in the environment editor.

```yaml
services:
  wzxjdssh:
    image: ghcr.io/ettijbaqaee/wzxjdssh:2.5.0
    pull_policy: missing
    container_name: wzxjdssh
    restart: unless-stopped
    ports:
      - "${WZXJDSSH_PORT:-2222}:2222"
      - "${WZXJDSSH_WEB_BIND:-127.0.0.1}:${WZXJDSSH_WEB_PORT:-2223}:2223"
    environment:
      WZXJDSSH_SERVER_VERSION: "${WZXJDSSH_SERVER_VERSION:-SSH-2.0-OpenSSH_10.6p1}"
      WZXJDSSH_RETENTION_DAYS: "${WZXJDSSH_RETENTION_DAYS:-90}"
      # 留空或 0：禁用容量清理；1024：主库及 WAL/SHM 的清理阈值 1 GiB。
      # 清理与压缩可能暂时超过阈值；此参数不是磁盘硬配额。
      WZXJDSSH_DATABASE_MAX_MB: "${WZXJDSSH_DATABASE_MAX_MB:-0}"
      WZXJDSSH_MAX_AUTH_TRIES: "${WZXJDSSH_MAX_AUTH_TRIES:-0}"
      # 接入与慢速策略；时间单位为毫秒。0 只在明确支持的项目中表示不限制。
      WZXJDSSH_CONNECTIONS_PER_MINUTE: "${WZXJDSSH_CONNECTIONS_PER_MINUTE:-2048}"
      WZXJDSSH_MAX_CLIENTS: "${WZXJDSSH_MAX_CLIENTS:-4096}"
      WZXJDSSH_MAX_CLIENTS_PER_IP: "${WZXJDSSH_MAX_CLIENTS_PER_IP:-64}"
      WZXJDSSH_MAX_PENDING_HANDSHAKES: "${WZXJDSSH_MAX_PENDING_HANDSHAKES:-128}"
      WZXJDSSH_DELAY_MS: "${WZXJDSSH_DELAY_MS:-10000}"
      WZXJDSSH_DELAY_JITTER_PERCENT: "${WZXJDSSH_DELAY_JITTER_PERCENT:-10}"
      WZXJDSSH_COOLDOWN_AUTH_DELAY_MS: "${WZXJDSSH_COOLDOWN_AUTH_DELAY_MS:-10000}"
      WZXJDSSH_COOLDOWN_AUTH_DELAY_MIN_MS: "${WZXJDSSH_COOLDOWN_AUTH_DELAY_MIN_MS:-3000}"
      WZXJDSSH_COOLDOWN_AUTH_DELAY_MAX_MS: "${WZXJDSSH_COOLDOWN_AUTH_DELAY_MAX_MS:-15000}"
      WZXJDSSH_COOLDOWN_AUTH_DELAY_STEP_MS: "${WZXJDSSH_COOLDOWN_AUTH_DELAY_STEP_MS:-1000}"
      WZXJDSSH_COOLDOWN_AUTH_JITTER_PERCENT: "${WZXJDSSH_COOLDOWN_AUTH_JITTER_PERCENT:-10}"
      WZXJDSSH_PARALLEL_WINDOW_MS: "${WZXJDSSH_PARALLEL_WINDOW_MS:-60000}"
      WZXJDSSH_PARALLEL_CONNECTIONS: "${WZXJDSSH_PARALLEL_CONNECTIONS:-2}"
      WZXJDSSH_PROBE_FAILURE_THRESHOLD: "${WZXJDSSH_PROBE_FAILURE_THRESHOLD:-3}"
      WZXJDSSH_PROBE_COOLDOWN_MS: "${WZXJDSSH_PROBE_COOLDOWN_MS:-900000}"
      WZXJDSSH_SINGLE_AUTH_RETRY_THRESHOLD: "${WZXJDSSH_SINGLE_AUTH_RETRY_THRESHOLD:-3}"
      WZXJDSSH_SINGLE_AUTH_RETRY_WINDOW_MS: "${WZXJDSSH_SINGLE_AUTH_RETRY_WINDOW_MS:-900000}"
      WZXJDSSH_SINGLE_AUTH_RETRY_COOLDOWN_MS: "${WZXJDSSH_SINGLE_AUTH_RETRY_COOLDOWN_MS:-3600000}"
      WZXJDSSH_PARALLEL_COOLDOWN_MS: "${WZXJDSSH_PARALLEL_COOLDOWN_MS:-3600000}"
      # 按单条连接判断；超时仍未提交凭据只释放当前连接，不给 IP 加标签。
      WZXJDSSH_CREDENTIAL_TIMEOUT_MS: "${WZXJDSSH_CREDENTIAL_TIMEOUT_MS:-20000}"
      # 三库保存在 records 卷的 ipdb/ 中；首次后台下载，不阻塞 SSH。
      WZXJDSSH_IPDB_ENABLED: "${WZXJDSSH_IPDB_ENABLED:-true}"
      WZXJDSSH_IPDB_AUTO_UPDATE: "${WZXJDSSH_IPDB_AUTO_UPDATE:-true}"
      WZXJDSSH_IPDB_UPDATE_DAYS: "${WZXJDSSH_IPDB_UPDATE_DAYS:-45}"
      WZXJDSSH_IPDB_CACHE_SIZE: "${WZXJDSSH_IPDB_CACHE_SIZE:-300}"
      WZXJDSSH_IPDB_CACHE_TTL_SECONDS: "${WZXJDSSH_IPDB_CACHE_TTL_SECONDS:-300}"
      WZXJDSSH_HANDSHAKE_TIMEOUT_MS: "${WZXJDSSH_HANDSHAKE_TIMEOUT_MS:-20000}"
      # 仿真连接存活核验；不计入服务端故意延迟，每连接最多一个待回复请求。
      WZXJDSSH_SSH_KEEPALIVE_INTERVAL_MS: "${WZXJDSSH_SSH_KEEPALIVE_INTERVAL_MS:-60000}"
      WZXJDSSH_SSH_KEEPALIVE_TIMEOUT_MS: "${WZXJDSSH_SSH_KEEPALIVE_TIMEOUT_MS:-30000}"
      WZXJDSSH_SSH_KEEPALIVE_COUNT_MAX: "${WZXJDSSH_SSH_KEEPALIVE_COUNT_MAX:-3}"
      WZXJDSSH_IDLE_TIMEOUT_MS: "${WZXJDSSH_IDLE_TIMEOUT_MS:-120000}"
      WZXJDSSH_WRITE_TIMEOUT_MS: "${WZXJDSSH_WRITE_TIMEOUT_MS:-5000}"
      WZXJDSSH_MAX_CONNECTION_TIME_MS: "${WZXJDSSH_MAX_CONNECTION_TIME_MS:-0}"
      WZXJDSSH_MODE: "${WZXJDSSH_MODE:-ssh}"
      WZXJDSSH_MAX_LINE_LENGTH: "${WZXJDSSH_MAX_LINE_LENGTH:-32}"
      WZXJDSSH_LOG_LEVEL: "${WZXJDSSH_LOG_LEVEL:-0}"
      WZXJDSSH_ADMIN_USERNAME: "${WZXJDSSH_ADMIN_USERNAME:-admin}"
      WZXJDSSH_ADMIN_PASSWORD: "${WZXJDSSH_ADMIN_PASSWORD:-}"
      WZXJDSSH_WEB_BASE_PATH: "${WZXJDSSH_WEB_BASE_PATH:-}"
      WZXJDSSH_WEB_SECURE_COOKIE: "${WZXJDSSH_WEB_SECURE_COOKIE:-false}"
      # 来访者 IP 双路校验；根路径跟随网页域名，不跟随 Web 路径前缀。
      WZXJDSSH_VISITOR_IP_URL: "${WZXJDSSH_VISITOR_IP_URL:-/get-my-ip}"
      # 只填写实际反代的 IP/CIDR；none 表示完全忽略转发头。
      WZXJDSSH_TRUSTED_PROXIES: "${WZXJDSSH_TRUSTED_PROXIES:-127.0.0.1/32,::1/128}"
    volumes:
      - hostkeys:/data
      - records:/var/lib/wzxjdssh
    read_only: true
    cap_drop:
      - ALL
    security_opt:
      - no-new-privileges:true
    mem_limit: 512m
    cpus: 1
    pids_limit: 256
    ulimits:
      nofile:
        soft: 16384
        hard: 16384
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"

volumes:
  hostkeys:
  records:
```

<a id="section-4"></a>
<a id="configuration"></a>

## 3. Set environment variables

Set `WZXJDSSH_ADMIN_PASSWORD` separately in 1Panel. Choose a unique strong password with at least eight characters and no whitespace. The username defaults to `admin`. Never commit secrets. This example shows only non-sensitive settings:

```dotenv
WZXJDSSH_PORT=2222
WZXJDSSH_WEB_BIND=127.0.0.1
WZXJDSSH_WEB_PORT=2223
WZXJDSSH_RETENTION_DAYS=90
WZXJDSSH_DATABASE_MAX_MB=0
```

See [.env.example](.env.example) and the [Compose reference in Chinese](COMPOSE.zh-CN.md). `0` disables size-based cleanup; `1024` sets a 1 GiB cleanup threshold, not a hard quota.

<details>
<summary>Show defaults and configuration precedence</summary>

| Item | Default / behavior |
| --- | --- |
| SSH port | `2222` inside the container |
| Web listener | `:2223`; the supplied Compose binds the published port to `127.0.0.1` |
| Web base path | `/` by default; `/sshpanel` is an optional example |
| Visitor IP endpoint | `WZXJDSSH_VISITOR_IP_URL=/get-my-ip`; configurable independently of the web base path |
| Trusted proxies for sign-in and visitor IPs | `WZXJDSSH_TRUSTED_PROXIES=127.0.0.1/32,::1/128`; set actual proxy IPs/CIDRs or `none` |
| Authentication / banner delay | `10000` milliseconds; the first banner line also waits |
| Delay jitter | `10%`, configurable from 0 to 50 |
| Banner line length | 32 bytes including CRLF; range 3–255 |
| Total connections | 4096; actual capacity depends on available resources |
| Concurrent connections per IP | 64; `0` disables this limit |
| Connections per IP per minute | 2048; `0` disables this limit |
| Authentication attempts per connection | Unlimited by default |
| Credential deadline | 20 seconds per connection |
| Address family | Automatic; IPv4 / IPv6 behavior depends on the platform |
| Configuration file | `/etc/wzxjdssh/config` |
| Host keys | `/data` |
| SQLite and IP databases | `/var/lib/wzxjdssh` |
| Record retention | 90 days; configurable in Compose |
| Database size limit | Disabled unless `WZXJDSSH_DATABASE_MAX_MB` is set |

Non-empty policy environment variables override the configuration file. Command-line options override corresponding settings. `-v` enables connection logging; `-vv` enables debug logging. Times are in milliseconds unless the parameter name states otherwise. Settings in the console display the running configuration.

</details>

<a id="section-5"></a>
<a id="onepanel"></a>

## 4. Deploy with 1Panel

1. For a new deployment, open **Containers → Compose** and paste the YAML. For an existing deployment, [edit the original project](#section-11).
2. Enter the administrator password. Check that port `2222` does not conflict with real SSH access. Keep both `hostkeys` and `records`.
3. Wait for a healthy status. The console is at `http://127.0.0.1:2223/` on the host. Configure an [HTTPS reverse proxy](#section-8) for remote access.
4. Sign in and check the version, build number and storage in Settings. Confirm that the live counters refresh.

<a id="section-6"></a>
<a id="statistics"></a>

## 5. Read the dashboard and filter connections

- **Compare periods:** Select 7 days and Previous period to compare equal elapsed intervals. At 14:20 UTC, the earlier interval also ends at 14:20 on its last day. Previous year starts on the corresponding date last year. All-time has no comparison. Custom ranges cover up to 366 inclusive days.
- **Live vs historical:** Active counters, both live rankings and today's count ignore the date filter. Default refresh intervals are 5 seconds for live data, 15 for totals, 30 for historical rankings and 60 for trends. Longer user intervals take precedence. Manual refresh may reuse valid cached results.
- **Charts:** One day uses hourly points, 2–93 days use daily points and longer ranges use weeks or groups of weeks. Traffic and delay are cumulative values for connections started during the period. Peak concurrency is reconstructed from retained intervals only.
- **Find long connections:** Set minimum duration to `60000` ms and sort by longest duration, descending, to show connections lasting at least a minute. Traffic is in bytes. Filters apply before grouping by IP and carry over to details. Local geolocation filters match at most 100,000 addresses.

<details>
<summary>Languages, appearance and console metrics</summary>

### Web console languages and appearance

The sign-in page and console support Chinese and English. On first visit, the browser's preferred language selects Chinese for `zh` variants and English for other languages. The **English / 中文** button changes the language and remembers the preference in the browser. Switching language reloads the page while preserving the authenticated session.

Navigation, statistics, connection details, settings, warnings, version notices, dates and numbers follow the selected language. Submitted usernames, passwords, public keys and SSH client identifications remain unchanged. Location names and protocol identifiers retain their original database or protocol values.

Light and dark appearance follows the browser until manually changed. Theme changes use a short, gentle color transition without moving page elements. Browsers requesting reduced motion switch immediately.

### Traffic and trend statistics

The header shows the visitor's IPv4/IPv6 address, location, ASN and organization using the local databases. It compares a browser-side IP endpoint (`WZXJDSSH_VISITOR_IP_URL`, default `/get-my-ip`) with the trusted reverse-proxy or socket source. Different results are shown together; an unavailable endpoint falls back to the server-observed address. Configure `WZXJDSSH_TRUSTED_PROXIES` with only actual proxy IPs/CIDRs (default loopback; `none` ignores forwarded headers). The endpoint accepts JSON with an `ip` field or a plain IP address. A cross-origin endpoint needs CORS; no administrator credentials are sent to it. GeoCN downloads from `ljxi/GeoCN` first and falls back to PBH-BTN; City and ASN retain their existing sources.

The overview shows total SSH bytes sent and received by the server across retained history and live connections. A red thick underline marks sent traffic when it is larger; a green underline marks received traffic when it is larger. Equal totals have no colored underline. Deleting history or clearing the database also removes its traffic from the totals.

Hover over the trend chart, tap it on a touchscreen, or use the keyboard to see the UTC date and actual connection and authentication counts. The selected date is retained across refreshes and window resizing.

### Monitoring and management

- Statistics include active connections, delayed IPs, total server-imposed delay, attempted usernames and passwords, authentication methods and client identifications.
- IP connection records group different source ports under one IP, with newest/oldest pagination and individual connection details.
- Live concurrency and delay rankings show active connections. The historical longest-connection ranking uses the longest single duration per IP; accumulated server delay is displayed separately.
- Details include authentication attempts, SSH client identification, marks, traffic counts, liveness timestamps and simulated-session stages when available.
- Admin sessions expire after one hour without user activity by default. The console can persist a value from 1 to 1440 minutes. Automatic refresh does not extend a session. Restarting the container invalidates sessions.
- Emergency protection closes service TCP connections and pauses new SSH handling for 60 seconds. The web console remains available. It does not modify host firewall rules or require additional capabilities. Closing sockets can cause kernel FIN/RST packets.
- Clearing the database requires a warning dialog and the current admin password. It closes connections and pauses SSH first, then removes connection history, credentials, statistics and client marks. Settings, host keys and IP databases are kept. This operation cannot be undone.

</details>

<a id="section-7"></a>
<a id="ports"></a>

## 6. Ports and paths

SSH maps host `2222` to container `2222`. The web console maps host `127.0.0.1:2223` to container `2223`. Loopback is local to the Docker host. The base path defaults to `/`; set `WZXJDSSH_WEB_BASE_PATH=/sshpanel` to use `/sshpanel/`.

<a id="defaults"></a>

<details>
<summary>Configuration file and SSH identification</summary>

The default SSH identification is `SSH-2.0-OpenSSH_10.6p1`, the version before the [OpenSSH 10.6p2 security fix](https://www.openssh.com/txt/release-10.6p2), without a Debian suffix. Only the advertised identification changes; the underlying implementation remains Go SSH. A non-empty `WZXJDSSH_SERVER_VERSION` overrides the default.

Settings shows the active SSH banner alongside session settings. Confirm the administrator password to change it without restarting. The input fixes the `SSH-2.0-` prefix; enter only the version and optional comment. The complete identification must be printable ASCII and at most 253 bytes. Changes apply to new SSH connections and leave existing connections intact. Web changes are process-local and do not modify Compose or SQLite. Restarting or reloading configuration restores the existing Compose and configuration-file precedence.

The server defaults to `SSH-2.0-OpenSSH_10.6p1`. Set `WZXJDSSH_SERVER_VERSION` to another full ASCII `SSH-2.0-...` string if needed. An empty value in the supplied Compose file expands to `SSH-2.0-OpenSSH_10.6p1` and overrides the image's built-in identification. This changes the identification string, not the underlying SSH implementation. No host SSH port detection is performed.

The Chinese [Compose and upgrade guide](COMPOSE.zh-CN.md) documents every environment setting, host networking, bind mounts and reverse-proxy examples. [Default configuration](configs/wzxjdssh.conf) lists the core policy values.

</details>

<a id="section-8"></a>
<a id="proxy"></a>

## 7. Nginx and HTTPS

For Nginx on the Docker host, set `WZXJDSSH_WEB_BASE_PATH=/sshpanel` and `WZXJDSSH_WEB_SECURE_COOKIE=true`. Add the following to an existing HTTPS site, keeping the path prefix.

```nginx
location = /sshpanel {
    return 308 /sshpanel/;
}
location /sshpanel/ {
    proxy_pass http://127.0.0.1:2223;
    proxy_set_header Host $http_host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $remote_addr;
    proxy_http_version 1.1;
}
```

Trust only actual proxy addresses in `WZXJDSSH_TRUSTED_PROXIES`. A containerized proxy must use a reachable upstream, not its own loopback. The visitor endpoint `/get-my-ip` is independent of the base path and must be served separately. See [proxy examples](COMPOSE.zh-CN.md#来访者-ip-与双路校验).

<a id="section-9"></a>
<a id="operations"></a>

## 8. Data and maintenance

Keep both persistent volumes across upgrades. Bind-mounted directories must be writable by container UID/GID `65532:65532`, unless your Compose explicitly uses another user to initialize them. Only one instance may write to a given SQLite directory. Back up a stopped service's entire records volume, or use the SQLite Backup API for a live backup; copying only the main database may omit WAL data.

Version 2.2.0 validates existing database structure and integrity before listening. The records volume also contains `records.sqlite.initialized`. If a previously initialized database is missing, truncated or damaged, startup is refused. Detected file loss, replacement, obvious damage or permanent SQLite read/write errors during operation stop SSH and Web with a nonzero exit status. Existing files are preserved; no empty replacement database is created. Stop the deployment, preserve the affected directory and restore a complete backup. A first-time empty directory is initialized normally. If the entire directory and its initialization marker disappear together, the application cannot distinguish that from a first deployment.

Captured authentication data is sensitive. Restrict access to the console, volumes and backups. A public-key probe records the public key supplied by the client and does not prove possession of its private key.

`WZXJDSSH_DATABASE_MAX_MB=1024` enables an approximately 1 GiB database limit, including WAL/SHM. Cleanup removes the oldest history first and aims for about 90% of the limit to reduce repeated cleanup. Active connection metadata is retained. Writes and cleanup can briefly exceed the limit. The limit does not cover logs, backups, host keys or IP databases.

<details>
<summary>How it works and session liveness</summary>

### How it works

In the default `ssh` mode, the server exchanges SSH identification strings, negotiates real key exchange, signs with persistent host keys and establishes an encrypted transport. Password, public-key and keyboard-interactive attempts are recorded. Authentication is normally rejected after a configurable wait: 10 seconds by default, with independent random jitter.

Connections interrupted by the client during authentication delay can receive a cooldown mark. A marked client that reconnects with the same IP and full SSH identification waits adaptively before receiving simulated authentication success. It then enters an isolated session with randomly delayed replies. **No system commands are executed, and no real shell, SFTP or port forwarding is provided.**

If an IP opens overlapping connections within the concurrency window, the concurrent-IP slow policy takes priority. Connections continue delayed rejection without creating authentication-timeout marks. The default cooldown is one idle hour after the last connection closes.

The optional `banner` mode slowly sends printable pre-identification lines ending in CRLF. The first line also waits. This mode does not complete an SSH handshake.

Slow connections have no fixed lifetime limit. New admissions can evict the longest-held slow connection when capacity is full. Client timeouts and disconnects still end connections; a honeypot cannot override a client's own deadlines.

Connections that do not submit credentials are handled individually. By default, a connection that has not submitted a username with a password, public key or interactive answer within 20 seconds is reclaimed without an IP mark. `none` authentication, a handshake alone or requesting an interactive challenge is insufficient. The required SSH negotiation still takes place before classification; socket closure may emit FIN/RST.

### Simulated sessions and liveness

Adaptive cooldown authentication starts at 10 seconds, decreases on early departure and increases only after a qualifying session. It stays between 3 and 15 seconds by default and applies random jitter. Learning is held in memory, discarded when the mark expires and reset on restart.

After simulated authentication succeeds, the server immediately requests an SSH-level liveness reply, even if the client opens no channel. Later requests follow the configured interval. Either a corresponding success or failure reply confirms the SSH client is responding; TCP ACKs and elapsed server time do not.

The defaults are a 60-second interval, 30-second response windows and three missed windows. Only one request per connection can be outstanding. The response calculation excludes deliberate local delays but also has a hard overall bound, preventing endless extension. FIN/RST disconnects are reclaimed promptly. Responsive slow connections have no fixed lifetime deadline.

The teal duration in the live-connections ranking is labeled **Total server delay**. It sums deliberate authentication and response waits, including the ongoing delay. Waiting for the client, heartbeat intervals and connection age alone are excluded. Online duration and verified simulated time remain separate measures.

“Verified simulated time” advances only to the latest valid SSH reply. The subsequent unconfirmed tail is shown separately. Older records are not retroactively estimated. Connection duration, confirmed time and actual server delay measure different things. SSH responsiveness does not establish that a scanner has stopped other work.

</details>

<details>
<summary>Local IP databases</summary>

Local GeoLite2-City, GeoLite2-ASN and GeoCN data are merged for City, ASN, Chinese administrative divisions, ISP and network-type labels. Lookups use a bounded LRU cache and do not run inside SSH handling. IPv4 and IPv6 are supported.

Missing databases download in the background. Existing databases update every 45 days by default; failures keep the previous files. The console provides status and a manual update button. The default cache holds 300 entries with a 300-second idle expiry. IP location is approximate and does not identify an attacker or exact address.

City and ASN data from MaxMind GeoLite2 are distributed through [PBH-BTN/GeoLite.mmdb](https://github.com/PBH-BTN/GeoLite.mmdb/releases). GeoCN downloads directly from [ljxi/GeoCN](https://github.com/ljxi/GeoCN/releases) first and falls back to PBH-BTN raw and Release URLs. See [geodata/README.md](geodata/README.md) and [third-party notices](THIRD-PARTY-NOTICES.txt). The databases live under the records directory, separately from the SQLite size cap and clear-database action. Reserve disk space for both databases and update files.

</details>

<a id="section-10"></a>
<a id="offline"></a>

## 9. Offline image

Download `wzxjdssh-2.5.0-linux-amd64.tar.gz` and `SHA256SUMS` from [v2.5.0](https://github.com/EttijBaqaee/wzxjdssh/releases/tag/v2.5.0). Check the archive digest and import it in 1Panel. Do not import the source archive. Replace only these two service keys:

```yaml
image: wzxjdssh:2.5.0
pull_policy: never
```

<a id="section-11"></a>
<a id="upgrades"></a>

## 10. Updates and backups

1. Save the original Compose settings. Stop the service and back up both `hostkeys` and `records`, preserving ownership and permissions. Copying only the main database while running can miss WAL data.
2. Pull `ghcr.io/ettijbaqaee/wzxjdssh:2.5.0` in 1Panel. Edit the original project and recreate its service. Keep both volumes and never run two writers against one directory.
3. Verify health, host keys, history, settings, version **2.5.0** and build **2026122801**. For rollback stop the new service, restore the old image and use the matching backup.

SQLite schema 4 is unchanged from 2.4.x. Update checks only notify you. See [build identity, checksums and API](docs/development-2.5.md) and [earlier upgrade paths](COMPOSE.zh-CN.md#密钥卷与升级).

<details>
<summary>How the release check works</summary>

After sign-in, the console checks the latest stable GitHub release. A newer version adds a red oval with white **new** text next to the current version. Clicking it opens the [latest GitHub release](https://github.com/EttijBaqaee/wzxjdssh/releases/latest). Settings includes a manual check.

Checks have an 8-second timeout and one request in flight, use ETag and cache successful results for one hour. Automatic retries after failure wait ten minutes; manual checks are limited to one every 30 seconds. Failures preserve the last valid result and display a reason. Draft and prerelease versions are excluded.

</details>

<a id="section-12"></a>
<a id="faq"></a>

## 11. Frequently asked questions

**Why is the console reachable but not ready?** The configuration error page can return HTTP 200 while the prefixed `healthz` and management API return 503. Check administrator settings, retention and size limits. Fix the settings and recreate the service.

**Why is the year-over-year percentage missing?** The default 90-day retention usually cannot cover the previous year. Longer retention cannot recover deleted records.

**Why is there an update for the same version?** A later build may retain the version number. `pull_policy: missing` reuses a cached image. Pull again or import the replacement archive, recreate the service and check the build number.

<a id="section-13"></a>
<a id="license"></a>

## License and sources

Copyright (c) 2026 EttijBaqaee.

This project is licensed under the [GNU AGPLv3](LICENSE), version 3 only (`AGPL-3.0-only`). Third-party dependencies retain their own licenses; see [THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt).

<a id="section-14"></a>
<a id="privacy"></a>

## Privacy notice

The project includes no telemetry, behavioral analytics or centralized reporting to the authors. It does not automatically upload SSH connection records, attempted usernames, passwords, public keys or database contents to the authors or third parties. Administrators view records through their own instance's management API, which sends that data to the administrator's browser. Operators are responsible for securing the management endpoint and its transport.

Connection information and authentication content submitted by clients are stored in a local SQLite database and persistent directories controlled by the operator. Passwords and interactive answers are recorded as submitted; built-in database encryption is not provided. Public-key records do not contain client private keys. Operators must manage access, retention, backups and deletion, and lawfully handle any personal or sensitive information involved. Deleting records does not securely erase disks, backups or snapshots.

The current version makes the following outbound requests:

- **Release checks:** the server queries the official GitHub API for the latest release. Request headers include the project name and current version, without connection records or authentication content.
- **IP database downloads and updates:** when the relevant functions are enabled, the server accesses the default GitHub-hosted database sources or operator-configured download URLs. Attribution lookups run locally and do not submit individual queried IP addresses to the download sites.
- **Visitor IP lookup:** the management page requests the operator-configured endpoint from the browser, defaulting to the same-origin `/get-my-ip` path. Cross-origin endpoints receive no administrator session cookie from this project. The endpoint can observe the browser's public egress IP and ordinary HTTP request information.

Recipients of these requests can still observe the requester's public egress IP, request time and necessary request metadata. Custom endpoints, reverse proxies, hosting platforms and other third-party services apply their own logging and privacy rules. The management page uses a session cookie for sign-in and browser-local storage for preferences such as language and theme, not cross-site tracking. This notice describes the default behavior of the current repository code; modified versions and third-party deployments may differ.

<a id="section-15"></a>
<a id="disclaimer"></a>

## Disclaimer

This project is intended for SSH honeypot deployment, security research and connection observation. Operators should use it only on systems and networks they own or are expressly authorized to operate, and must ensure that deployment, data collection and subsequent processing comply with applicable law and relevant agreements. The project grants no additional authorization to access other systems, use captured credentials or process other people's data.

The project is provided "as is." To the extent permitted by applicable law, the authors and contributors provide no express or implied warranties, including merchantability, fitness for a particular purpose or non-infringement. They do not guarantee defect-free software, protection against every attack or any particular delay effect. A honeypot does not replace system updates, access controls or other security measures.

Operators must assess and accept the risks of configuration, operation and maintenance, including resource exhaustion, service interruption, data loss, exposure of authentication information and effects on other services. To the maximum extent permitted by applicable law, the authors and contributors are not liable for losses arising from using, modifying, distributing or being unable to use the project. This does not exclude or limit liability that cannot lawfully be excluded or limited.

Third-party code, data and services remain subject to their original licenses and terms. This project does not guarantee their availability, accuracy or security. Modified versions, derivative projects and third-party services are the responsibility of their providers and must not be represented as endorsed or warranted by the original authors.

Use, modification, distribution and network provision of modified versions must comply with the applicable requirements of the [GNU AGPLv3](LICENSE), including preserving relevant notices, providing Corresponding Source and, where applicable, offering remote interacting users access to the modified version's Corresponding Source. This statement adds no restrictions beyond the license and does not reduce the rights it grants. The license and applicable law govern licensing, warranty and liability.

# wzxjdssh

<a href="docs/images/logo-white.png"><img src="docs/images/brand-white.png" alt="wzxjdssh · SSH Tarpit logo on white" width="480"></a>

[![中文](https://img.shields.io/badge/Language-中文-087f79)](README.md) [![English](https://img.shields.io/badge/Language-English-087f79)](README.en.md)

**wzxjdssh** comes from the pinyin initials of **“我这系假的SSH”**: *wo zhe xi jia de SSH*. The SSH suffix is kept as the protocol abbreviation.

A Docker-deployed SSH honeypot with real SSHv2 negotiation, delayed authentication rejection, isolated simulated sessions, SQLite records and a web console.

The icon combines a slow snail, a shell-mounted terminal lure and a reinforced shell: delayed responses, SSH deception and resilience under sustained connections.

Current version: [**2.4.4**](https://github.com/EttijBaqaee/wzxjdssh/releases/tag/v2.4.4). Image: `ghcr.io/ettijbaqaee/wzxjdssh:2.4.4` for Linux amd64, also available under the `latest` tag.

The default SSH identification is `SSH-2.0-OpenSSH_10.6p1`, the version before the [OpenSSH 10.6p2 security fix](https://www.openssh.com/txt/release-10.6p2), without a Debian suffix. Only the advertised identification changes; the underlying implementation remains Go SSH. A non-empty `WZXJDSSH_SERVER_VERSION` overrides the default.

Settings shows the active SSH banner alongside session settings. Confirm the administrator password to change it without restarting. The input fixes the `SSH-2.0-` prefix; enter only the version and optional comment. The complete identification must be printable ASCII and at most 253 bytes. Changes apply to new SSH connections and leave existing connections intact. Web changes are process-local and do not modify Compose or SQLite. Restarting or reloading configuration restores the existing Compose and configuration-file precedence.

**Quick navigation**

- **Project:** [Console preview](#preview) · [Release notes](#release-2-4-4) · [Full changelog](CHANGELOG.md)
- **Deployment:** [Docker and 1Panel](#deployment) · [Configuration and storage](#configuration) · [Upgrades](#upgrades)
- **Project terms:** [License](#license) · [Privacy notice](#privacy) · [Disclaimer](#disclaimer)

<a id="preview"></a>

## Management console preview

[![v2.4.4 overview with current metrics, totals, trends and separate rankings](docs/images/admin-console-2.4.4.en.png)](docs/images/admin-console-2.4.4.en.png)

The v2.4.4 overview uses synthetic data throughout this preview. Click to open the full image.

<a id="release-2-4-4"></a>

## 2.4.4 Release notes

First published 2026-12-26 · Reissued 2026-12-28 under the same version

- **Already on 2.4.4?** Pull the same tag again in 1Panel, then recreate the service in the original Compose project. The default `pull_policy: missing` reuses the cached image. For offline upgrades, download and import the replacement archive.
- **Overview:** Wide screens show twelve metrics in six columns. Phones initially show four current metrics. Switch between all and fewer metrics, or select an underlined duration to see its exact value. Each management path remembers these three choices in the browser, not ranking data. With local storage disabled, preferences last only for the current page.
- **Rankings:** All eight panels are visible without expanding any groups. Panels in a row align to the shortest list, subject to a responsive minimum height. Titles stay in place as longer lists scroll independently. Use the mouse wheel, scrollbar, keyboard or touch.
- **Sensitive data:** Authentication rankings, including attempted usernames and passwords, are visible after sign-in. Cover them before sharing your screen or capturing a screenshot. Sign out when finished.
- **Refresh:** Reading position is preserved. The trend chart updates values in place without dropping the selected date or keyboard focus.
- **Upgrade:** No changes to SSH behavior, counting rules, database schema or Compose parameters. No migration from 2.4.3 is required.

<details>
<summary>Previous release notes (2.0.0–2.4.3)</summary>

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

## Web console languages and appearance

The sign-in page and console support Chinese and English. On first visit, the browser's preferred language selects Chinese for `zh` variants and English for other languages. The **English / 中文** button changes the language and remembers the preference in the browser. Switching language reloads the page while preserving the authenticated session.

Navigation, statistics, connection details, settings, warnings, version notices, dates and numbers follow the selected language. Submitted usernames, passwords, public keys and SSH client identifications remain unchanged. Location names and protocol identifiers retain their original database or protocol values.

Light and dark appearance follows the browser until manually changed. Theme changes use a short, gentle color transition without moving page elements. Browsers requesting reduced motion switch immediately.

## Traffic and trend statistics

The header shows the visitor's IPv4/IPv6 address, location, ASN and organization using the local databases. It compares a browser-side IP endpoint (`WZXJDSSH_VISITOR_IP_URL`, default `/get-my-ip`) with the trusted reverse-proxy or socket source. Different results are shown together; an unavailable endpoint falls back to the server-observed address. Configure `WZXJDSSH_TRUSTED_PROXIES` with only actual proxy IPs/CIDRs (default loopback; `none` ignores forwarded headers). The endpoint accepts JSON with an `ip` field or a plain IP address. A cross-origin endpoint needs CORS; no administrator credentials are sent to it. GeoCN downloads from `ljxi/GeoCN` first and falls back to PBH-BTN; City and ASN retain their existing sources.

The overview shows total SSH bytes sent and received by the server across retained history and live connections. A red thick underline marks sent traffic when it is larger; a green underline marks received traffic when it is larger. Equal totals have no colored underline. Deleting history or clearing the database also removes its traffic from the totals.

Hover over the trend chart, tap it on a touchscreen, or use the keyboard to see the UTC date and actual connection and authentication counts. The selected date is retained across refreshes and window resizing.

## How it works

In the default `ssh` mode, the server exchanges SSH identification strings, negotiates real key exchange, signs with persistent host keys and establishes an encrypted transport. Password, public-key and keyboard-interactive attempts are recorded. Authentication is normally rejected after a configurable wait: 10 seconds by default, with independent random jitter.

Connections interrupted by the client during authentication delay can receive a cooldown mark. A marked client that reconnects with the same IP and full SSH identification waits adaptively before receiving simulated authentication success. It then enters an isolated session with randomly delayed replies. **No system commands are executed, and no real shell, SFTP or port forwarding is provided.**

If an IP opens overlapping connections within the concurrency window, the concurrent-IP slow policy takes priority. Connections continue delayed rejection without creating authentication-timeout marks. The default cooldown is one idle hour after the last connection closes.

The optional `banner` mode slowly sends printable pre-identification lines ending in CRLF. The first line also waits. This mode does not complete an SSH handshake.

Slow connections have no fixed lifetime limit. New admissions can evict the longest-held slow connection when capacity is full. Client timeouts and disconnects still end connections; a honeypot cannot override a client's own deadlines.

<a id="deployment"></a>

## Quick start with Docker Compose

Use the supplied [Compose file](compose.release.yaml) with `ghcr.io/ettijbaqaee/wzxjdssh:2.4.4` and `pull_policy: missing`. For offline deployments, download the image archive from the [v2.4.4 release](https://github.com/EttijBaqaee/wzxjdssh/releases/tag/v2.4.4), import it in 1Panel, and set `image` to `wzxjdssh:2.4.4` and `pull_policy` to `never`. You can also build the repository's `Dockerfile` in 1Panel; its final stage is the release image. Import the Compose file in 1Panel, set the environment values using [.env.example](.env.example), and deploy it from **Containers → Compose**.

Set at least a long, unique administrator password:

```dotenv
WZXJDSSH_ADMIN_USERNAME=admin
WZXJDSSH_ADMIN_PASSWORD=replace-with-your-own-long-password
WZXJDSSH_PORT=2222
WZXJDSSH_WEB_PORT=2223
WZXJDSSH_WEB_BIND=127.0.0.1
WZXJDSSH_WEB_BASE_PATH=/wzxjdssh/
```

An empty admin username defaults to `admin`. The password must contain at least 8 characters and must not contain whitespace. The supplied Compose file maps host SSH port `2222` to container port `2222`; set `WZXJDSSH_PORT=22` only after ensuring it will not conflict with the host's real SSH service. Web access is bound to host loopback by default. Use an HTTPS reverse proxy for remote administration.

Invalid administrator settings, retention, database size limits, secure-cookie values or IP database switches and numeric options pause SSH and database initialization. When the console can listen, its entry point returns a bilingual page with HTTP 200. The `healthz` endpoint and API return 503 until ready. Use the health endpoint for readiness checks. Bilingual errors are logged at startup and every minute. Fix the Compose environment and recreate the container. Guidance reloads when the same endpoint is ready. For invalid Web enablement, path or listener options, check the logs. Submitting the login form removes whitespace from both fields.

The server defaults to `SSH-2.0-OpenSSH_10.6p1`. Set `WZXJDSSH_SERVER_VERSION` to another full ASCII `SSH-2.0-...` string if needed. An empty value in the supplied Compose file expands to `SSH-2.0-OpenSSH_10.6p1` and overrides the image's built-in identification. This changes the identification string, not the underlying SSH implementation. No host SSH port detection is performed.

The Chinese [Compose and upgrade guide](COMPOSE.zh-CN.md) documents every environment setting, host networking, bind mounts and reverse-proxy examples. [Default configuration](configs/wzxjdssh.conf) lists the core policy values.

To change `/get-my-ip`, set `WZXJDSSH_VISITOR_IP_URL=/visitor-ip` in the 1Panel Compose environment editor or `.env` when using the supplied Compose file. In a custom Compose file, set `WZXJDSSH_VISITOR_IP_URL: "/visitor-ip"` under the service's `environment:`. Configure the matching Nginx `location = /visitor-ip`, recreate the application container while keeping its data volumes, and reload Nginx. This setting specifies the browser's endpoint; the application does not create the endpoint itself. Paths start at the website root and are independent of `WZXJDSSH_WEB_BASE_PATH`. See the [matching Compose and Nginx examples](COMPOSE.zh-CN.md#修改来访者-ip-接口路径).

<a id="configuration"></a>

## Ports, configuration and storage

| Item | Default / behavior |
| --- | --- |
| SSH port | `2222` inside the container |
| Web listener | `:2223`; the supplied Compose binds the published port to `127.0.0.1` |
| Web base path | `/wzxjdssh/` in the supplied Compose |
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

Keep both persistent volumes across upgrades. Bind-mounted directories must be writable by container UID/GID `65532:65532`, unless your Compose explicitly uses another user to initialize them. Only one instance may write to a given SQLite directory. Back up a stopped service's entire records volume, or use the SQLite Backup API for a live backup; copying only the main database may omit WAL data.

Version 2.2.0 validates existing database structure and integrity before listening. The records volume also contains `records.sqlite.initialized`. If a previously initialized database is missing, truncated or damaged, startup is refused. Detected file loss, replacement, obvious damage or permanent SQLite read/write errors during operation stop SSH and Web with a nonzero exit status. Existing files are preserved; no empty replacement database is created. Stop the deployment, preserve the affected directory and restore a complete backup. A first-time empty directory is initialized normally. If the entire directory and its initialization marker disappear together, the application cannot distinguish that from a first deployment.

Captured authentication data is sensitive. Restrict access to the console, volumes and backups. A public-key probe records the public key supplied by the client and does not prove possession of its private key.

`WZXJDSSH_DATABASE_MAX_MB=1024` enables an approximately 1 GiB database limit, including WAL/SHM. Cleanup removes the oldest history first and aims for about 90% of the limit to reduce repeated cleanup. Active connection metadata is retained. Writes and cleanup can briefly exceed the limit. The limit does not cover logs, backups, host keys or IP databases.

## Monitoring and management

- Statistics include active connections, delayed IPs, total server-imposed delay, attempted usernames and passwords, authentication methods and client identifications.
- IP connection records group different source ports under one IP, with newest/oldest pagination and individual connection details.
- Live concurrency and delay rankings show active connections. The historical longest-connection ranking uses the longest single duration per IP; accumulated server delay is displayed separately.
- Details include authentication attempts, SSH client identification, marks, traffic counts, liveness timestamps and simulated-session stages when available.
- Admin sessions expire after one hour without user activity by default. The console can persist a value from 1 to 1440 minutes. Automatic refresh does not extend a session. Restarting the container invalidates sessions.
- Emergency protection closes service TCP connections and pauses new SSH handling for 60 seconds. The web console remains available. It does not modify host firewall rules or require additional capabilities. Closing sockets can cause kernel FIN/RST packets.
- Clearing the database requires a warning dialog and the current admin password. It closes connections and pauses SSH first, then removes connection history, credentials, statistics and client marks. Settings, host keys and IP databases are kept. This operation cannot be undone.

Connections that do not submit credentials are handled individually. By default, a connection that has not submitted a username with a password, public key or interactive answer within 20 seconds is reclaimed without an IP mark. `none` authentication, a handshake alone or requesting an interactive challenge is insufficient. The required SSH negotiation still takes place before classification; socket closure may emit FIN/RST.

## Simulated sessions and liveness

Adaptive cooldown authentication starts at 10 seconds, decreases on early departure and increases only after a qualifying session. It stays between 3 and 15 seconds by default and applies random jitter. Learning is held in memory, discarded when the mark expires and reset on restart.

After simulated authentication succeeds, the server immediately requests an SSH-level liveness reply, even if the client opens no channel. Later requests follow the configured interval. Either a corresponding success or failure reply confirms the SSH client is responding; TCP ACKs and elapsed server time do not.

The defaults are a 60-second interval, 30-second response windows and three missed windows. Only one request per connection can be outstanding. The response calculation excludes deliberate local delays but also has a hard overall bound, preventing endless extension. FIN/RST disconnects are reclaimed promptly. Responsive slow connections have no fixed lifetime deadline.

The teal duration in the live-connections ranking is labeled **Total server delay**. It sums deliberate authentication and response waits, including the ongoing delay. Waiting for the client, heartbeat intervals and connection age alone are excluded. Online duration and verified simulated time remain separate measures.

“Verified simulated time” advances only to the latest valid SSH reply. The subsequent unconfirmed tail is shown separately. Older records are not retroactively estimated. Connection duration, confirmed time and actual server delay measure different things. SSH responsiveness does not establish that a scanner has stopped other work.

## IP geolocation

Local GeoLite2-City, GeoLite2-ASN and GeoCN data are merged for City, ASN, Chinese administrative divisions, ISP and network-type labels. Lookups use a bounded LRU cache and do not run inside SSH handling. IPv4 and IPv6 are supported.

Missing databases download in the background. Existing databases update every 45 days by default; failures keep the previous files. The console provides status and a manual update button. The default cache holds 300 entries with a 300-second idle expiry. IP location is approximate and does not identify an attacker or exact address.

City and ASN data from MaxMind GeoLite2 are distributed through [PBH-BTN/GeoLite.mmdb](https://github.com/PBH-BTN/GeoLite.mmdb/releases). GeoCN downloads directly from [ljxi/GeoCN](https://github.com/ljxi/GeoCN/releases) first and falls back to PBH-BTN raw and Release URLs. See [geodata/README.md](geodata/README.md) and [third-party notices](THIRD-PARTY-NOTICES.txt). The databases live under the records directory, separately from the SQLite size cap and clear-database action. Reserve disk space for both databases and update files.

<a id="upgrades"></a>

## Release notifications and upgrades

After sign-in, the console checks the latest stable GitHub release. A newer version adds a red oval with white **new** text next to the current version. Clicking it opens the [latest GitHub release](https://github.com/EttijBaqaee/wzxjdssh/releases/latest). Settings includes a manual check.

Checks have an 8-second timeout and one request in flight, use ETag and cache successful results for one hour. Automatic retries after failure wait ten minutes; manual checks are limited to one every 30 seconds. Failures preserve the last valid result and display a reason. Draft and prerelease versions are excluded.

To upgrade to **2.4.4**, pull the new image, change the original Compose image tag to `2.4.4`, and recreate the service while keeping its data volumes and project name. No new environment variables are required. The existing host-network, port 22, web port 2223 and reverse-proxy path settings remain compatible.

Behind a reverse proxy, list only the actual proxy addresses in `WZXJDSSH_TRUSTED_PROXIES`. Have the public-facing proxy overwrite both `X-Forwarded-For` and `X-Real-IP` with the client address. Set `WZXJDSSH_WEB_SECURE_COOKIE=true` for HTTPS and sign in again after upgrading. Use double quotes around configuration file values containing `#`, for example `ServerVersion "SSH-2.0-Example #7"`.

Upgrading from 2.3.0 keeps SQLite schema version 4, existing data volumes and SSH settings. Visitor display uses the default endpoint unless `WZXJDSSH_VISITOR_IP_URL` is changed; configure `WZXJDSSH_TRUSTED_PROXIES` for the actual proxy addresses. Upgrading from 2.2.0 also backfills traffic summaries on first startup. The project is licensed under AGPLv3; see [LICENSE](LICENSE).

Release assets include the runtime image, runtime source and deployment documentation. See [CHANGELOG.md](CHANGELOG.md) for release changes.

Version 2.2.0 upgrades the SQLite schema to version 4 and maintains transactional summaries for statistics and rankings. Stop the Compose deployment and back up the records volume before upgrading. Allow extra disk space for migration and WAL files. To roll back, restore both the earlier image and its database backup; earlier binaries cannot open the upgraded schema. Existing Compose parameters remain valid.

<a id="license"></a>

## License

Copyright (c) 2026 EttijBaqaee.

This project is licensed under the [GNU AGPLv3](LICENSE), version 3 only (`AGPL-3.0-only`). Third-party dependencies retain their own licenses; see [THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt).

<a id="disclaimer"></a>

## Disclaimer

This project is intended for SSH honeypot deployment, security research and connection observation. Operators should use it only on systems and networks they own or are expressly authorized to operate, and must ensure that deployment, data collection and subsequent processing comply with applicable law and relevant agreements. The project grants no additional authorization to access other systems, use captured credentials or process other people's data.

The project is provided "as is." To the extent permitted by applicable law, the authors and contributors provide no express or implied warranties, including merchantability, fitness for a particular purpose or non-infringement. They do not guarantee defect-free software, protection against every attack or any particular delay effect. A honeypot does not replace system updates, access controls or other security measures.

Operators must assess and accept the risks of configuration, operation and maintenance, including resource exhaustion, service interruption, data loss, exposure of authentication information and effects on other services. To the maximum extent permitted by applicable law, the authors and contributors are not liable for losses arising from using, modifying, distributing or being unable to use the project. This does not exclude or limit liability that cannot lawfully be excluded or limited.

Third-party code, data and services remain subject to their original licenses and terms. This project does not guarantee their availability, accuracy or security. Modified versions, derivative projects and third-party services are the responsibility of their providers and must not be represented as endorsed or warranted by the original authors.

Use, modification, distribution and network provision of modified versions must comply with the applicable requirements of the [GNU AGPLv3](LICENSE), including preserving relevant notices, providing Corresponding Source and, where applicable, offering remote interacting users access to the modified version's Corresponding Source. This statement adds no restrictions beyond the license and does not reduce the rights it grants. The license and applicable law govern licensing, warranty and liability.

<a id="privacy"></a>

## Privacy notice

The project includes no telemetry, behavioral analytics or centralized reporting to the authors. It does not automatically upload SSH connection records, attempted usernames, passwords, public keys or database contents to the authors or third parties. Administrators view records through their own instance's management API, which sends that data to the administrator's browser. Operators are responsible for securing the management endpoint and its transport.

Connection information and authentication content submitted by clients are stored in a local SQLite database and persistent directories controlled by the operator. Passwords and interactive answers are recorded as submitted; built-in database encryption is not provided. Public-key records do not contain client private keys. Operators must manage access, retention, backups and deletion, and lawfully handle any personal or sensitive information involved. Deleting records does not securely erase disks, backups or snapshots.

The current version makes the following outbound requests:

- **Release checks:** the server queries the official GitHub API for the latest release. Request headers include the project name and current version, without connection records or authentication content.
- **IP database downloads and updates:** when the relevant functions are enabled, the server accesses the default GitHub-hosted database sources or operator-configured download URLs. Attribution lookups run locally and do not submit individual queried IP addresses to the download sites.
- **Visitor IP lookup:** the management page requests the operator-configured endpoint from the browser, defaulting to the same-origin `/get-my-ip` path. Cross-origin endpoints receive no administrator session cookie from this project. The endpoint can observe the browser's public egress IP and ordinary HTTP request information.

Recipients of these requests can still observe the requester's public egress IP, request time and necessary request metadata. Custom endpoints, reverse proxies, hosting platforms and other third-party services apply their own logging and privacy rules. The management page uses a session cookie for sign-in and browser-local storage for preferences such as language and theme, not cross-site tracking. This notice describes the default behavior of the current repository code; modified versions and third-party deployments may differ.

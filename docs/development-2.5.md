# 2.5.0 · 构建与接口 / Build and API notes

适用于 [2.5.0 正式版](https://github.com/EttijBaqaee/wzxjdssh/releases/tag/v2.5.0)。本文档供构建者和管理接口使用者参考；正常升级不需要手动设置构建参数。

These notes cover the 2.5.0 release. No build arguments or additional services are needed at runtime.

## Build identity / 构建身份

Official builds must supply the **same** four build arguments to the binary and the image. `VERSION` is the semantic version. `BUILD_NUMBER` is a strictly increasing positive integer per version (e.g. `2026122801`, never reuse a number). `VCS_REF` is the full lowercase Git SHA. `BUILD_TIME` is an RFC 3339 UTC timestamp without fractional seconds. An empty or incomplete identity is a custom build. Never infer build order from the time somebody edited the release text.

正式重发必须递增构建号。配置项仅用于构建，不写进运行中的编排环境。直接编译时使用与镜像相同的链接参数：

```sh
CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false \
  -ldflags="-s -w -buildid= -X main.version=$VERSION -X main.buildNumber=$BUILD_NUMBER -X main.buildRevision=$VCS_REF -X main.buildTime=$BUILD_TIME" \
  -o wzxjdssh .
```

After assembling the final artifacts, pass their exact public filenames to the helper (Python 3.11+; no network or credentials):

```sh
python3 tools/release_info.py --revision "$VCS_REF" --number "$BUILD_NUMBER" \
  --time "$BUILD_TIME" --output release-meta "$IMAGE_ARCHIVE" "$SOURCE_ARCHIVE"
```

将 `release-meta/build.md` 中生成的单行 HTML 注释原样附在同一 GitHub Release 正文中，仅一次；另行发布 `release-meta/SHA256SUMS`，校验时在下载目录执行 `sha256sum -c SHA256SUMS`。正式清单应包含全部公开附件（清单本身除外）。重复执行请改用新的输出目录，不覆盖旧材料。

Append the generated marker **once** to the matching GitHub release body and attach the checksum list for the final artifacts. The existing latest-release request reads that marker with the normal ETag. No additional external request is made. The build ID is informational, not a signature. A higher semantic version takes precedence. For equal versions, only a higher valid official build number signals a rebuild. Missing metadata or conflicting equal-number revisions are not upgrades.

## Protected console endpoints / 管理接口

All requests retain the existing management prefix and session checks. `GET api/stats` without parameters is unchanged. The new UI requests only the parts it needs:

| Query | Meaning |
| --- | --- |
| `part=live` | In-memory snapshot and local attribution, without historical SQLite reads |
| `part=summary` | Totals and comparable prior period, read in one SQLite snapshot; `compare=previous` (default) or `compare=year` |
| `part=ranks` | Historical source and authentication rankings, independently of live rankings |
| `part=trend&metric=counts` | Alternatives: `ips`, `delay`, `traffic`, `peak` |

`range=all|today|yesterday|7d|30d|90d|custom`; custom periods require `from` and `to` in `YYYY-MM-DD`. Returned UTC millisecond timestamps use `[from,until)`. Trend points use `day` as the UTC bucket start. With `counts`, the two series are connections and attempts. For `traffic`, the same two fields are sent and received bytes. Single-series metrics use the first field for distinct IPs, delay in milliseconds or peak concurrency.

`api/ips` and `api/connections` additionally accept `online=0|1`, `method`, `reason`, `country`, `asn`, `from`, `to`, `duration_min/max`, `delay_min/max`, `traffic_min/max` (suffixes `_min` and `_max` are independent). Time values are milliseconds, traffic is combined bytes. `sort=first|last|connections|active|attempts|duration|delay|traffic`, `dir=asc|desc`. Drill-down sorts individual rows, using start time for aggregate-only counts. Unsupported fields for sort, invalid dates or inverted numeric bounds yield HTTP 400.

## Regression / 回归

From a source checkout run `go test -p 1 -mod=readonly -count=1 -run '^TestDashboard250' .`. These tests use a temporary SQLite database and an in-process release API fixture. The source release archive omits the test file. No SSH listener, deployment or live data is needed.

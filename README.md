# <img src="web/apple-touch-icon.png" alt="" width="32" height="32" align="absmiddle" /> 我这系假的 SSH · wzxjdssh · 2.5.0

[![简体中文](https://img.shields.io/badge/简体中文-当前页面-blue)](README.md) [![English](https://img.shields.io/badge/English-Readme-lightgrey)](README.en.md)

**wzxjdssh** 是一款可自部署的 SSH 蜜罐，名称取自“我这系假的SSH”的拼音首字母。它在独立端口接收 SSH 连接，让你在浏览器中查看连接持续了多久、来源如何变化，以及哪些时段最繁忙。它不会执行系统命令，也不提供真实 Shell、SFTP 或端口转发。

- **SSH 陷阱与隔离会话**：认证延迟、慢速横幅、持久主机密钥和独立仿真会话。
- **持久记录与管理控制台**：SQLite 历史、IP 归属、八张榜单、趋势图和中英文管理页面。
- **全局统计时段**：支持全部、今天、昨天、近 7/30/90 天、自定义范围，以及同比和环比。
- **记录搜索与排序**：组合日期、状态、认证、地区、ASN、原因、时长和流量条件，按八个指标排序。
- **独立刷新与构建识别**：实时数据不等待历史统计；版本提示区分新版本和同版本新构建。
- **Docker 和 1Panel 部署**：提供 Linux amd64 正式镜像、完整编排和离线镜像包。

**快速导航**

- **了解项目**：[界面预览](#section-1) · [更新说明](#release-2-5-0) · [完整更新日志](CHANGELOG.md)
- **部署**：[Docker 镜像](#section-2) · [1Panel](#section-5) · [离线镜像](#section-10)
- **配置**：[完整编排](#section-3) · [环境变量](#section-4) · [端口与路径](#section-7) · [Nginx 反代](#section-8)
- **使用与维护**：[统计与筛选](#section-6) · [数据与运维](#section-9) · [升级与备份](#section-11) · [常见问题](#section-12)
- **项目条款**：[开源许可](#section-13) · [隐私说明](#section-14) · [免责声明](#section-15)

<a id="release-2-5-0"></a>

## 2.5.0 更新说明

2026-12-28 · [GitHub Release 与下载](https://github.com/EttijBaqaee/wzxjdssh/releases/tag/v2.5.0)

- **统计范围与比较**：按 UTC 查看全部、今天、昨天、近 7/30/90 天或自定义日期；可对比等长上期或去年同期，闰日对齐到去年 2 月末。支持连接、认证、独立 IP、拖延、流量及并发峰值趋势。
- **实时与历史分区**：实时卡片和两张实时榜独立于历史查询。总量、历史榜和趋势分别刷新，同一时段的重复查询共享缓存；写入、过期清理、容量回收和清库后缓存失效。慢查询或统计错误不阻塞实时数据。
- **高级记录筛选**：按时间、在线状态、认证方式、国家/地区/省份、ASN、关闭原因、连接时长、拖延和收发字节过滤；按八个指标排序，支持 25/50/100 条分页，详情继承条件。
- **构建与更新提示**：设置页显示正式版本的递增构建号、提交和时间。更新检查可发现 2.5.0 的同版本新构建；自编译与缺失信息会分别标明，不按更新时间猜测版本。
- **兼容与升级**：沿用原编排项目名、两个卷和管理员配置；SQLite 仍为结构版本 4。没有新增容器权限或运行环境变量。从 2.4.x 升级无需数据库迁移。
- **数据口径**：持续时间和流量归属到连接开始日期，认证按事件时间统计。留存数据未覆盖对比起始日时不显示百分比。连接记录与认证尝试包含敏感内容，请限制管理页访问并遮挡截图。

<details>
<summary>历史版本更新说明（2.0.0–2.4.4）</summary>

<a id="release-2-4-4"></a>

## 2.4.4 更新说明

2026-12-26 首发 · 2026-12-28 同版本重新发布

- **界面**：宽屏六列指标和八张独立滚动榜单；移动端紧凑显示。趋势图刷新时保留选中日期和键盘焦点。
- **敏感信息**：认证榜显示尝试的用户名与密码。分享屏幕或截屏前遮挡内容，使用完毕后退出登录。
- **兼容性**：不改变 SSH 行为、统计口径、数据库结构或编排参数。

<a id="release-2-4-3"></a>

## 2.4.3 更新说明

2026-12-26

- **控制台布局** 概览卡片按屏宽自动分列，空趋势图显示简短提示。管理设置使用桌面双栏、手机单栏，点击“查看参数”可展开完整策略，紧急保护和清理数据库位于底部。
- **自动更新** 可关闭或选择 5、10、30、60、300 秒，默认 10 秒。翻页和提交筛选优先于旧请求，编辑筛选条件时暂停自动更新。
- **管理设置** 各模块独立加载，不再为读取策略查询完整概览。新增数据库占用、清理阈值、保留期限和本次运行的容量清理计数。
- **清理进度** 短暂断网后自动重查状态，显示任务完成时间，不重复提交清库操作。
- **部署诊断** 汇总可修正的配置错误并提供中英双语指引，服务就绪后自动刷新。数据库结构、默认保留策略和现有卷保持不变。

<a id="release-2-4-2"></a>

## 2.4.2 更新说明

2026-12-14

- **管理登录** 按可信代理解析出的来源 IP 分别限流。记录满时优先回收过期或失败次数较少的条目。达到限制时，服务返回实际剩余等待秒数。
- **HTTPS 会话** 开启安全 Cookie 后，根路径使用 `__Host-` 前缀，子路径使用 `__Secure-` 前缀，保留原有访问范围。
- **连接记录** 筛选和详情将用户名标为“客户端声明用户名”。客户端可以声明用户名而未提交凭据，用户名榜单仍按认证尝试统计。
- **配置与存储** 配置文件中的 `ServerVersion` 和 `HostKeyDirectory` 支持用双引号保留 `#`。SQLite 检查点遇忙时，后台会重试。
- **精简镜像** 运行镜像合并为两个文件层。`/licenses/` 内的许可文件使用 gzip 无损压缩，源码包保留原文。

## 2.4.1 更新说明

2026-12-14

- **厚壳蜗牛图标** 将金色终端移到左上，诱饵杆固定在壳顶，右侧触角与终端分开。登录页、管理页和部署配置提示页随明暗主题切换图标。
- **小尺寸显示** 加粗浏览器图标中的壳纹、诱饵杆和终端符号，简化细节。ICO 包含 16 至 256 像素的八种尺寸。
- **主页演示** 中英文 README 使用白底 Logo，点击可查看 1024 像素方图。管理页面演示同步更新至 2.4.1。

## 2.4.0 更新说明

2026-12-10

- **管理员配置规则**：`WZXJDSSH_ADMIN_PASSWORD` 改为必填，至少 8 个字符且不得含空白；`WZXJDSSH_ADMIN_USERNAME` 不得含空白，留空仍使用 `admin`。
- **部署配置提示页**：配置不合格时保持容器运行，暂停 SSH 和数据库初始化，在原管理入口显示项目风格的中英双语修正提示；启动时及此后每分钟输出双语错误，暂停状态使用红色标识。
- **登录页与图标**：统一使用厚壳诱饵蜗牛图标，覆盖登录页、管理页、配置提示页和浏览器图标；登录页采用左图标、右标题与说明的布局，登录框下方居中显示当前版本。
- **登录空白处理**：点击登录或按回车提交时，删除用户名与密码中的全部空白字符；输入过程中保留原样。
- **运行镜像精简**：镜像构建仅引入运行必需的源码和资源，清理废弃样式，继续采用非 root 的 scratch 运行层；Linux amd64 镜像约 21.6 MiB，离线压缩包约 6.4 MiB。
- **文档与页面演示**：中英文 README 在主页展示新版管理页面，补充登录布局、配置规则与同版本重新拉取镜像的说明，历史更新仅保留文字。

## 2.3.1 更新说明

2026-11-09

- **来访者 IP 与 ASN**：页头显示 IPv4/IPv6、归属、ASN 和组织；浏览器接口与可信反代或直连来源交叉比较，地址一致时隐藏提示，不一致时并列显示，失败时保留单路结果。
- **管理页面样式**：采用紧凑的中性明暗主题；连接状态、来源和认证内容使用主题色区分，桌面和手机保留原有功能与统计分组。
- **归属库下载与演示**：GeoCN 优先从 ljxi/GeoCN 下载，失败后使用 PBH-BTN 备用地址；中英文首页增加使用示例数据的管理页面截图。

## 2.3.0 更新说明

2026-11-07

- **收发流量统计**：总览增加总发送与总接收，合计当前保留记录及在线连接；较大的一方分别显示红色或绿色粗下划线，删除和清库同步扣减。
- **交互趋势图**：支持鼠标悬停、触屏和键盘选择，显示 UTC 日期、连接与认证次数；刷新和窗口变化后保留所选日期。
- **许可调整**：项目许可证由 MIT 改为 GNU AGPLv3（`AGPL-3.0-only`），同步许可证正文、文档和镜像标签，第三方许可保持原样。

## 2.2.0 更新说明

2026-11-06

- **SQLite 写入与查询**：统计在事务内同步维护，写入使用有界队列与批量提交，查询使用只读连接及覆盖索引；容量和保留期清理改为短批次，减少重复回收和写入拥塞。
- **数据库故障处理**：数据库结构升至版本 4；启动时检查已有库及初始化标记，发现丢失、截断或损坏时保留文件并拒绝启动，运行中的永久存储故障停止服务。
- **SSH 横幅热修改**：管理设置展示当前横幅，输入管理员密码后可立即修改；只影响新连接，重启或配置重载后恢复编排与配置文件的取值。
- **默认标识与容器运行**：默认标识改为 `SSH-2.0-OpenSSH_10.6p1`；SQLite 临时文件使用既有 records 卷，健康检查启动宽限调整为 5 分钟。
- **升级要求**：升级前停止服务并备份完整 records 卷；旧版本程序不能直接打开版本 4 数据库，回滚需同时恢复对应数据库备份。

## 2.1.1 更新说明

2026-11-05

- **中英文界面**：登录页和后台支持中英文切换，首次按浏览器首选语言选择，手动偏好保存在浏览器；原始认证内容保持原样。
- **主题与文档**：明暗切换采用柔和过渡并尊重减少动态效果设置；新增英文 README、双向语言入口及项目名称说明。

## 2.1.0 更新说明

2026-11-02

- **正式版本提示**：登录后自动检查 GitHub 最新正式版本，管理设置提供手动检查；较新版本在页头显示红底白字 `new`，点击跳转最新发布页。
- **版本检查策略**：使用语义化版本比较、8 秒超时、ETag 与缓存；失败保留上次结果并显示原因，不延长管理员闲置会话。

## 2.0.6 更新说明

2026-11-02

- **仿真 SSH 响应核验**：仿真认证成功后立即请求 SSH 回复，即使客户端未打开通道也检查；按配置继续心跳，FIN/RST 正常释放。
- **已确认时长**：详情、实时榜单和累计指标区分已确认仿真在线时长与待核验尾段；只由有效 SSH 回复推进，历史记录不补算。
- **等待总上限**：每条连接仅保留一个待回复请求，扣除主动延迟的同时限制整体等待，避免持续延迟导致无响应连接无法回收。

## 2.0.5 更新说明

2026-10-31

- **本地 IP 归属**：合并 City、ASN 与 GeoCN 查询，支持 IPv4/IPv6、行政区划、运营商和网络类型，提供有限缓存、后台下载及更新。
- **管理与统计**：增加客户端标识 TOP 10、数据库清理及三库状态；清库需管理员密码确认，保留管理设置、主机密钥和 IP 库。
- **无凭据探针**：默认 20 秒内未提交有效认证内容的连接单独回收，不标记来源 IP，也不影响同 IP 的其他连接。
- **连接时长口径**：单 IP 最长榜按最长单次连接持续时间排名，与详情保持一致，并单独显示累计实际拖延。

## 2.0.4 更新说明

2026-10-30

- **紧急保护**：管理设置可释放全部 TCP 连接并暂停新 SSH 接入 60 秒，保留管理网页，不需要额外权限或防火墙规则。
- **连接与会话记录**：修正认证后收发和时长统计，记录有限的会话阶段事件，并区分普通认证中断与冷却重连认证中断。
- **自适应慢速策略**：连续单次密码拒绝后退出可触发客户端冷却；认证中断采集实际等待并调整后续基准，学习仅保留内存且不延长标签到期。
- **随机等待与榜单**：普通认证、慢速横幅和并发慢速响应加入独立扰动，默认 ±10%；实时与历史榜单分组，同行按内容等高，TOP 10 直接显示。

## 2.0.3 更新说明

2026-10-30

- **慢速阶段不限时**：慢速横幅、延迟认证和仿真会话不再因固定总寿命退出；握手、真实客户端空闲、写入及停止仍按各自条件处理。
- **容量按需回收**：仅在新合格连接到达且容量已满时回收保持最久的慢速连接；单 IP 满载只回收同 IP，不产生认证超时冷却标记。
- **冷却与计时**：并发策略按最后连接断开后的闲置时间冷却；修正浏览器与服务器时钟偏差，持续时间统一由服务器计算。
- **管理页布局与参数**：趋势移至统计卡片下方，修复长内容与调整窗口后的布局；接入速率默认调整为每 IP 每分钟 2048 次。

## 2.0.2 更新说明

2026-10-30

- **可配置管理员**：新增 `WZXJDSSH_ADMIN_USERNAME`，未填写或留空时使用 `admin`，同步 host 网络编排示例。
- **连接排行与分页**：增加密码和单 IP 拖延排行；连接主表按 IP 汇总，可展开来源端口及详情，并提供最新页和最旧页跳转。
- **并发策略与认证次数**：同 IP 重叠连接优先使用慢速策略，避免误写认证冷却；默认单连接认证次数改为不限，可通过编排限制。
- **数据库容量**：新增 `WZXJDSSH_DATABASE_MAX_MB`，按主库、WAL 和 SHM 合计容量清理最旧历史，默认不启用容量限制。

## 2.0.1 更新说明

2026-10-29

- **隔离仿真会话**：冷却标记匹配后由认证成功立即关闭改为持续模拟网络迟滞；每连接仅保留一个虚拟会话，丢弃输入并拒绝 SFTP 与转发。
- **拖延与登录体验**：仿真阶段等待计入拖延统计；登录提交时去除用户名与密码首尾空白，输入过程不改变内容。

## 2.0.0 更新说明

2026-10-29

- **Web 管理与持久化**：新增 SQLite 连接及认证记录，默认保留 90 天；管理页面提供统计、趋势、排行、筛选和认证详情，并支持路径前缀。
- **管理员会话**：编排设置管理员密码，提供登录限速、退出和可配置闲置时限；自动刷新不延长会话，支持明暗主题与手机布局。
- **实时慢速策略**：展示拖延中 IP、连接和实时排行；认证等待中断按 IP 与客户端标识标记冷却，并记录连接状态和原因。
- **部署升级**：引入独立 records 卷并保留原 hostkeys 卷；自本版开始提供 GHCR 镜像和 GitHub Release 离线镜像。

</details>

---

<a id="section-1"></a>
<a id="preview"></a>

## 界面预览

<p align="center">
  <img src="docs/images/admin-console-2.5.0.png" alt="统计概览：近 7 天环比、趋势图与八张榜单" width="100%" />
  <img src="docs/images/records-2.5.0.png" alt="连接记录：高级筛选与按 IP 汇总" width="100%" />
</p>

2.5.0 统计概览和连接记录。截图使用模拟数据，`new` 为更新提示演示。分享真实页面前请遮挡地址和认证内容。

<a id="section-2"></a>
<a id="deployment"></a>

## 1. 获取 Docker 镜像（推荐）

正式镜像适用于 **Linux amd64**，无需在宿主机安装 Go 或外部数据库。在 1Panel 的镜像管理中填写以下地址，建议固定版本。

```text
ghcr.io/ettijbaqaee/wzxjdssh:2.5.0
```

也提供 `ghcr.io/ettijbaqaee/wzxjdssh:latest`。固定版本便于核对与回退。无法访问 GHCR 时请用[离线镜像](#section-10)。

<a id="section-3"></a>
<a id="compose"></a>

## 2. 完整编排文件

可直接使用 [compose.release.yaml](compose.release.yaml)。下面与发布附件一致，管理员密码单独在环境参数区设置。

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

## 3. 环境变量怎么写

首次部署至少填写 `WZXJDSSH_ADMIN_PASSWORD`，使用不少于 8 个字符且不含空白的唯一强密码。用户名默认 `admin`。下例只展示非敏感项，密码请在面板内另填，勿提交到仓库。

```dotenv
WZXJDSSH_PORT=2222
WZXJDSSH_WEB_BIND=127.0.0.1
WZXJDSSH_WEB_PORT=2223
WZXJDSSH_RETENTION_DAYS=90
WZXJDSSH_DATABASE_MAX_MB=0
```

完整示例：[.env.example](.env.example) · [编排与参数说明](COMPOSE.zh-CN.md)。容量设为 `0` 只按天数清理；设为 `1024` 表示数据库清理阈值为 1 GiB，不是硬配额。

<details>
<summary>展开常用参数、默认值和配置优先级</summary>

| 参数 | 默认值 | 作用 |
| --- | --- | --- |
| `WZXJDSSH_PORT` | `2222` | 宿主机入口端口；容器内部仍监听 2222 |
| `WZXJDSSH_SERVER_VERSION` | `SSH-2.0-OpenSSH_10.6p1` | 对外发送的 SSH 版本标识，配套编排在未设置或留空时使用此值 |
| `WZXJDSSH_WEB_PORT` | `2223` | Web UI 宿主机端口 |
| `WZXJDSSH_WEB_BIND` | `127.0.0.1` | Web 绑定地址；远程管理建议通过 HTTPS 反代 |
| `WZXJDSSH_ADMIN_USERNAME` | `admin` | 管理员用户名，不允许空白字符；未填写或留空时使用 admin |
| `WZXJDSSH_ADMIN_PASSWORD` | 必填 | 管理员密码，至少 8 个字符且不含空白字符 |
| `WZXJDSSH_WEB_BASE_PATH` | 空，使用 `/` | 路径前缀，例如 `/sshpanel` |
| `WZXJDSSH_WEB_SECURE_COOKIE` | `false` | 通过 HTTPS 访问时设置 `true` |
| `WZXJDSSH_VISITOR_IP_URL` | `/get-my-ip` | 来访者 IP 接口路径或完整 HTTP(S) URL；独立于管理页面路径，修改时同步调整 Nginx，见[配置示例](COMPOSE.zh-CN.md#修改来访者-ip-接口路径) |
| `WZXJDSSH_TRUSTED_PROXIES` | `127.0.0.1/32,::1/128` | 管理登录限流和来访者 IP 识别共用的可信反代 IP/CIDR；`none` 忽略转发头 |
| `WZXJDSSH_RETENTION_DAYS` | `90` | 历史记录保留天数，范围 1–36500 |
| `WZXJDSSH_DATABASE_MAX_MB` | `0`，不启用 | 数据库主文件、WAL、SHM 合计容量，单位 MiB；`1024` 为 1 GiB |
| `WZXJDSSH_MAX_AUTH_TRIES` | `0` | 单连接认证次数上限；0 不限次数，范围 0–1000000 |
| `WZXJDSSH_CONNECTIONS_PER_MINUTE` | `2048` | 每 IP 令牌桶每分钟补充速率及突发容量，0–1000000；0 关闭限制 |
| `WZXJDSSH_MAX_CLIENTS` | `4096` | 总连接上限，1–2147483647 |
| `WZXJDSSH_MAX_CLIENTS_PER_IP` | `64` | 每 IP 并发，0–100000；0 关闭限制 |
| `WZXJDSSH_MAX_PENDING_HANDSHAKES` | `128` | 同时握手上限，1–100000 |
| `WZXJDSSH_DELAY_MS` | `10000` | 每次主动拖延，1–86400000 毫秒 |
| `WZXJDSSH_DELAY_JITTER_PERCENT` | `10` | 普通认证、横幅、并发慢速响应的随机扰动，0–50% |
| `WZXJDSSH_PARALLEL_WINDOW_MS` | `60000` | 同 IP 重叠连接判定窗口，1–3600000 毫秒 |
| `WZXJDSSH_PARALLEL_CONNECTIONS` | `2` | 触发并发慢速策略的重叠连接数，2–100000 |
| `WZXJDSSH_PROBE_FAILURE_THRESHOLD` | `3` | 旧版 IP 探针兼容参数，1–100000；新无凭据规则不累计此计数 |
| `WZXJDSSH_PROBE_COOLDOWN_MS` | `900000` | 旧版 IP 探针冷却参数，1–86400000 毫秒；新规则不创建此冷却 |
| `WZXJDSSH_SINGLE_AUTH_RETRY_THRESHOLD` | `3` | 连续单次密码拒绝后退出的阈值；0 禁用，范围 0–100000 |
| `WZXJDSSH_SINGLE_AUTH_RETRY_WINDOW_MS` | `900000` | 连续计数窗口，1–86400000 毫秒；按 IP 和完整 SSH 标识区分 |
| `WZXJDSSH_SINGLE_AUTH_RETRY_COOLDOWN_MS` | `3600000` | 触发后的冷却，1–604800000 毫秒；重连不续期 |
| `WZXJDSSH_PARALLEL_COOLDOWN_MS` | `3600000` | 最后一条连接断开后闲置冷却，1–604800000 毫秒；重连重新计时 |
| `WZXJDSSH_HANDSHAKE_TIMEOUT_MS` | `20000` | 握手超时，1–3600000 毫秒 |
| `WZXJDSSH_IDLE_TIMEOUT_MS` | `120000` | 认证空闲超时，1–86400000 毫秒；主动拖延不计入 |
| `WZXJDSSH_WRITE_TIMEOUT_MS` | `5000` | 单次完整写入超时，1–60000 毫秒 |
| `WZXJDSSH_MAX_CONNECTION_TIME_MS` | `0` | 慢速阶段前寿命，0–604800000 毫秒；慢速阶段仍不限时 |
| `WZXJDSSH_MODE` | `ssh` | ssh / banner |
| `WZXJDSSH_MAX_LINE_LENGTH` | `32` | banner 模式行长，3–255 字节，含 CRLF |
| `WZXJDSSH_LOG_LEVEL` | `0` | 0 重要事件，1 连接日志，2 调试 |

</details>

<a id="section-5"></a>
<a id="onepanel"></a>

## 4. 在 1Panel 中部署

1. 新建服务时，在 **容器 → 编排** 中创建项目，粘贴上方 YAML。已有部署请直接[修改原项目](#section-11)。
2. 填写管理员密码，确认 `2222` 未占用，不要覆盖真实远程管理端口。保留 `hostkeys`、`records` 两个卷。
3. 创建后等待健康检查通过。宿主机上的默认管理地址是 `http://127.0.0.1:2223/`；远程访问请先配置 [HTTPS 反代](#section-8)。
4. 登录后在“管理设置”核对版本、构建号和存储状态，在“统计概览”确认实时指标正常更新。

<a id="section-6"></a>
<a id="statistics"></a>

## 5. 统计概览与连接筛选

- **看本周变化**：选“近 7 天 → 环比 · 上期”，例如今天 14:20 时，比较期也只统计到对应日的 14:20。同比从去年同日开始，取相同已过时长。全部模式不比较。自定义日期包含首尾，最长 366 天。
- **辨别实时与历史**：在线指标、两张实时榜和今日连接不随日期切换。默认实时每 5 秒、总量每 15 秒、历史榜每 30 秒、趋势每 60 秒刷新。用户设置更长间隔时按较长值执行，手动刷新仍可能命中有效缓存。
- **读懂趋势**：单日按小时、2–93 天按日、更长按周或多周展示。收发量和拖延是这批连接到当前的累计值，不是区间内逐秒采样。峰值按保留的连接起止区间重建，不含已删除记录。
- **找出长连接**：在“连接记录 → 高级筛选”填最短时长 `60000` 毫秒，按“最长在线时长”降序，查看至少持续 1 分钟的连接。收发合计单位为字节。先筛选再按 IP 汇总，点“查看连接”沿用条件。地区及 ASN 按当前本地库解释，最多匹配 10 万个地址。

<details>
<summary>语言、主题、控制台功能与统计口径</summary>

### 后台语言与主题

登录页和后台支持中文、英文。首次根据浏览器首选语言自动选择：中文语言使用中文，其余使用英文；点击 **English / 中文** 可手动切换并记住偏好。切换语言会刷新页面，已登录会话继续保留。

导航、统计、连接详情、管理设置、警告、版本提示、日期和数字随语言显示；用户名、密码、公钥和客户端标识等原始记录不翻译，地名及协议标识保留数据源原值。明暗模式默认跟随浏览器，手动切换采用柔和颜色渐变，不移动布局；开启“减少动态效果”时即时切换。

### 功能

- 支持密码、公钥探测、keyboard-interactive；正常连接延迟拒绝，冷却标记匹配的重连仿真登录后持续表现为网络迟滞。
- 保存 Ed25519、ECDSA P-256、RSA 3072 主机密钥，保留数据卷即可在重建后沿用。
- 通过编排环境参数修改宿主机入口端口和 SSH 版本标识。
- 支持总连接数、每 IP 并发、每 IP 速率、握手并发及多种超时限制。
- 严格配置校验；配置重载失败保留旧监听和旧配置。
- 内置 SQLite，记录连接状态、来源、时间、时长、客户端标识和认证尝试，默认保留 90 天。
- 记录用户名、密码、keyboard-interactive 回答，以及客户端提交的公钥正文和 SHA256 指纹；SSH 不传输客户端私钥，公钥探测也不证明持有对应私钥。
- 内置中英文 Web UI：统计概览、可选时段的趋势、来源/用户名/认证方式排行、连接筛选和详情。
- 页头显示来访者 IPv4/IPv6、归属地、ASN 与组织；浏览器访问者接口与可信反代或直接连接来源交叉比较，两路不一致时并列显示。接口地址和可信代理可在编排中设置，见[编排文档](COMPOSE.zh-CN.md#来访者-ip-与双路校验)。
- 统计概览显示总发送 / 总接收，合计当前保留历史与在线连接的服务端 SSH 流量；发送较多时显示红色粗下划线，接收较多时显示绿色粗下划线，相等时不显示彩色下划线。
- 趋势图支持鼠标悬停、触屏点击及键盘选择，展示 UTC 日期、实际连接数与认证次数；刷新和调整窗口后保留已选日期。
- 密码 TOP 10、单 IP 最长连接持续时间 TOP 10；最长连接持续时间与累计实际拖延分别显示。
- 连接记录按 IP 汇总，展开后保留每次连接、来源端口与认证详情；主表和展开表均支持最新一页、最旧一页。
- 可选数据库容量上限；超过后按最旧连接清理认证记录并回收 SQLite 文件空间，留空或 0 时不启用容量清理。
- Web UI 管理员密码通过编排设置，支持路径前缀及 HTTP/HTTPS 反代。
- 明暗主题默认跟随浏览器。自动更新间隔按管理路径保存在浏览器中，默认 5 秒，兼容旧版的关闭偏好。隐藏标签页和离线时暂停概览及列表刷新。
- 手机连接记录采用卡片布局；管理设置展示当前生效的拖延策略，可保存闲置退出时间（默认 60 分钟，范围 1–1440 分钟）。
- 总览显示拖延中 IP 数（去重）和连接数，提供在线连接拖延时长、单 IP 实时并发 TOP 10。拖延时长累计服务端实际延迟等待，排除握手和客户端等待时间；连接断开后移出实时榜单。
- 支持 JSON 统计、日志级别和优雅退出；认证内容保存在数据库中，不写入标准输出日志。
- 正式镜像基于 scratch，以非 root 用户运行，内置健康检查。

</details>

<a id="section-7"></a>
<a id="ports"></a>

## 6. 端口与路径

SSH 入口默认为宿主机 `2222` → 容器 `2222`，管理入口为 `127.0.0.1:2223` → 容器 `2223`。`127.0.0.1` 指运行容器的宿主机，不是远程电脑。管理路径默认 `/`，设置 `WZXJDSSH_WEB_BASE_PATH=/sshpanel` 后请访问 `/sshpanel/`。

<a id="defaults"></a>

<details>
<summary>默认配置与 SSH 标识</summary>

默认 SSH 标识为 `SSH-2.0-OpenSSH_10.6p1`，对应 [OpenSSH 10.6p2 安全修复](https://www.openssh.com/txt/release-10.6p2)前的版本，不带 Debian 后缀；仅改变对外标识，底层仍使用 Go SSH 实现。非空 `WZXJDSSH_SERVER_VERSION` 可覆盖默认标识。

管理设置在同一面板中显示当前 SSH 横幅，支持输入管理员密码后即时修改。输入框固定 `SSH-2.0-` 前缀，只填写后面的版本和备注；完整标识最多 253 字节，仅允许可打印 ASCII。修改立即用于新 SSH 连接，已建立连接不受影响。网页修改只在当前进程生效，不写入 SQLite 或修改编排；重启或重新加载配置后，仍按现有编排和配置文件的优先级读取。

### 默认配置

镜像配置路径为 `/etc/wzxjdssh/config`，模板见 [configs/wzxjdssh.conf](configs/wzxjdssh.conf)。时间单位均为毫秒。

| 配置 | 默认值 | 说明 |
| --- | --- | --- |
| `Port` | 2222 | 容器内监听端口 |
| `BindAddress` | 未指定 | 监听通配地址，可设 IP 字面量 |
| `BindFamily` | 0 | 自动选择地址族；4 为 IPv4，6 为 IPv6，双栈行为取决于系统 |
| `Mode` | ssh | ssh / banner |
| `Delay` | 10000 | 认证失败前等待，或 banner 模式行间隔，首行也等待 |
| `MaxLineLength` | 32 | 仅用于 banner 模式，范围 3–255，包含 CRLF |
| `MaxClients` | 4096 | 总接入上限，范围 1–2147483647；实际容量受系统资源限制 |
| `MaxClientsPerIP` | 64 | 每 IP 并发上限；0 关闭此限制 |
| `ConnectionsPerMinute` | 2048 | 每 IP 令牌桶补充速率及突发容量；0 关闭 |
| `MaxPendingHandshakes` | 128 | 同时进行的 SSH 握手上限 |
| `MaxAuthTries` | 0 | 单连接认证失败次数上限；0 不限次数 |
| `ParallelCooldown` | 3600000 | 同 IP 并发标记在最后连接断开后闲置冷却，重连重新计时 |
| `ProbeFailureThreshold` | 3 | 旧版 IP 探针兼容配置；新无凭据规则不累计此计数 |
| `ProbeCooldown` | 900000 | 旧版 IP 探针兼容配置；新无凭据规则不创建此冷却 |
| `ParallelWindow` | 60000 | 同 IP 首次并发判定窗口，毫秒；闲置冷却单独设置 |
| `ParallelConnections` | 2 | 窗口内重叠连接达到此数量后，对该 IP 全部连接使用慢速策略 |
| `HandshakeTimeout` | 20000 | 版本交换和密钥交换超时 |
| `IdleTimeout` | 120000 | 认证阶段客户端空闲超时；服务端主动等待不计入 |
| `WriteTimeout` | 5000 | 一次完整写入的超时 |
| `MaxConnectionTime` | 0 | 0 不限时；非零值只约束慢速阶段前的连接，不限制慢速横幅、延迟认证或仿真会话 |
| `HostKeyDirectory` | /data | 主机密钥目录，启动后不能热改 |
| `ServerVersion` | SSH-2.0-OpenSSH_10.6p1 | 当前源码配置文件中的默认 SSH 标识 |
| `LogLevel` | 0 | 0 重要事件，1 连接与认证事件，2 调试 |

配置接受空格、Tab 和 `#` 注释。需要保留 `#` 时，请用双引号包住 `ServerVersion` 或 `HostKeyDirectory` 的完整值，例如 `ServerVersion "SSH-2.0-Example #7"`。未知键、重复键、非法数值和打不开的显式配置文件均报错。非空策略环境变量覆盖配置文件，未设置或空值沿用文件；配套编排会展开为表中默认值。命令行选项覆盖相应配置与环境变量；`-v` 开启连接日志，`-vv` 开启调试日志。

**标识优先级：**非空 `WZXJDSSH_SERVER_VERSION` 环境变量覆盖配置文件中的 `ServerVersion`。配套编排始终传入该值，留空时展开为 `SSH-2.0-OpenSSH_10.6p1`。若通过挂载配置文件定制了 `ServerVersion`，应将编排参数也设置为同样的值，或移除服务 `environment` 中的这个变量。

</details>

<a id="section-8"></a>
<a id="proxy"></a>

## 7. Nginx 与 HTTPS 反代

以宿主机 Nginx、`/sshpanel/` 为例，设置 `WZXJDSSH_WEB_BASE_PATH=/sshpanel` 和 `WZXJDSSH_WEB_SECURE_COOKIE=true`。在已有 HTTPS 站点中添加下列规则，保留转发路径。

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

`WZXJDSSH_TRUSTED_PROXIES` 只填应用实际看到且可信的代理地址。容器内的 OpenResty 不能用自身回环连接另一个容器；可通过共享网络访问服务地址。`/get-my-ip` 独立于管理路径，需由代理另行提供。见[代理与访客 IP 示例](COMPOSE.zh-CN.md#来访者-ip-与双路校验)。

<a id="section-9"></a>
<a id="operations"></a>

## 8. 数据与运维

`hostkeys:/data` 保存主机密钥，`records:/var/lib/wzxjdssh` 保存 SQLite 数据库及其 WAL 文件。升级时编辑原编排、保留同一个项目名和两个数据卷；新建编排通常会生成另一组卷。自定义目录挂载需允许 UID/GID `65532:65532` 读写。

数据库保存对方实际提交的认证内容，请限制管理入口和备份的访问权限。只部署一个实例读写同一数据库目录。备份时先停止编排服务，再备份整个 `records` 卷；运行中备份应使用 SQLite Backup API，不能只复制主数据库而遗漏 WAL。

2.2.0 启动时校验已有数据库的结构和完整性；记录初始化状态的 `records.sqlite.initialized` 与数据库一起保存在 records 卷中。已有库丢失、截断或损坏时拒绝启动；运行中检测到文件丢失、替换、明显损坏或 SQLite 永久读写错误时停止 SSH 和 Web，并以非零状态退出，保留现有文件，不自动生成空库。恢复前先停止编排，保存故障目录，再恢复完整备份；首次空目录仍正常初始化。如果整个数据目录连同初始化标记一起丢失，程序无法区分首次部署。

程序启动及每小时清理过期记录。认证按提交时间过期，已结束连接按开始时间过期；仍在线的连接在结束后清理。删除记录会供 SQLite 重用空间，不保证立即缩小文件或擦除外部快照。Web 总览默认覆盖当前保留数据，日统计按 UTC，详情时间按浏览器本地时区展示。

容量清理独立于保留天数。设置 `WZXJDSSH_DATABASE_MAX_MB=1024` 后，数据库超过 1 GiB 时按最旧连接开始删除，并把容量降到约 90% 以减少反复清理。已结束连接连同认证内容一起删除；在线连接保留元数据，优先清理其旧认证内容。程序会检查点合并 WAL 并回收空闲页，写入后检查并每秒补查；写入和回收期间可能短暂超过阈值。旧数据库的空闲页如需完整 VACUUM，回收期间需要额外临时磁盘空间。此参数不限制容器日志、备份或主机密钥。

升级前没有保存的拖延时长不会用在线时长代替；历史拖延榜从新版实际记录开始累计。

Web 管理会话默认闲置 1 小时自动退出，可在“管理设置”修改为 1–1440 分钟并持久保存。自动更新不延长会话；退出或容器重启后失效。反代保留路径前缀的 Nginx 示例和升级步骤见 [编排文档](COMPOSE.zh-CN.md)。

| 接口 | 行为 |
| --- | --- |
| `SIGHUP` | 校验并重载配置；更换监听失败时保留旧配置与连接 |
| `SIGUSR1` | 输出 JSON 统计 |
| `SIGTERM` / `SIGINT` | 关闭监听、取消等待并退出 |
| `-check` | 校验配置与版本标识环境参数 |
| `-health` | Web 启用时检查就绪接口与数据库，不生成 SSH 访问记录；关闭 Web 时检查 SSH 监听 |
| `-V` | 输出程序版本 |

已接入连接保留自己的协议模式、超时和认证上限；`Delay` 与 banner 行长可动态更新。通过编排修改端口或环境变量时应重新部署容器。

<details>
<summary>工作原理、会话核验与连接策略</summary>

### 工作原理

默认 `Mode ssh`：

1. 接收 TCP 连接并发送 SSH 服务端版本标识。
2. 使用持久化主机密钥完成真实 SSHv2 密钥交换和加密传输。
3. 接受密码、公钥探测或 keyboard-interactive 认证流程，按 `Delay` 等待后拒绝认证。
4. 慢速阶段不限总持续时间；新连接到达且容量已满时，按需回收保持最久的慢速连接。

默认每次认证延迟以 **10 秒**为基准并叠加随机扰动，单连接**不限制认证次数**，慢速阶段不限总持续时间。客户端自己的超时或主动断开也会结束连接。

同一 IP 在 60 秒内出现至少两条重叠连接时，所有在线连接优先使用慢速策略，后续认证继续延迟拒绝。该 IP 的旧冷却标记会被清除，这组连接断开时不会再写入认证超时标记。并发策略优先于单客户端冷却；已经进入仿真会话的连接改为基准间隔叠加随机扰动的响应，仍不执行任何命令。

可选 `Mode banner` 在版本交换前持续、缓慢地发送随机可打印字符和 CRLF；首行同样等待 `Delay`。这种模式不完成真实 SSH 握手。

慢速横幅、SSH 延迟认证和仿真网络会话均不限总持续时间，不再因为连接超过 1 小时而退出。即使旧配置中仍有 `MaxConnectionTime 3600000`，慢速阶段也会取消该计时器。只有新的合格连接到达，且总连接数或该 IP 的并发数已满时，才按需回收保持最久的慢速连接；单 IP 满载只回收同 IP 的连接，回收后才接纳新连接。没有新连接时，达到上限本身不会清退。容量回收记录为“容量回收”，不会产生认证超时冷却标记。

客户端主动退出、网络错误、服务停止、未完成握手的超时，以及认证阶段客户端真正空闲，仍可能结束连接；服务端主动拖延不计入客户端空闲时间。自定义的非零认证次数限制也会继续生效，默认不限制次数。

冷却重连的认证等待默认从 10 秒开始，按来源 IP 和完整客户端 SSH 标识在内存中学习：首次认证中断即按本次实际等待减去一步调整量初始化重连基准；后续等待期间提前退出，基准减少 1 秒；收到认证后的请求或通道时，增加 1 秒，每连接只调整一次。基准范围为 3–15 秒，每次等待叠加约 ±10% 随机扰动，最终实际等待仍限制在 3–15 秒。并发慢速策略优先，服务停止和容量回收不会作为失败样本。学习结果不写入 SQLite，随该标签冷却到期废弃，容器重启后从初始值重新学习；标签本身仍沿用已有持久化机制。

| 参数 | 默认值 | 作用 |
| --- | --- | --- |
| `WZXJDSSH_COOLDOWN_AUTH_DELAY_MS` | `10000` | 冷却重连认证初始等待，需在最小值和最大值之间 |
| `WZXJDSSH_COOLDOWN_AUTH_DELAY_MIN_MS` | `3000` | 实际等待下限，不得小于 3000 毫秒 |
| `WZXJDSSH_COOLDOWN_AUTH_DELAY_MAX_MS` | `15000` | 实际等待上限，不超过 60000 毫秒 |
| `WZXJDSSH_COOLDOWN_AUTH_DELAY_STEP_MS` | `1000` | 每次学习调整量，1–60000 毫秒 |
| `WZXJDSSH_COOLDOWN_AUTH_JITTER_PERCENT` | `10` | 随机扰动比例，0–50；最终仍钳在上下限 |

统计概览按指标、趋势、实时连接、历史来源和认证尝试排列。榜单无需展开即可查看完整内容和详情入口。窗口最小高度随屏幕变化：桌面 340–380 像素，平板 310–350 像素，手机 260–300 像素。列表支持滚轮、拖动滑块、触摸和键盘滚动。数据刷新时尽量保留正在阅读的记录；认证尝试榜单在退出登录时清空页面内容。浏览器仅保存指标和时长的显示偏好，不保存榜单内容。

普通认证、慢速横幅及并发慢速响应每次按 `Delay` 独立随机等待。`WZXJDSSH_DELAY_JITTER_PERCENT` 默认 `10`，范围 0–50；默认 10 秒基准对应 9–11 秒。仿真网络会话保持独立随机长短响应。超时与冷却截止按原配置计算。冷却重连中断以专用状态和关闭原因记录，不续期。

单次认证重试识别：同一 IP 与完整 SSH 标识在默认 15 分钟内连续 3 次仅提交一次密码、收到拒绝后主动退出，标为“单次认证反复重试”，冷却默认 1 小时。后续重连先自适应随机等待，再进入现有隔离仿真网络会话；不执行命令，不提供系统访问。不同来源端口继续累计，多次认证、公钥探测、认证等待中断、服务停止与容量回收不计入；不符合条件的已完成认证连接打断连续计数。同 IP 并发慢速优先，重连不延长已有冷却。触发前计数仅存内存，冷却标签持久化。

仿真认证成功只表示 SSH 已接受认证，不代表已长期留住客户端。学习增加等待的条件为 shell 或 exec 请求接受后，连接继续保持至少一个 `Delay` 基础周期（默认 10 秒）；仅开通道、发送全局请求或保活不算成功。短暂会话后主动退出会减少后续认证等待，仍遵守 3 秒下限。连接详情记录认证完成时间、认证前耗时、认证后停留、通道和会话请求阶段及底层结束信息；旧记录没有阶段数据时明确显示未采集。阶段事件每连接最多 32 条，只记动作类型与时间，不复制命令或输入正文，跟随连接记录一起清理。

冷却重连若仍在认证等待中断开，将该次真实认证等待减去一步调整量作为新的等待上限，直接下调；适用于升级重启后内存学习重置和低频重连，仍不少于 3 秒，并保持随机扰动。不延长标签冷却，不持久化学习结果，握手时间不混入样本。

实时连接榜单的青色时长标注为“累计主动延迟”，只累计认证等待和主动延迟响应，包含当前延迟；等待客户端下一步、心跳间隔和单纯连接存活时间不计入。“在线”与“仿真已确认”分别显示连接持续时间及经过 SSH 响应核验的在线时长。

首页统计口径：拖延中 IP / 连接统计仍在线且已实际进入拖延流程的来源，等待客户端下一步时仍计入；旁边另列此刻处于延迟响应计时中的数量。握手未完成及探针静默不充作已拖延。认证拒绝按已返回 rejected 的认证尝试计数；接入拦截合计限流等接入拒绝与探针静默，并列出两者。累计实际拖延合计当前保留记录和全部在线连接的实测等待，包含未结束等待，按连接编号去重；并发分别累加，不等于墙上时间，不取 TOP 10 近似值。正常重启保留已结束记录，清理旧记录后其时长也随之移除；旧版未采集及异常中断丢失的等待不推算。

仿真连接使用 SSH 应用层存活检查：仿真认证成功后立即开始首次核验，此后默认每 60 秒发送一次 `keepalive@openssh.com`，有效的成功或失败回复均证明客户端 SSH 仍响应；TCP ACK 不算。一个待回复请求连续经过 3 个 30 秒响应窗口仍无回复时，关闭并释放连接，记录 `ssh_keepalive_timeout`。服务端主动制造的延迟不计入无响应窗口；每连接最多一个待确认请求，不随超时无限增加协程。会话达到时间门槛后还须确认 SSH 响应，才计入成功学习。FIN/RST 正常断线仍即时回收，持续响应的慢连接没有固定寿命上限。

可在编排配置 `WZXJDSSH_SSH_KEEPALIVE_INTERVAL_MS`（默认 `60000`）、`WZXJDSSH_SSH_KEEPALIVE_TIMEOUT_MS`（默认 `30000`）、`WZXJDSSH_SSH_KEEPALIVE_COUNT_MAX`（默认 `3`）。前两项范围 1–3600000 毫秒，最后一项 1–10。在线详情读取实时收发字节、最近收包和 SSH 响应时间；认证后经过时间包含双方等待，不能当作已证实客户端忙碌或实际拖延。

管理设置新增“释放全部连接 · 暂停 SSH 60 秒”：立即关闭本服务所有已接入 TCP 连接并取消 SSH 会话，60 秒内新 TCP 接入直接关闭，不发送 SSH 横幅、认证结果或协议断开消息；内核可能发送 FIN/RST。仅从应用层释放本服务连接，不修改防火墙，不新增容器权限，不影响 Web UI。重复点击不续期；倒计时属于当前进程，进程重启后重置。暂停期间新接入仅计数，不逐条写入 SQLite，避免刷拒绝记录。

</details>

<details>
<summary>IP 归属与数据库清理</summary>

- IP 归属使用本地 GeoLite2-City、GeoLite2-ASN、GeoCN 合并查询；补充中国行政区划、运营商及网络类型。来源列表、排行榜和连接详情直接显示，ASN 编号与组织在详情中展示。
- 默认后台下载三库，已有库每 45 天更新；缺库或下载、校验失败时每 15 分钟重试，失败继续使用旧库。管理设置中可查看状态、手动更新。历史记录使用当前本地库解释，IP 定位不代表精确住址或攻击者身份。
- 查询仅用于管理 API，不进入 SSH 处理流程。LRU 缓存默认最多 300 项，闲置 300 秒失效；IPv4、IPv6 和 IPv4 mapped IPv6 统一处理。
- “单 IP · 最长连接时长”主值使用每 IP 单次连接的最长持续时间，与连接详情一致，并提供最长连接入口；“累计实际拖延”另行显示服务端主动等待总和，两者不能混用。
- “客户端标识 TOP 10”按完整 SSH 标识统计连接次数，每条连接只计一次，不随认证重试累加；未采集到标识的不入榜。长标识完整换行显示，手机单列。
- 未提交凭据的连接按单条连接判定。默认从 TCP 接入起 20 秒内没有提交带用户名的密码、公钥或交互回答即释放；`none` 认证、只握手或仅发起交互挑战不算提交。该规则不写 IP 冷却、不累计同 IP 探针次数，也不影响同 IP 的其他连接。必要握手与认证方法协商仍会响应，判定后不发送 SSH 拒绝/断开内容，关闭 socket 时内核可能发送 FIN/RST。已提交凭据的连接继续原有拖延策略。
- 管理设置增加清库按钮：警告弹框内输入当前管理员密码确认。清空连接、认证尝试、统计与客户端标签，先释放当前连接、暂停 SSH 接入 60 秒，等待旧工作协程结束后在原库中事务删除并回收空间。保留管理设置、主机密钥、IP 库和管理员登录会话；无法撤销，操作前自行备份。

| 新参数 | 默认值 | 范围 / 作用 |
| --- | --- | --- |
| `WZXJDSSH_CREDENTIAL_TIMEOUT_MS` | `20000` | 1–3600000；单连接凭据提交期限（毫秒） |
| `WZXJDSSH_IPDB_ENABLED` | `true` | 启用本地 IP 归属查询 |
| `WZXJDSSH_IPDB_DIRECTORY` | SQLite 同目录下 `ipdb/` | 必须位于可写持久化挂载内 |
| `WZXJDSSH_IPDB_AUTO_UPDATE` | `true` | 自动更新，关闭后仍可手动更新 |
| `WZXJDSSH_IPDB_UPDATE_DAYS` | `45` | 1–365；按本地文件更新时间判断过期 |
| `WZXJDSSH_IPDB_CACHE_SIZE` | `300` | 1–10000；缓存项数上限 |
| `WZXJDSSH_IPDB_CACHE_TTL_SECONDS` | `300` | 1–86400；缓存闲置失效秒数 |
| `WZXJDSSH_IPDB_CITY_URL` / `ASN_URL` / `GEOCN_URL` | City/ASN：PBH-BTN；GeoCN：ljxi/GeoCN 优先、PBH-BTN 备用 | 分别下载三库；自定义 HTTPS raw MMDB 或 gzip URL 覆盖对应默认回退链 |

City、ASN 从 [PBH-BTN/GeoLite.mmdb](https://github.com/PBH-BTN/GeoLite.mmdb/releases) 下载，数据来自 MaxMind GeoLite2；GeoCN 优先从 [ljxi/GeoCN](https://github.com/ljxi/GeoCN/releases) 上游下载，失败后尝试 PBH-BTN raw 和 Release 备用地址。首次下载未完成时明确显示“归属数据库尚未就绪”，不阻塞 SSH；可离线将三库分别以 `GeoLite2-City.mmdb`、`GeoLite2-ASN.mmdb`、`GeoCN.mmdb` 放入 `ipdb/` 并关闭自动更新。

### 仿真响应核验

连接详情和实时榜单分别显示仿真已确认在线时长及待核验尾段。只有收到服务端心跳对应的有效 SSH 成功或失败回复，已确认时长才前进；TCP ACK、单纯收包和服务端计时不算。累计指标按连接去重，涵盖在线及保留历史；升级前的记录不补算。此指标证明 SSH 客户端仍在响应，不代表扫描器停止其他任务。原有连接持续时间和累计主动等待保持原口径。

核验仍采用每连接一个待回复请求；普通响应窗口扣除本机主动延迟，同时增加总等待上限：响应窗口 × 次数 + 2 × 最大单次主动延迟 + 写超时。持续诱发本机延迟也不能无限延长回收。首次请求和后续请求仍经过原有随机网络迟滞。配置参数与 2.0.5 兼容，更新镜像版本即可，保留数据卷。

</details>

<a id="section-10"></a>
<a id="offline"></a>

## 9. 离线镜像

从 [v2.5.0 发布页](https://github.com/EttijBaqaee/wzxjdssh/releases/tag/v2.5.0) 下载 `wzxjdssh-2.5.0-linux-amd64.tar.gz` 和 `SHA256SUMS`，比对归档的 SHA-256 后在 1Panel 导入。不要把 `-source.tar.gz` 当作镜像。只修改编排中以下两项：

```yaml
image: wzxjdssh:2.5.0
pull_policy: never
```

<a id="section-11"></a>
<a id="upgrades"></a>

## 10. 更新与数据备份

1. 保存原编排和环境设置。停服后备份整个 `hostkeys` 和 `records` 卷，保留属主和权限；运行中只复制 SQLite 主文件可能漏掉 WAL 中的数据。
2. 在 1Panel 拉取新镜像，将原编排 `image` 改为 `ghcr.io/ettijbaqaee/wzxjdssh:2.5.0`，重建容器。不要另建同名数据卷，也不要让两个实例共写同一目录。
3. 确认健康状态、原主机密钥、历史与设置，再核对版本 **2.5.0** 和构建号 **2026122801**。如需回退，停止新实例并配套恢复旧镜像和升级前备份。

本版沿用 2.4.x 的 SQLite 结构版本 4。版本检查只通知，不自动更新。[构建标记、校验清单与管理接口](docs/development-2.5.md) · [旧版升级说明](COMPOSE.zh-CN.md#密钥卷与升级)。

<details>
<summary>版本检查频率与缓存</summary>

登录管理页面后自动检查 GitHub 最新正式版本，发现较新版本时，页头版本号右侧显示红底白字的椭圆 `new`，点击在新标签页打开 [GitHub 最新发布页](https://github.com/EttijBaqaee/wzxjdssh/releases/latest)。管理设置提供“检查更新”按钮和最近检查结果。

由服务端向 GitHub 官方 API 查询，成功结果缓存 1 小时、失败后自动检查间隔 10 分钟，手动检查至少间隔 30 秒。每次最多一个请求，超时 8 秒，支持 ETag；检查失败保留上次有效结果并显示原因。只比较正式版本，草稿和预发布版不提示，自动检查不延长管理员闲置会话。无需新增编排参数，更新镜像并保留原数据卷即可。

</details>

<a id="section-12"></a>
<a id="faq"></a>

## 11. 常见问题

**首页能打开，为什么仍提示未就绪？** 配置无效时管理入口可返回 HTTP 200，带前缀的 `healthz` 和管理 API 仍返回 503。检查管理员配置、容量和保留期限，修正后在原项目重建。

**同比没有百分比？** 默认只保留 90 天，通常不足以比较去年同期。保留期限延长后，已删除的数据仍无法恢复。

**镜像标签一样，为什么还提示更新？** 同版本也可能有新构建。`pull_policy: missing` 会复用旧镜像；请主动拉取或导入更新后的离线包，再重建并核对构建号。

<a id="section-13"></a>
<a id="license"></a>

## 许可证与来源

Copyright (c) 2026 EttijBaqaee。

本项目采用 [GNU AGPLv3](LICENSE)（`AGPL-3.0-only`，仅第 3 版）。第三方依赖遵循各自许可证，见 [第三方许可声明](THIRD-PARTY-NOTICES.txt)。

<a id="section-14"></a>
<a id="privacy"></a>

## 隐私说明

本项目未内置遥测、行为分析或向作者集中回传数据的功能，不会自动向作者或第三方上传 SSH 连接记录、尝试的用户名、密码、公钥或数据库内容。管理员通过本实例的管理接口查看记录，相关数据会传送到管理员浏览器；部署者应保护管理入口及其传输安全。

连接信息和客户端提交的认证内容保存在部署者控制的本地 SQLite 数据库及持久化目录中。密码和交互回答按原始内容记录，数据库未内置加密；公钥记录不包含客户端私钥。部署者应自行控制访问权限、保留期限、备份和删除，并依法处理可能涉及的个人信息及敏感数据。清理记录不等同于安全擦除磁盘、备份或快照。

当前版本涉及的主动请求包括：

- **版本检查**：服务端访问 GitHub 官方 API 获取最新发布信息，请求头包含项目名称和当前版本，不附带连接记录或认证内容。
- **IP 归属库下载与更新**：启用相关功能时，服务端访问 GitHub 托管的默认数据库来源或部署者指定的下载地址。归属查询在本地完成，不向下载站点逐条提交被查询 IP。
- **来访者 IP 获取**：管理页面在浏览器中请求部署者配置的接口，默认同源 `/get-my-ip`；使用外域接口时，不发送本项目的管理员会话 Cookie。该接口能够看到浏览器的出口 IP 及正常 HTTP 请求信息。

上述请求的接收方仍可获知请求来源的出口 IP、时间和必要请求元数据；自定义接口、反向代理、托管平台及其他第三方服务的日志和隐私规则由各自提供者决定。管理页面使用会话 Cookie 维持登录，并在浏览器本地保存语言、主题等偏好，不用于跨站跟踪。本说明描述本仓库当前代码的默认行为，修改版或第三方部署可能有所不同。

<a id="section-15"></a>
<a id="disclaimer"></a>

## 免责声明

本项目用于 SSH 蜜罐部署、安全研究与连接行为观测。部署者应仅在自己拥有或获得明确授权的系统和网络中使用，并自行确认部署、数据收集与后续处理符合适用法律及相关协议。本项目不授予访问其他系统、使用所记录凭据或处理他人数据的额外授权。

本项目按“现状”提供。在适用法律允许的范围内，作者和贡献者不作任何明示或默示担保，包括适销性、特定用途适用性及不侵权担保，也不保证软件没有缺陷、能够抵御所有攻击或达到特定拖延效果。蜜罐不能替代系统更新、访问控制和其他安全措施。

部署者应自行评估并承担配置、运行及维护风险，包括资源耗尽、服务中断、数据丢失、认证信息泄露，以及对其他业务造成的影响。在适用法律允许的最大范围内，作者和贡献者不对因使用、修改、分发或无法使用本项目而产生的损失承担责任；依法不能排除或限制的责任不在此限。

第三方代码、数据和服务分别受其原始许可及使用条款约束，其可用性、准确性与安全性不由本项目保证。修改版、衍生项目及第三方提供的服务由其提供者自行负责，不应被表述为获得原作者认可或担保。

使用、修改、分发或通过网络提供修改版服务时，应遵守 [GNU AGPLv3](LICENSE) 的适用要求，包括保留相关声明、提供对应源代码，以及在适用情形下向远程交互用户提供获取修改版对应源代码的机会。本说明不增加许可证之外的使用限制，也不削减许可证授予的权利；许可、担保与责任条款以许可证及适用法律为准。

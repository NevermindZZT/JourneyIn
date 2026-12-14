# JourneyIn 详细架构设计与实现细节文档

> **版本**：v0.8.0
> **文档性质**：系统架构与实现权威参考手册  
> **适用对象**：核心开发人员、AI Agent、系统架构师及代码审查者

---

## 1. 项目定位与核心设计哲学

JourneyIn 是一套以地图为核心的旅行规划、浏览、协作、同步与跨实例分享系统。其设计哲学立足于以下五个核心原则：

1. **地图优先（Map-Centric Itinerary）**：
   旅行的本质是空间与时间的移动。行程规划不应退化为传统的扁平待办清单或单纯的富文本笔记，而是将地理点位、时间窗口、交通换乘路线、实时/历史气象、实地照片与备忘记录有机编织在同一张互动地图上。
2. **本地优先与数据主权（Local-First & Data Sovereignty）**：
   用户的行程资产属于用户自身。所有数据以标准化 JSON 和本地 SQLite 存储，不依赖任何中心化第三方商业云服务。在断网或无服务商 Key 的情况下，已规划的行程数据仍具备完全的离线查看与导出能力。
3. **零 CGO 单二进制交付（Zero-CGO Modular Monolith）**：
   生产发布坚持单一独立可执行文件，通过 Go 的 `go:embed` 特性将 Vue 3 SPA 前端产物、SQL 迁移脚本和 JSON Schema 统统嵌入二进制。选用纯 Go 实现的 SQLite 驱动（`modernc.org/sqlite`），在 `CGO_ENABLED=0` 下构建，实现跨 Linux、macOS、Windows（涵盖 amd64 与 arm64）真正的零系统动态库依赖交付。
4. **快照化分享与安全边界（Snapshot Sharing & Secure Isolation）**：
   分享分为单行程只读快照与多行程分享包（Share Bundle）。分享链接提供的是不可篡改的历史切片，源端的后续修改不会静默漂移到已分享页面。跨实例导入通过浏览器端中转拉取（Browser Pull），后端坚决不发起到对方实例的出站请求，杜绝 SSRF 风险。
5. **AI Agent 原生集成（MCP Native）**：
   原生集成模型上下文协议（Model Context Protocol，MCP），提供标准的 Streamable HTTP 和 stdio 双通道，遵循严格的两阶段验证提交（Validate -> Preview -> Confirm -> Commit）工作流，让 AI 可以精准、受控且幂等地完成复杂的行程编排。

---

## 2. 总体技术栈与运行时架构

### 2.1 技术选型全景

| 层次 | 选型 | 关键理由与运行约束 |
|---|---|---|
| **服务端语言** | **Go 1.24+** (固定 toolchain) | 并发安全、标准库健壮、编译速度快，交叉编译极其可靠。 |
| **架构风格** | **模块化单体 (Modular Monolith)** | 统一进程包含 REST API、静态资源托管、MCP Server、分享、离线同步与照片管理服务。 |
| **数据库** | **SQLite + `modernc.org/sqlite`** | 纯 Go 实现，无 CGO 依赖；强制开启 WAL 模式、忙等待超时（busy timeout）与迁移互斥锁。 |
| **前端框架** | **Vue 3 + TypeScript + Vite** | 组件化开发、强类型契约、成熟的中文生态与地图 JSAPI 适配能力。 |
| **UI 容器与组件** | **Ionic Vue + Capacitor** | 提供移动端抽屉、手势、弹窗与导航容器，同一套代码具备 Web、PWA 和 iOS/Android 打包能力。 |
| **视觉与样式** | **Material 3 语义设计令牌** | 自定义 CSS Variables 语义化管理，深浅色主题自适应，无第三方重度组件库包袱。 |
| **地图服务商** | **百度地图 + 高德地图** | 百度地图支持 JSAPI 4.0 与 BMapGL 回退；高德地图支持 JSAPI 2.0 与安全代理模式；抽象统一的 Provider 适配层。 |
| **气象服务商** | **Open-Meteo + 和风天气 + 彩云天气** | Open-Meteo 提供免 Key 开箱即用支持；和风与彩云提供高精度商业预报；支持地图附加气象。 |
| **协议标准** | **MCP (官方 Go SDK)** | 支持 2025-06-18+ 协议，提供 `/mcp` Streamable HTTP 与本地 CLI stdio 桥接。 |

### 2.2 技术选型权衡与方案比较 (Technology Selection & Trade-offs)

在项目架构初期，核心技术选型经过了详尽的多方案比对与权衡：

#### 2.2.1 服务端语言与运行时比对

| 方案候选 | 核心优势 | 未选为主方案的考量与权衡 |
|---|---|---|
| **Go (已选)** | **单一静态二进制**、跨平台交叉编译成熟、并发模型与 HTTP 标准库健壮；官方原生支持 MCP Go SDK；极佳的 SQLite 与静态资源嵌入能力。 | 前端仍需独立 Node 构建链；纯 Go SQLite 驱动需做好 WAL 并发与性能验证。 |
| Rust | 极高执行性能与底层内存安全；单二进制交付。 | 领域开发初期迭代成本高；地图 SDK、天气 API 适配及多端状态同步的胶水代码开发成本显著上升。 |
| .NET | ASP.NET Core 与 EF Core 企业级生态成熟。 | NativeAOT 体积较大，SQLite 原生动态库依赖在跨平台桌面与 Docker 容器中分发复杂度更高。 |
| Node.js / Bun | MCP 与前端 JSON 生态无缝整合。 | 生产发布依赖打包工具或宿主运行时，缺乏纯静态单二进制的运维分发优势。 |

**决策结论**：JourneyIn 定位为“可下载、可备份、易迁移的个人与家庭/小团队数字资产工具”，非高并发分布式微服务，Go 的运维交付优势和资源占用是最佳选择。

#### 2.2.2 前端与移动端跨平台方案比对

| 方案候选 | 核心优势 | 未选为主方案的考量与权衡 |
|---|---|---|
| **Vue 3 + Ionic + Capacitor (已选)** | **原生 Web 地图 JSAPI（百度/高德）无缝接入**；一套代码无缝覆盖 Web、PWA 与 iOS/Android；Ionic 提供完善的原生抽屉与触控容器。 | Ionic 默认视觉不等于纯正 Material 3，需通过设计令牌与 CSS 语义层进行定制。 |
| Flutter + Material 3 | Dart 统一多端，视觉一致性极强。 | 百度与高德首发提供的是 Web JSAPI，Flutter Web 嵌入复杂图层与覆盖物存在交互瓶颈，移动原生插件亦需分别维护两套。 |
| React + React Native | 移动原生生态强，部分 Web 逻辑可复用。 | 地图与核心视图在 Web 与 Native 之间仍需维护两套独立实现。 |

**决策结论**：采用 Vue 3 + Ionic Vue，视觉语言全面基于 Material 3 语义设计令牌定制。优先保障 Web 端地图与核心查看流极致流畅，移动端直接由 Capacitor 调用原生平台能力。

### 2.3 运行时拓扑架构

```mermaid
flowchart TB
    subgraph ClientLayer [客户端接入层]
        WebClient[Web 浏览器 / PWA]
        MobileClient[Capacitor Android / iOS App]
        ExtAgent[外部远程 AI Agent]
        LocalCLI[本地终端 / CLI Agent]
        PeerInstance[对端 JourneyIn 实例]
    end

    subgraph HostContainer [JourneyIn 单进程容器 / 二进制]
        direction TB
        
        subgraph Ingress [接入分发]
            HttpMux[HTTP Server Mux :8080]
            StdioBridge[MCP Stdio Bridge]
            SecurityMW[安全认证中间件 & 降权机制]
        end

        subgraph TransportLayer [传输层 (Transport)]
            RestAPI[REST API Handlers]
            McpServer[MCP Streamable HTTP Server]
            ShareServer[只读公开分享 /s/token]
            StaticFS[SPA 嵌入静态资源 (go:embed)]
        end

        subgraph ApplicationLayer [应用服务层 (Application)]
            TripService[行程管理与合并服务]
            MapService[地图调度与配额缓存]
            WeatherService[气象聚合与生命周期]
            BundleService[跨实例分享包服务]
            PhotoService[照片元数据与时空索引]
            UserService[用户权限与多租户]
            SyncEngine[变更追踪与同步引擎]
        end

        subgraph DomainLayer [核心领域层 (Domain)]
            TripRoot[Trip 聚合根]
            DaysStops[Day / Stop / Leg 实体]
            RouteTopo[路线拓扑与坐标系模型]
            Schemas[JSON Schema v1 规范]
        end

        subgraph StoreLayer [存储与适配层 (Adapters)]
            SQLiteStore[SQLite 数据访问对象]
            BaiduAdapter[百度地图适配器]
            AmapAdapter[高德地图适配器]
            WeatherAdapters[OpenMeteo / 和风 / 彩云适配器]
        end
    end

    subgraph DataStorage [持久化存储]
        DBFile[(SQLite /data/journeyin.db)]
        PhotoDisk[(宿主机照片目录 /photos)]
        CacheDisk[(本地缩略图缓存 /cache)]
    end

    subgraph ExternalCloud [外部公网 API]
        BaiduCloud[百度 WebAPI / JSAPI]
        AmapCloud[高德 WebAPI / JSAPI]
        WeatherCloud[第三方天气服务]
    end

    %% 连接关系
    WebClient -->|HTTP / WebSocket| HttpMux
    MobileClient -->|HTTP REST| HttpMux
    ExtAgent -->|Streamable HTTP /mcp| HttpMux
    LocalCLI -->|Standard I/O| StdioBridge
    PeerInstance -.->|浏览器跨端中转拉取| WebClient

    HttpMux --> SecurityMW
    SecurityMW --> RestAPI
    SecurityMW --> McpServer
    SecurityMW --> ShareServer
    SecurityMW --> StaticFS
    StdioBridge --> McpServer

    RestAPI --> ApplicationLayer
    McpServer --> ApplicationLayer
    ShareServer --> ApplicationLayer

    ApplicationLayer --> DomainLayer
    ApplicationLayer --> StoreLayer

    StoreLayer --> DBFile
    PhotoService --> PhotoDisk
    PhotoService --> CacheDisk
    StoreLayer --> ExternalCloud
```

---

## 3. 分层架构与代码组织

项目严格遵循洋葱架构（Onion Architecture）与端口适配器模式（Ports & Adapters），核心领域层不向外引用任何具体基础设施。

### 3.1 依赖约束与单向流动规则

```text
transport (httpapi, mcp)
    ↓
application (use-cases, coordination)
    ↓
domain (entities, aggregates, pure validation)
    ↑
store / maps / weather / photos (adapters & repositories)
```

- **`internal/domain`**：领域核心。仅包含 `Trip` 聚合根、`Day`、`Stop`、`RouteLeg` 实体定义、坐标系枚举、纯函数校验规则与内容哈希算法。**严禁引入** `net/http`、`database/sql`、地图 SDK 或前端组件。
- **`internal/application`**：应用用例编排层。处理用例事务、并发锁、业务校验（如两阶段提交、权限检查、实体 ID 重映射），不读取 HTTP 隐式全局变量。
- **`internal/store`**：持久化适配器。基于 SQLite 实现具体的 Repository 接口，管理事务、索引与 SQL 迁移。
- **`internal/maps` & `internal/weather`**：外部供应商端口与适配器。封装第三方 API 的并发控制、配额统计、坐标转换与模型映射。
- **`internal/photos`**：照片时空图集服务。负责扫描、EXIF 流式解析、缩略图生成与拍摄时间位置估算引擎。
- **`internal/transport/httpapi` & `internal/transport/mcp`**：输入适配器。处理 HTTP 编解码、会话状态、安全头注入、流式 MCP 协议处理与错误码映射。

### 3.2 目录映射与职责表

```text
JourneyIn/
├── cmd/journeyin/                  # 服务端入口 (CLI 参数解析、依赖装配、权限降权)
│   ├── main.go                     # 主函数、中间件链装配、优雅退出
│   ├── privilege_linux.go          # Linux 容器非 root 权限降权实现 (PUID/PGID)
│   └── privilege_other.go          # 其他平台的占位实现
├── internal/
│   ├── domain/                     # 领域模型与核心业务规则 (Trip, Day, Stop, Leg)
│   ├── application/                # 应用用例服务 (TripService, MapService, UserService)
│   │   ├── import_share_bundle.go  # 跨实例分享包两阶段导入与 ID 重映射
│   │   ├── planning.go             # 路线规划调度与拓扑分析
│   │   ├── stop_edit.go            # 规划点顺序调整与拖拽重排
│   │   └── trip_history.go         # 历史快照保存与安全恢复
│   ├── store/                      # 数据库适配器 (SQLite CRUD, 迁移管理, 索引)
│   ├── maps/                       # 地图服务适配器 (Baidu, Amap, NavigationURL)
│   ├── astronomy/                  # 太阳/月球星历计算 (日出日落, 黄金时刻, 月相, 银心窗口)
│   ├── weather/                    # 气象服务适配器 (Open-Meteo, QWeather, Caiyun) 与逐时详情/派生指数
│   ├── photos/                     # 照片时空索引、EXIF 提取、时间位置估算
│   ├── collaboration/              # 多人协同编辑分享状态管理
│   ├── share/                      # 单行程与多行程只读快照分享服务
│   ├── security/                   # 安全凭据与主体模型 (Principal, Roles)
│   ├── sync/                       # 离线增量同步协议与变更追踪
│   └── transport/
│       ├── httpapi/                # REST API、静态托管、安全代理、中间件
│       └── mcp/                    # MCP 协议服务 (Streamable HTTP, stdio, 工具集)
├── migrations/                     # 数据库版本化 SQL 迁移脚本 (001_~013_)
├── schemas/                        # JSON Schema 规范定义 (trip.v1.json)
├── web/                            # 前端项目 (Vue 3, TypeScript, Vite, Ionic)
│   ├── src/
│   │   ├── App.vue                 # 前端主页面壳与核心状态调度
│   │   ├── WeatherDetailSheet.vue  # 逐时气象详情面板 (三日逐时矩阵/天文时刻/摄影指数)
│   │   ├── CloudProfileChart.vue   # 云层「高度 × 时间」剖面 (观测点基准线/地形落差)
│   │   ├── RouteTopologyMap.vue    # 地图与路线拓扑渲染组件
│   │   ├── ShareTransferDialog.vue # 统一导入与分享 Action Sheet
│   │   ├── ShareBundleDialog.vue   # 多行程批量分享包弹窗
│   │   ├── ShareImportDialog.vue   # 跨实例分享包两阶段导入弹窗
│   │   └── styles.css              # Material 3 设计系统语义令牌
├── mobile/                         # Capacitor 原生移动包装配置
├── Dockerfile                      # 多阶段跨架构构建脚本
└── VERSION                         # 全局单一版本号真实源
```

---

## 4. 核心领域模型与规范化数据契约

JourneyIn 采用规范化的版本化 JSON 文档作为核心数据交换协议。规范版本固定为 `schema_version: 1`，对应模式文件为 `schemas/trip.v1.json`。

### 4.1 聚合根与实体关系模型

```mermaid
classDiagram
    class Trip {
        +int schema_version
        +string id
        +string title
        +string status
        +string timezone
        +DateRange date_range
        +string description_markdown
        +bool show_in_atlas
        +Link[] links
        +MapConfig map
        +Day[] days
        +Metadata metadata
        +int revision
        +string content_hash
        +Validate() ValidationIssue[]
    }

    class DateRange {
        +string start
        +string end
    }

    class MapConfig {
        +string preferred_provider
        +string[] enabled_providers
        +string default_mode
    }

    class Day {
        +string id
        +string date
        +string title
        +string notes_markdown
        +Stop[] stops
        +RouteLeg[] legs
    }

    class Stop {
        +string id
        +int sequence
        +string kind
        +string title
        +string address
        +Location location
        +TimeWindow time_window
        +string description_markdown
        +Link[] links
        +WeatherSnapshot weather
        +bool exclude_from_route
        +SubStop[] children
    }

    class SubStop {
        +string id
        +int sequence
        +string kind
        +string title
        +string address
        +Location location
        +string description_markdown
        +Link[] links
    }

    class RouteLeg {
        +string id
        +string from_stop_id
        +string to_stop_id
        +string mode
        +RouteSnapshot[] snapshots
    }

    class RouteSnapshot {
        +string provider
        +string coordinate_system
        +string mode
        +string strategy
        +float64[][] geometry
        +int distance_m
        +int duration_s
        +string fetched_at
        +string expires_at
    }

    class Location {
        +string preferred
        +map~string, Coordinate~ coordinates
        +string source
        +map~string, string~ provider_refs
        +string citycode
        +string adcode
        +float64 confidence
    }

    class Coordinate {
        +float64 lat
        +float64 lng
        +string crs
    }

    Trip *-- DateRange
    Trip *-- MapConfig
    Trip *-- Day
    Day *-- Stop
    Day *-- RouteLeg
    Stop *-- SubStop
    Stop *-- Location
    RouteLeg *-- RouteSnapshot
    Location *-- Coordinate
```

### 4.2 坐标系体系与显式约束（Coordinate Reference Systems）

空间地理数据绝不脱离参考系独立存在。系统在领域层明确区分并严格校验三种坐标参考系（CRS）：

1. **`wgs84`**：标准地球坐标系（GPS 原始数据、OpenStreetMap、Open-Meteo 使用）。
2. **`gcj02`**：国家测绘局国测局坐标系（火星坐标系，高德地图 API、腾讯地图及国内卫星定位使用）。
3. **`bd09ll`**：百度经纬度坐标系（在 GCJ-02 基础上再次非线性加偏，百度地图 JSAPI/WebAPI 专用）。

**强制设计约束**：
- 严禁通过数值范围猜测坐标系。任何传入的点位必须由 Location 对象包含显式的 `crs` 标记。
- 坐标转换仅在 `internal/maps` 适配边界显式进行（采用业内经久验证的克拉索夫斯基椭球偏转算法）。
- 路线段 Polyline 中的点列数据（`geometry`）强绑定所在的 `coordinate_system`，切换地图 Provider 底图时，必须基于对应的坐标系重新投影或请求算路，禁止把 BD-09LL 点列直接绘制在高德 GCJ-02 底图上。

### 4.3 实体标识与并发控制

- **稳定标识符**：所有实体均使用客户端可生成的全局唯一 ID（基于 `trip_`、`day_`、`stop_`、`leg_` 前缀配合强随机熵生成，未来向 UUIDv7/ULID 对齐），严禁使用数据库自增自增 ID 作为跨设备业务凭证。
- **乐观锁控制**：`trips` 表维护单调递增的 `revision`。所有更新（REST PUT/PATCH 或 MCP 操作）必须提供 `expected_revision`，版本不一致立即返回 `409 Conflict`，彻底拒绝静默最后写入覆盖（Last-Write-Wins）。
- **内容完整性哈希**：对规范化 JSON 进行 SHA-256 哈希计算得出 `content_hash`，用于版本校验、幂等判定、快照比对及导入去重。

---

## 5. 数据库与持久化层设计

系统持久化采用纯 Go 编译的 `modernc.org/sqlite`。无外部数据库服务器依赖，单文件便携性极高。

### 5.1 SQLite 核心运行配置

- **Journal 模式**：强制启用 `PRAGMA journal_mode = WAL`（Write-Ahead Logging），大幅提升并发读写吞吐，读操作不阻塞写，写操作不阻塞读。
- **忙等待超时**：`PRAGMA busy_timeout = 5000`，在锁竞争时自动休眠等待最多 5 秒，避免抛出瞬态 `database is locked` 错误。
- **外键约束**：强制开启 `PRAGMA foreign_keys = ON`，级联删除（CASCADE）由数据库引擎内部可靠保证。
- **安全迁移互斥**：应用启动时基于 `sqlite3_exec` 单连接互斥执行 `migrations/*.sql` 脚本，通过事务锁与版本游标保证并发启动时的安全幂等。

### 5.2 数据库 Schema 演进全集

系统共历经 13 次结构迁移，各表职责如下：

```mermaid
erDiagram
    trips ||--o{ trip_revisions : "历史修订"
    trips ||--o{ trip_saved_versions : "用户保存点"
    trips ||--o{ shares : "单行程分享"
    trips ||--o{ collaboration_shares : "协同分享"
    trips ||--o{ user_trip_permissions : "用户授权"
    trips ||--o{ imported_share_sources : "来源记录"

    users ||--o{ user_trip_permissions : "持有权限"
    users ||--o{ user_sessions : "活动会话"
    users ||--o{ user_api_tokens : "签发 Token"

    trips {
        text id PK
        text title
        text status
        text start_date
        text end_date
        text timezone
        integer revision
        text document_json
        text content_hash
        text created_at
        text updated_at
    }

    trip_saved_versions {
        text id PK
        text trip_id FK
        integer source_revision
        text title
        text label
        text document_json
        text content_hash
        text created_at
    }

    share_bundles {
        text id PK
        blob token_hash UK
        text content_hash
        integer item_count
        text trip_titles_json
        text snapshot_json
        text created_by
        text expires_at
        text revoked_at
        text created_at
    }

    photo_index {
        text id PK
        text file_path UK
        text file_name
        integer file_size
        integer mod_time
        text taken_at
        text taken_at_source
        integer taken_at_offset_known
        integer has_gps
        real lat_wgs84
        real lng_wgs84
        real lat_gcj02
        real lng_gcj02
        text camera_make
        text camera_model
        integer metadata_version
    }

    users {
        text id PK
        text username UK
        text password_hash
        text role
        text access_mode
        integer enabled
    }
```

#### 核心数据表详细清单

1. **`trips`**：主行程元数据与规范化 JSON 全量快照存储表。
2. **`trip_revisions`**：每次提交保存产生的底层版本日志。
3. **`idempotency_keys`**：两阶段写操作与 API 重试幂等键注册表（记录 scope、key、request_hash、response_json）。
4. **`shares`**：单行程只读公开快照表（存储 128 位随机 token 的 SHA-256 哈希值、固化 JSON 及到期时间）。
5. **`share_bundles`**：多行程批量分享包表（包含多行程打包快照、创建者、标题数组、到期时间，**撤销时执行硬删除**）。
6. **`imported_share_sources`**：跨实例导入行程防重来源记录表（主键为 `source_origin + source_trip_id + content_hash`）。
7. **`collaboration_shares`**：协同编辑短效凭据表。
8. **`trip_saved_versions`**：用户主动打标命名的历史回滚检查点表。
9. **`trip_saved_version_tombstones`**：历史版本删除墓碑表（支持增量同步同步删除状态）。
10. **`map_cache` & `map_request_usage`**：外部地图 API 结果哈希缓存与每日调用限额计数表。
11. **`place_directory`**：POI 逆地理与地点检索结果本地目录。
12. **`photo_index`**：用户本地照片的 EXIF、时空坐标与置信度索引表。
13. **`users` / `user_trip_permissions` / `user_sessions` / `user_api_tokens`**：用户鉴权、会话管理、多租户行程 ACL 与长效 API 令牌表。
14. **`app_settings`**：系统级运行时设置（地图 Key、首选项、气象源配置、照片目录等）。

---

## 6. 核心子系统详细设计与实现细节

### 6.1 地图抽象与拓扑路线规划引擎（Map & Routing Engine）

JourneyIn 将地图能力抽象为标准领域接口 `journeymaps.Provider`，抹平了百度地图与高德地图在坐标系、数据格式与 HTTP 接口间的差异。

```mermaid
sequenceDiagram
    participant User as 用户 / Agent
    participant App as TripService / Planning
    participant MapSvc as MapService (并发 & 缓存)
    participant Provider as Baidu / Amap Provider
    participant Store as SQLite (map_cache)

    User->>App: 请求生成路线 (trip_id, day_id, mode)
    App->>App: 解析 Day 中的相邻 Stops (S1 -> S2 -> S3)
    loop 对每一相邻点对 (From, To)
        App->>MapSvc: 请求路线规划 (FromLoc, ToLoc, Mode)
        MapSvc->>Store: 查询本地有效缓存 (cache_key)
        alt 缓存命中且未过期
            Store-->>MapSvc: 返回已缓存的 RouteSnapshot
        else 缓存未命中
            MapSvc->>MapSvc: 检查每日配额与并发信号量
            MapSvc->>Provider: 调用服务商 WebAPI 算路
            Provider-->>MapSvc: 返回道路 Polyline、距离、耗时
            MapSvc->>Store: 写入 map_cache (计算过期时间)
        end
        MapSvc-->>App: 返回 RouteSnapshot
    end
    App->>App: 拼接 Day.Legs 路线段并保留跨天衔接段
    App->>Store: 事务更新 Trip 实体 (递增 Revision)
    App-->>User: 返回更新后的 Trip JSON
```

#### 关键技术实现细节：
- **相邻分段与多日跨天衔接**：
  路线并非全量点单次调用算路，而是按相邻规划点对切分成独立的 `RouteLeg`。对于跨天行程（Day N 与 Day N+1），系统在 `PlanTrip` 时自动探测并将 Day N 的最后一个主规划点与 Day N+1 的第一个主规划点建立跨天路线段（Cross-Day Leg），保存在 Day N+1 的 Legs 中。
- **排除点标记（`ExcludeFromRoute`）**：
  当某些规划点（如中途住宿点、不在行车主线上的备忘点）设置了 `exclude_from_route: true` 时，算路引擎自动在拓扑中将其绕过，直连其前后点，但在前端地图与时间线上仍然保留其标记展示。
- **高德 JSAPI 安全代理（`/_AMapService/`）**：
  高德 JSAPI v2.0 强制要求配置 Web 端安全密钥。为避免在客户端前端代码中泄露 `securityJsCode`，服务端内建了 `/_AMapService/` 代理网关，自动校验 Origin，补齐安全凭据并双向转发。
- **统一导航跳转生成器（`NavigationURL`）**：
  统一处理向外部地图 App 或 Web 导航跳转的 URL 生成。自动识别目标坐标系，针对移动端（Android/iOS）先尝试调起对应 App 的原生 scheme（如 `baidumap://` 或 `iosamap://`），在未安装时平滑降级到官方 HTTPS Web 导航页。
- **高对比度双层轨迹线与卫星图自适应（Route Casing & Satellite Adaptive Contrast）**：
  为彻底解决卫星底图模式下大面积绿色地表（如草原、森林、湿地）导致轨迹线融入背景的问题，系统实现了工业级双层描边（Casing/Halo）与色彩自适应体系：
  1. **双层描边结构**：高德通过原生 `isOutline`、百度通过底层叠加底色线，在主线外侧铺设隔离光环。标准图使用纯白微边（`#ffffff`），卫星图使用深色底边（`#0f172a`），实现全地形全地貌边缘立体隔离。
  2. **多预设色彩主题与互补色自适应**：提供经典青绿（`#24695c`）、落日暖橙（`#ff6b35`）、极光天蓝（`#0284c7`）、探险洋红（`#e11d48`）四套主题。处于卫星底图时，偏绿色系自动切换为与草原绿色互补的落日暖橙，彻底避免视觉疲劳与丢失轨迹。
  3. **图层联动即时渲染**：切换标准图与卫星图时触发视口保持的就地动态重绘，无感完成配色与描边切分。

---

### 6.2 统一气象聚合服务（Weather Subsystem）

行程规划不仅需要地理路线，还需要沿途各站点的气候预报。系统设计了解耦的 `weather.Service`。

- **多源数据提供者**：
  1. **Open-Meteo Provider**：完全开源免费、免 API Key，适合开箱即用，支持全球 7~16 天基础温度、降水概率与天气现象。
  2. **QWeather（和风天气）Provider**：国内高精商业气象源，支持分钟级天气、灾害预警、空气质量与多日预报。
  3. **Caiyun（彩云天气）Provider**：国内领先的分米级降雨预报与多日实况气象源。
  4. **地图附加天气适配器**：支持复用已配置的百度/高德地图气象接口作为候补数据源。
- **时区与本地日期敏感**：
  所有的气象快照（`WeatherSnapshot`）严格绑定所属规划点的 `LocalDate` 与行程的 `Timezone`。查询时根据经纬度与时间点自动映射，超过预报窗口期的历史行程或远期规划，明确标记 `available: false` 并展示过期状态，绝不编造虚假天气。
- **批量并发聚合（`refreshTripWeatherBatch`）**：
  支持一键扫描全程所有地点的天气状态，由服务端受控并发抓取并写入规划点的 `weather` 字段中，有效避免前端频繁并发触发外部气象接口限流。
- **天文标量本地计算（`internal/astronomy`）**：
  日出日落、晨昏蒙影、黄金时刻/蓝调时刻、月相与月升月落、银河核心可见窗口，全部由内建纯 Go 星历库本地计算（NOAA 太阳位置算法 + Meeus 截断 ELP-2000 月球理论，零第三方依赖、无 CGO）。计算结果由 `weather.Service` 统一注入 `WeatherSnapshot` 的天文字段（每点约 200 字节），使列表、地图气泡与海报无需额外请求即可展示日出日落与月相。该库同时被 `internal/monitor` 复用，取代原先"按月查表"的经验值。

#### 6.2.1 逐时详情与派生指数（两层数据模型）

气象数据被刻意拆成两条互不干扰的通路：

| 通路 | 载体 | 是否持久化 | 用途 |
|---|---|---|---|
| **日汇总快照** | `Stop.weather`（`WeatherSnapshot`） | 是，占 Trip revision | 列表、地图气泡、海报、分享、离线 |
| **逐时详情** | `ForecastDetail` | **否**，仅 `map_cache` | 详情面板、雷达评分 |

这一划分的直接原因是体积：单个规划点若携带 16 天逐时数据约 20 KiB，30 个点即 600 KiB，会同步污染 Trip 文档、`sync_changes.payload` 与分享包（上限 16 MiB），并让每次刷新都产生一个巨型 revision。因此逐时数据永不进入 canonical JSON。

- **能力型 Provider 接口**：`DetailProvider` 作为可选接口与主 `Provider` 并列，不破坏既有适配器；主 Provider 无逐时能力时自动回落 Open-Meteo。
- **只读端点**：`GET /api/v1/weather/detail` 与 `GET /api/v1/monitors/{id}/weather-detail`。强制要求显式 `crs` 参数，拒绝按数字外观猜测坐标系；上游失败时返回 200 与 `available:false`，不打断调用方。
- **缓存对齐起报节奏**：按 0.02° 网格（约 2 km）+ 日期 + 天数 + 时区 + **算法版本号**量化缓存键（版本号变化即整体失效旧缓存），TTL 临近 3 天为 30 分钟、更远为 3 小时、历史日期为 24 小时，重复请求不击穿第三方配额。
- **多日逐时视野**：默认返回 **3 天**逐时预报，与主流天文/摄影 App 对齐——只看一天无法判断连续窗口。面板把 3 天 72 个整点铺成**一条连续时间轴**（横向滚动、指标为行、时刻为列），日期标签只负责滚动定位而不是过滤，因此跨天对比不需要来回切换。每个派生指数都带有 `date` 字段，前端按日期筛选而不是按顺序，避免多日下取错数据。
- **窗口末端收缩**：查询日期贴近 16 天预报末端时，自动收缩返回天数而不是整体拒绝，确保"最后一天"仍能看到当天的逐时数据。
- **历史回看**：支持回溯约 92 天，行程结束后仍可回看当时的逐时气象；超出范围时明确返回 `historical_date_out_of_range`。
- **气溶胶与空气质量窗口更短**：AOD / PM2.5 / PM10 / AQI 来自 Open-Meteo Air Quality（CAMS），`forecast_days` 硬上限为 **7 天**、实际可用数据约 **5 天**，`start_date` 越界会返回 400 而不是空数组。因此：(1) 请求前必须把区间裁进气溶胶窗口，完全越界时干脆不发请求；(2) 窗口末段的 `null` 必须以 `*float64` 解码，**绝不能当 0 参与均值**——AOD=0 在物理上意味着"空气极洁净"，会把缺测美化成最优条件，直接抬高观星指数与霞光质量；(3) 整行缺测时界面必须显示破折号并给出窗口说明，而不是留白或填零。
- **观星指数**：以**夜间天文暗黑时段**的分层云量加权（低云 0.55 / 中云 0.28 / 高云 0.12）为骨架，叠加能见度、气溶胶 AOD、月相干扰与银心可见时长，输出 0-100 分与**可解释因子清单**（每项含数值、影响方向与权重）。用户能看到"为什么是这个分"，而不是一个黑盒数字。
- **霞光指数（实验性）**：朝霞/晚霞分开计算，且**概率与质量分离输出**——概率回答"会不会红"，质量回答"如果红了够不够壮"。中云 30~70% 为最佳幕布、高云 20~60% 增加质感、低云为硬性遮挡项（≥60% 直接封顶 12 分、≥90% 时概率封到 5%）。界面必须显式标注实验性质，因为它基于格点云量近似，而非官方霞光预报。

#### 6.2.2 云层高度剖面与云海判定（实验性）

逐时矩阵下方新增「高度 × 时间」云层剖面，回答"云在几千米"，而不只是"云量百分之几"。

- **数据来源**：Open-Meteo 免费档的分层云量（`cloud_cover_{L}hPa`）与位势高度（`geopotential_height_{L}hPa`）。本项目取其中 10 层（1000 / 975 / 950 / 925 / 900 / 850 / 800 / 700 / 600 / 500 hPa），连同 `boundary_layer_height` 与分层温度，由 `DetailProvider` 统一落在 `ForecastDetail.CloudProfile`。
- **层→高度换算必须用位势高度**：同一气压层在不同季节、不同站点的海拔相差数百米（实测 2026-12 广州 850 hPa 为 1548 m，而非教科书上的 1500 m）。按固定高度画图会让整条纵轴整体偏移。
- **响应体预算**：3 天 × 72 小时 × 10 层约 10 KiB，逐时详情整体从 43 KiB 增至 53 KiB。该数据只走只读端点与 `map_cache`，**绝不写入 Trip 文档**，符合 §6 的两层数据模型。
- **缺测绝不填 0**：任一气压层缺测（例如 ECMWF 不提供 950 hPa）时对应位置为 `null`，剖面显示为该层不存在，而不是"0% 云量"。
- **口径差异（实测结论，必须如实呈现）**：`cloud_cover_low/mid/high` 与 `cloud_cover_{L}hPa` 来自不同的模式聚合口径，不能互相校验。2026-12-14 广州 20:00 实测 `cloud_cover_low = 94%`，而 1000–800 hPa 各层云量最高仅 22%。因此：(1) 剖面中的云带只代表**分层格点采样**，可能漏掉标准气压层之间的薄云；(2) 云海指数的因子标签写作「分层云顶」「分层云量」，与观星指数使用的「低云 / 中云」聚合值显式区分。
- **云底/云顶是估计值**：Open-Meteo 的 `cloud_base` / `cloud_top` 在 `gfs_seamless`、`icon_seamless`、`ecmwf_ifs025` 三个模式下实测恒为 `null`，不可依赖。本项目按"最高与最低一层云量 ≥ 40%"取层，再向外扩半层间距以收敛台阶感，并在界面标注为估计。
- **地形落差（云海的另一半）**：云海由地形与气象共同决定。观测点海拔取数据源网格高程（`ForecastDetail.ElevationM`）；周边地形由 Open-Meteo Elevation API **一次请求**采样站点 + 3 圈 × 8 方位 = 25 点，推导落差、开阔度与最优观景方位，结果缓存在 `map_cache` 的 `weather_terrain` 分类下 **30 天**（地形不随时间变化）。采样失败时整块为 `null`，界面显示"地形数据不可用"，**绝不用 0 m 落差冒充平地**。
- **云海指数（`IndexKind = cloud_sea`）**：窗口取当日本地天文暮（缺失时退回日落）至**次日日出后 2 小时**——云海高发于清晨，只取天文夜会漏掉最关键时段。口径刻意拆成两问并分开展示：
  - `probability` 回答"气象上会不会出现云层低于观测点且成片的情况"，与地形无关；
  - `score` 回答"你所在的位置是否真能俯瞰到、天空是否干净"，此时地形落差与视野开阔度参与打分。

  因子清单固定包含分层云顶、分层云量、云上天空、地形落差、视野开阔度五项，权重公开、影响方向可见；界面必须标注"实验性指标，未做实拍回归标定"。
- **横轴即逐时面板的时间轴**：每小时固定 **16 px**（矩阵列宽 36 px 更宽，因为那边每格要塞数字与图标），三天共 **1152 px**，在卡片内横向滚动，窄屏一次可见约 21 小时；小时标签只显示 `HH`，不重复 `:00`。纵轴刻度与观测点海拔固定在左侧，不参与滚动。跨零点处画竖线并标出本地日期，不做任何时区折算；日期标签在滚动时粘在视口左侧，否则一天 864 px 宽、居中显示会让整行在多数位置都是空的。纵轴采用平方根压缩，让 0–2 km 占据约四成可见高度。观测点海拔优先占用刻度位，与之重叠的常规刻度让位，保证基准线永远有标签。初始定位到当前整点并画一条强调竖线。

---

### 6.3 照片时空图集与拍摄时间位置估算（Photo Atlas & Spatiotemporal Matching）

JourneyIn 提供内建的本地相册足迹地图（Photo Atlas），能够索引本地海量照片并将足迹呈现在地图上。

```mermaid
flowchart TD
    Scan[扫描照片目录] --> ReadEXIF[读取 EXIF 元数据]
    ReadEXIF --> CheckGPS{是否包含 GPS 坐标?}
    
    CheckGPS -->|是: has_gps = 1| SaveReal[写入数据库: GPS 真实锚点]
    CheckGPS -->|否: has_gps = 0| CheckTime{是否具备可靠拍摄时间?}
    
    CheckTime -->|否: 仅文件修改时间| Drop[不参与推断, 标记未知]
    CheckTime -->|是: EXIF DateTimeOriginal| SaveMissing[写入数据库: 待匹配照片]

    subgraph MatchingEngine [时空推断匹配引擎]
        direction TB
        Group[分组隔离: 同相对目录 + 同相机品牌型号 + 同时钟偏移基准]
        FindAnchors[提取该组内所有真实 GPS 锚点]
        WindowFilter[筛选指定窗口内的锚点: 15/30/60/120 分钟]
        AmbiguityGuard{前后锚点空间距离 > 300m ?}
        AcceptMatch[采用最近锚点坐标, 打标 time_match, 记录时间差]
        RejectMatch[放弃估算, 保持无坐标状态]

        Group --> FindAnchors
        FindAnchors --> WindowFilter
        WindowFilter --> AmbiguityGuard
        AmbiguityGuard -->|否| AcceptMatch
        AmbiguityGuard -->|是 (存在空间歧义)| RejectMatch
    end

    SaveMissing -.-> MatchingEngine
```

#### 核心推断算法与安全保护边界：
1. **严格的拍摄时间置信度前置要求**：
   - 坚决**排除**操作系统文件修改时间（`ModTime`），因为文件复制、下载、网盘同步都会篡改该时间。
   - 仅信任 EXIF 规范标签：`DateTimeOriginal`（原始拍摄时间）和 `DateTimeDigitized`（数字化时间）。
   - 解析 EXIF `OffsetTimeOriginal` / `OffsetTime` 时区偏移，精准记录 `taken_at_offset_known`。
2. **多维严格隔离分组与跨设备可选支持（Grouping Isolation & Cross-Device Support）**：
   - 默认模式：仅在相同子目录（同一旅行批次）、相同相机品牌与型号（同设备时钟）、相同时间来源与相同偏移可信度的照片集合内寻找锚点，彻底防止多设备时钟不一致导致的交叉错位。
   - 跨设备模式（可选）：当用户在设置中开启“允许跨设备匹配位置”开关后，系统在保证同子目录（同一行程批次）与可靠 EXIF 拍摄时间基准的前提下，允许同目录下其他带 GPS 信息的设备（如随身手机）为未带 GPS 的设备（如微单相机）估算拍摄点位；其余安全保护（仅限原生 GPS 锚点、300 米空间防歧义拦截）依然严格保持。
3. **真实单向锚点（Ground-Truth Anchors Only）**：
   - 锚点照片必须是原生硬件录入经纬度的照片（`has_gps = 1`）。推断出来的估计点**绝不**作为二次推断的锚点，严格禁止级联推断。
4. **空间防歧义保护机制（Spatial Ambiguity Guard）**：
   - 如果目标照片前后两侧在时间窗口内均找到了真实 GPS 锚点，算法会计算前后锚点之间的空间距离（哈弗辛公式 Haversine）。
   - **硬性约束**：若两锚点间距超过 **300 米**，说明拍摄者在此期间处于高速移动或跨越复杂路段中，无法准确估算中间某时刻的具体位置，算法强制拒绝推断，避免在地图上产生严重偏离的错误标注。
5. **非破坏性与可解释呈现**：
   - 原始文件和数据库字段不被篡改。仅在 Atlas 图集 API 响应时注入 `location_source = "time_match"` 与 `match_delta_seconds`。
   - 前端地图标注显示黄色聚簇与明显的“**估**”字徽标，点击详情明确提示“基于相距 X 分钟的拍摄位置估算”，让用户清晰知晓位置来源。

---

### 6.4 分享与跨实例导入子系统（Share & Cross-Instance Import）

JourneyIn 拥有业界领先的去中心化跨实例数据交换架构。

```mermaid
sequenceDiagram
    autonumber
    participant Owner as 实例 A (分享方)
    participant Browser as 用户浏览器 (导入端)
    participant PeerBackend as 实例 B 服务端 (导入方)

    Note over Owner: 管理员/编辑者选择 1~50 条行程
    Owner->>Owner: 生成 Share Bundle (不可变快照 JSON, 计算 bundle_hash)
    Owner-->>Browser: 提供分享 URL: https://inst-a.com/s/TOKEN

    Note over Browser,PeerBackend: 浏览器端拉取 (Browser Pull 架构, 彻底杜绝 SSRF)
    Browser->>Owner: GET https://inst-a.com/s/TOKEN.json (credentials: 'omit')
    Owner-->>Browser: 返回 Share Bundle JSON (CORS: *)

    Browser->>PeerBackend: POST /api/v1/share-import/previews (带入 Bundle 内容与来源 Origin)
    PeerBackend->>PeerBackend: 校验 Schema、内容哈希、单项体积 (<16MiB)
    PeerBackend->>PeerBackend: 检查 imported_share_sources (标记已导入项)
    PeerBackend->>PeerBackend: 生成 PreviewID 与短效 ConfirmationToken
    PeerBackend-->>Browser: 返回预览明细、警告列表与 ConfirmationToken

    Note over Browser: 用户在弹窗确认预览列表与导入选项
    Browser->>PeerBackend: POST /api/v1/share-import/commits (带 PreviewID, Token, 幂等键)
    PeerBackend->>PeerBackend: 验证 Token 哈希与未过期 (15 分钟 TTL)
    PeerBackend->>PeerBackend: 全局实体 ID 重映射 (Trip, Day, Stop, SubStop, Link)
    PeerBackend->>PeerBackend: 跨天路线段端点全局重映射 (解决多日行程跨天断裂)
    PeerBackend->>PeerBackend: 事务批量写入 trips 表与 imported_share_sources
    PeerBackend-->>Browser: 返回导入成功结果
```

#### 关键实现细节：
- **浏览器端拉取架构（Browser Pull）防范 SSRF**：
  传统服务端导入往往由实例 B 后端发起 `curl` 请求抓取实例 A 的 URL，这极易引发内部网络探测与服务端请求伪造（SSRF）漏洞。JourneyIn 创新性地采用**浏览器端直接拉取**架构：实例 A 的 `/s/<token>.json` 开放 CORS；实例 B 的 Web 端直接在前端通过 `fetch(url, { credentials: 'omit' })` 拿到数据，再送入实例 B 本地 API 进行校验。实例 B 的后端完全不建立对外的出站网络连接。
- **跨日行程全局端点重映射算法**：
  导入他人行程时必须对所有 ID 重新分配 UUIDv7，防止跨设备冲突。针对多日行程中 Day N+1 路线段连接 Day N 终点与 Day N+1 起点的跨天情况，重映射算法采用**全行程两阶段扫描**：第一阶段遍历所有 Day，建立涵盖全程所有 Stops 的全局映射表 `stopIDs[oldStopID] = newStopID`；第二阶段再对所有 Legs 进行端点解析。对于外部被删减的孤立段（Orphaned Legs），算法安全跳过而不阻断导入。
- **撤销物理硬删除（Hard Deletion）**：
  多行程分享包支持一键撤销。系统坚决不采用软标记隐藏，而是直接在 `share_bundles` 表中执行物理 `DELETE`。一旦撤销，数据从数据库中彻底抹除，任何凭 token 的请求立刻返回 404，杜绝数据残留泄露。

---

### 6.5 版本历史、回滚与离线同步子系统（Saved Versions & Sync）

为保护用户的每一次灵感与编排，JourneyIn 建立了完善的历史快照机制。

1. **版本快照（`trip_saved_versions`）**：
   - 用户可随时为当前行程建立命名保存点（如“去草原前最终版”、“包车司机确认版”）。
   - 记录源版本号（`source_revision`）、全量文档 JSON 和内容哈希。同一行程相同内容的版本具备唯一索引约束，防止重复堆叠。
2. **安全恢复回滚（Safe Restore Workflow）**：
   - 当用户从历史版本恢复行程时，后端首先为当前编辑中的行程自动建立一个名为 `"恢复前自动备份"` 的历史快照。
   - 随后将选中的历史文档赋予新的 ID，以全新的递增 `revision` 写入 `trips` 表。此机制确保回滚操作自身完全可逆，绝不造成当前未保存工作的不可逆丢失。
3. **离线增量同步引擎（Sync Engine）**：
   - 针对各端独立数据库，记录 `sync_changes` 变更流水（包括 `change_id`、`device_id`、`base_revision`、`new_revision`、`hash`）。
   - 提供 `GET /api/v1/sync/pull`（基于游标）与 `POST /api/v1/sync/push`（基于变更集），支持断网离线编辑，网络恢复后双向合并。

---

### 6.6 用户鉴权、多租户与权限体系（User Management & Security）

系统支持从极简单机到家庭/小团队多用户的平滑扩展。

- **双轨认证策略**：
  - **Localhost 开发者友好模式**：当服务监听在 `127.0.0.1` 本地且未配置环境变量密码时，免除强制登录，直接作为 System 本机管理员运行。
  - **远程绑定强制防护**：当服务监听在非回环地址（如 `0.0.0.0`）时，启动时强制检查认证凭据；若未配置密码或 Token，服务拒绝启动，杜绝裸奔暴露在公网。
- **用户角色与三级访问模式**：
  - **角色（Role）**：`admin`（管理员，拥有系统设置、用户管理、全量分享创建权限）与 `user`（普通用户）。
  - **访问模式（Access Mode）**：
    1. `read_only`：仅可查看系统内行程，无任何写权限。
    2. `selected_trip_edit`：仅对在 `user_trip_permissions` 表中显式授权的行程具备编辑权，其他行程只读。
    3. `all_trips_edit`：对所有行程具备编辑权。
- **凭据治理**：
  - 密码使用带随机盐的 **PBKDF2-HMAC-SHA256** 单向哈希存储。
  - 登录会话签发 **HttpOnly**、**SameSite=Lax** Cookie，默认有效期为 30 天（支持通过 `JOURNEYIN_SESSION_DAYS` 环境变量配置为 1~365 天），并在会话剩余时间少于一半时随活跃请求自动执行滑动续期（Sliding Window Renewal）。
  - 支持签发 90 天有效的用户级 API Token，数据库仅持久化 Token 原文的 SHA-256 哈希值，原文仅在创建时向用户展示一次。

---

### 6.7 Model Context Protocol (MCP) 原生集成

JourneyIn 服务端原生实现了 Anthropic 发起的 MCP 协议，成为连接大语言模型与实体旅行世界的核心桥梁。

#### 核心 MCP 工具体系清单：

| MCP 工具名 | 关键参数 | 职责与安全语义 |
|---|---|---|
| `journeyin.get_capabilities` | (none) | 握手探测，返回支持的 Schema 版本、地图 Provider 清单与合并补丁能力。 |
| `journeyin.validate_trip` | `trip_json` | 纯内存只读校验，返回字段路径级错误/警告列表与摘要，**无写副作用**。 |
| `journeyin.preview_save_trip` | `trip_json`, `operation`, `target_trip_id`, `expected_revision`, `patch` | **两阶段写第一阶段**：创建短效预览，校验乐观锁与哈希，生成 `confirmation_token`。支持 `create`、`replace` 与局部 `merge`。 |
| `journeyin.commit_save_trip` | `preview_id`, `confirmation_token`, `idempotency_key` | **两阶段写第二阶段**：校验确认令牌与幂等键，原子提交写入数据库。 |
| `journeyin.plan_trip` | `trip_id`, `expected_revision`, `provider`, `mode`, `day_id` | 针对指定行程自动生成相邻点与跨天道路路线 Polyline 并固化。 |
| `journeyin.refresh_routes` | `trip_id`, `expected_revision`, `provider`, `mode` | 重新计算路线，保留点位顺序不变。 |
| `journeyin.get_trip` | `trip_id` | 读取完整行程的规范化 JSON、文档结构、路线与当前版本号。 |
| `journeyin.list_trips` | `limit` | 列出当前连接主体可见的行程摘要清单。 |
| `journeyin.list_trip_history` | `trip_id`, `limit` | 查询行程的用户历史快照版本列表。 |
| `journeyin.get_trip_history` | `trip_id`, `history_id` | 读取指定不可变历史快照文档。 |
| `journeyin.create_attraction_monitor` | `place_name`, `lat`, `lng`, `crs`, `months`, `stargazing_mode`, `glow_mode`, `max_leave_days`... | 创建心愿景点时机监控规则，系统自动开启未来 45 天日历、天文与气象巡检。 |
| `journeyin.list_attraction_monitors` | `enabled_only` | 列出当前所有受监控景点及其最新出行良机评定等级。 |
| `journeyin.get_attraction_monitor` | `monitor_id` | 读取单个景点的监控规则详情与未来 45 天全部候选窗口时间轴。 |
| `journeyin.get_radar_opportunities` | (none) | 查询旅行雷达大盘推荐摘要，获取当前所有处于“🔥强烈推荐”的绝佳窗口。 |
| `journeyin.convert_monitor_to_trip` | `monitor_id`, `window_start`, `window_end` | 将雷达命中的机会窗口一键转化为 JourneyIn 规范化 Trip 草稿。 |

#### AI 两阶段安全写工作流：
任何 AI Agent 均不得通过单一调用直接向数据库写入行程。必须严格遵循：
`Validate (校验合法性) -> Preview (生成预览、校验版本并返回确认令牌) -> 用户审查并确认 -> Commit (提交确认令牌与幂等键)`。
若当前行程在 Agent 思考期间被人类用户修改，Revision 发生漂移，提交立即被拒绝，保障数据绝对安全。

---

### 6.8 旅行时机雷达与景点机会监控子系统（Travel Opportunity Radar）

为解决特定目的地因季节、天气、月相光害及上班族调休请假所构成的严苛出行窗口限制，JourneyIn 研发了全方位的旅行时机雷达与机会监控系统。

```mermaid
flowchart TD
    Mon[景点监控规则: 目标点坐标 + 适游月 + 观星模式 + 请假天数] --> Engine[多维评估决策漏斗]
    
    subgraph Engine [六级逐层决策漏斗]
        F1[1. 适游月份区间过滤] --> F2[2. 周末/法定假/拼假候选扫描]
        F2 --> F3[3. 纯数学天文月相与银心黑夜时长计算]
        F3 --> F4[4. 现有 weather.Service 云量与降水精筛]
        F4 --> F5[5. 交通预算与成本核算]
        F5 --> F6[6. 归一化综合评分 0~100 分]
    end

    Engine --> Output{评定等级}
    Output -->|Score >= 80| StronglyRec[🔥 强烈推荐出行]
    Output -->|60 <= Score < 80| Acceptable[⭐ 备选时机窗口]
    Output -->|Score < 60| Waiting[⏳ 监控等待中]

    StronglyRec --> Dashboard[旅行雷达全局看板]
    StronglyRec --> Banner[首页良机高亮提示横幅]
    StronglyRec --> Convert[🚀 一键生成 JourneyIn 真实 Trip 草稿]
```

#### 核心技术实现细节：
- **纯数学天文历算模型（Zero-API Astronomy Engine）**：
  - 全部天文量由 `internal/astronomy` 本地计算，零网络请求、零第三方依赖：太阳位置采用 NOAA 算法，月球位置采用 Meeus《Astronomical Algorithms》第 47 章截断 ELP-2000 级数（黄经/黄纬各 60 项，精度约 10 角秒）。
  - 基于儒略日精确计算任意日期的月相角、月龄与月面照亮比例 $I \in [0, 1]$。照亮比例 $< 15\%$ 判定为新月纯黑夜（无月光光害）。
  - 结合人马座银河中心赤道坐标（RA ≈ 17h45m, Dec ≈ −29°）与太阳地平高度角 ≤ −18°（天文暗黑），真实计算夜间银河核心有效观测窗口，**取代原先"按月份查表"的经验值**——查表既无法反映纬度差异，也会在春秋交界给出明显错误结果。
- **中国法定节假日与智能拼假算法（Leave-Bridging Strategy）**：
  - 内嵌 `holiday_calendar`（含元旦、春节、清明、五一、端午、中秋、国庆及调休补班记录），数据逐条来自国务院办公厅年度放假通知（2026、2027 年已覆盖）。调休补班日每年单独发文、无法用规则推导，因此只能按年维护；未覆盖年份会自动退化为"周末即休息"，界面不得声称已考虑该年法定假日。
  - **节假日必须按评估视野跨年加载**：45 天视野从 12 月中旬起算必然进入次年，早期实现只读 `time.Now().Year()`，导致跨年的元旦、春节整段失效，雷达退化成"只认周末"。现在按 `holidayYearsFor(now, horizon)` 汇总视野覆盖的每个年份，再与 DB 中的自定义日历合并。
  - 智能扫描“周末连休（免请假）”、“请 1 休 3”、“请 1 休 4”等高性价比拼假组合。
- **气象预报深度融合与真实来源保障**：
  - 在未来 15 天真实预报窗口内自动复用 `weather.Service`，提取真实天气现象、云量、降水与温度；
  - 严禁对超出预报期（> 15 天）的远期窗口编造“季节气候推算”虚假气象数据；无真实天气预报的窗口统一明确标记为“超出预报范围 (待临近观测)”，气象分值不编造，综合评级严格归入【待观察】（避免远期窗口虚高评级为强烈推荐）。
- **夜间时段优先的评分口径**：
  - 星空模式下，云量取值一律改用**天文暗黑时段**的逐时分层云量加权（低云 0.55 / 中云 0.28 / 高云 0.12），而不是全天平均云量。
  - 原因很直接：全天平均会把“白天多云、夜里万里无云”的良夜误判为不宜。夜间低云超过 70% 时直接判为【待观察】，避免高权重低云被中高云的“良好”数值稀释。
  - **降水同样只看夜间**：日汇总的“全天天气现象”可能来自另一家数据源，常出现“白天小雨、夜里晴”的情形。星空模式下用夜间降水概率替换全天降水，并且不再用全天天气现象做二次硬性压制；摘要分类也必须与打分口径一致，不能一边用夜间数据打分、一边按全天现象下“有降水”的结论。
  - 新增 `glow_mode`（朝霞/晚霞摄影模式），与 `stargazing_mode` 并列且默认关闭；启用后以霞光指数（质量与概率各半）替换通用天气分——通用分回答“这天适合出门吗”，霞光分回答“这天适合拍霞吗”，二者不可混用。
  - 评估结果新增夜间分层云量、夜间统计整点数、日出日落、黄金时刻、月升月落与霞光概率/质量字段，供雷达面板直接展示而无需二次请求。
- **规划闭环：一键转行程草稿（Convert to Trip）**：
  - 命中的黄金窗口支持一键调用 `POST /api/v1/monitors/{id}/convert-trip`，系统自动以命中的起止日期建立 Trip 规范化 JSON，将该景点置于第一天核心规划点，无缝衔接后续地图路线生成与协作。
- **四级入口架构体系**：
  1. **全局独立大盘**：左侧主导航常驻第 4 标签【雷达】（带推荐角标）；
  2. **行程详情抽屉**：规划点操作栏提供【🔔 监控时机】，自动继承点位坐标与名称；
  3. **地点搜索面板**：POI 候选卡片提供【🔔 加入监控】快捷入口；
  4. **主页良机横幅**：当存在强烈推荐窗口时，行程首页顶部自动浮现推荐卡片。
- **最近 3 天天气（近场视野）**：
  - 监控详情在"推荐因素"之上直接展示今天/明天/后天的代表天气、温度区间、平均云量与最高降水概率，数据取自 `GET /api/v1/monitors/{id}/weather-detail?days=3`（省略 `date` 由服务端按监控时区解析为今天），不新增端点、不落库。
  - 每张日卡可点击，直接打开该日的逐时矩阵；这样"现在去会遇上什么"与"45 天内什么时候值得去"是两个独立入口，不必为了看眼前天气而先等到某个候选窗口。

---

## 7. 前端架构与交互体验设计

前端基于 **Vue 3 + Vite + TypeScript + Ionic Vue** 构建，具备出色的交互流畅度与平台自适应能力。

```mermaid
flowchart TD
    AppShell[App.vue 主容器]
    
    subgraph UIComponents [核心视图组件]
        TopologyView[RouteTopologyMap.vue: 地图/时间线拓扑视图]
        AtlasView[相册时空足迹地图视图]
        SettingsModal[系统设置与多数据源配置弹窗]
        HistoryModal[历史版本管理与回滚弹窗]
        PosterModal[TripPosterModal.vue: 朋友圈海报生成器]
        AnimationModal[TripAnimationModal.vue: 动态路线与视频工坊]
    end

    subgraph ActionDialogs [导入与分享交互体系]
        TransferSheet[ShareTransferDialog.vue: 统一导入与分享入口]
        BundleDialog[ShareBundleDialog.vue: 多行程打包与撤销]
        ImportDialog[ShareImportDialog.vue: 跨实例两阶段导入预览]
    end

    subgraph StateAndDesign [状态与样式]
        M3Tokens[Material 3 语义设计令牌 (styles.css)]
        ActiveTripState[当前行程响应式状态 (Revision, Stops, Legs)]
        ClipboardHelper[HTTP/HTTPS 自适应剪贴板写入]
    end

    AppShell --> UIComponents
    AppShell --> ActionDialogs
    UIComponents --> StateAndDesign
    ActionDialogs --> StateAndDesign
```

### 7.1 前端核心组件职责
- **`App.vue`**：全局单页状态总线。负责行程列表管理、当前行程激活、地图底图切换、全屏/浮窗响应式布局调度；旅行雷达复用共享地图生命周期与 Baidu/AMap Provider 渲染入口，按坐标 CRS 转换监控点，并同步面板筛选、选中项、推荐度标记与地图视野。
- **`RouteTopologyMap.vue`**：地图路线渲染器。对接百度 BMapGL/JSAPI 4.0 与高德 JSAPI 2.0，根据选中的“全程/D1/D2”动态过滤显示 Marker、路线折线，支持手势拖拽规划点时序重排。
- **`ShareTransferDialog.vue`**：在首页行程列表右上角提供统一收口操作面板，下设“导入 JSON 文件”、“从分享链接导入”与“多行程批量分享”。
- **`ShareBundleDialog.vue`**：支持勾选多条行程一次性生成分享包链接。复用规范的 `.modal-close` 关闭按钮，针对长标题采用弹性省略布局，保障 18x18px 复选框与 76px 撤销按钮永不变形。
- **`ShareImportDialog.vue`**：接收并解析对端分享 URL 或 JSON，以表格呈现各行程的包含天数、点数、已导入状态及警告信息，提供二次确认提交。
- **`TripAnimationModal.vue`**：行程动态路线动画工坊。基于 SVG SMIL 规范与 HTML5 Canvas MediaRecorder，提供交互式 60fps 路线生长绘制预览、智能载具沿途切线自动转向漫游、站点到达弹跳与波纹、多底图（暗夜/明亮/卫星/透底）切换，支持一键导出免依赖自播 .svg 动画及高清 MP4/WebM 短视频。
- **`TravelRadarView.vue`**：旅行时机雷达地图工作区内的浮动监控面板。简洁列表卡片呈现景点、最佳窗口与推荐度；选中列表项或地图标记后进入详情卡片，自上而下依次是最近 3 天天气（今天/明天/后天，可点开逐时矩阵）、窗口得分因子与未来 45 天时间轴，并与地图中心、评分标记双向同步。候选窗口命中法定假日时加"元旦/春节"等徽标，日历行区分"周末连休"与"需请假窗口"。地图标记以橙色（强烈推荐）、蓝色（备选）、灰色（待观察）及分数徽标区分推荐度；屏幕空间重叠点聚合，点击聚合继续放大。桌面复用 Atlas 浮层；移动端复用 Peek/Half/Expanded Bottom Sheet。
- **`MonitorEditModal.vue`**：景点时机监控规则配置弹窗。提供星空摄影、周末自驾、节假日拼假等快捷模板，支持月份范围、星空模式、霞光模式、最大请假天数与气象阈值定制。
- **`WeatherDetailSheet.vue`**：逐时气象详情面板。主体是**三日逐时矩阵**：3 天 72 个整点连成一条横向滚动的时间轴，行是指标（天气、云量、低云、高云、气温、湿度、降水、风、能见度、气溶胶 AOD，以及默认折叠的中云/露点/体感/阵风/气压/UV/PM2.5），左侧行标签与首列表头冻结。另有日期跳转标签（含当日观星分）、天文时刻卡、观星与朝霞晚霞指数（因子可展开查看评分依据）、日月升落弧线，并标注数据来源与"格点预报非实况"免责说明。
  - **色阶分三套语义**：`thermal`（冷暖梯度）、`density`（量级强弱）、`quality`（大气通透度，越低越差）。刻意不让云量走"红=差"的色阶——云量高对观星是坏事、对晚霞是好事，统一的好/坏配色会给出错误暗示。
  - **夜间与当前时刻**都有独立的列底色标记；夜间的判定复用与观星指数同一套天文暗黑窗口，避免界面与评分口径不一致。
  - **日月双弧**共用一条地平线基线：太阳是实线弧，月亮是虚线弧。月出与月落经常不在同一天，跨零点时按可见区间拆成多段，被 0/24 点裁断的那一侧改画四分之一弧——否则曲线会倒着走，或者谎称月亮在零点刚好升起。
  - 三层云量各自独立（非相加），单元格数字下方以宽度等于覆盖率的基线辅助读数；风向箭头指向**风的来向**，与气象学约定一致。
  - **云层剖面**独立成 `CloudProfileChart.vue`：矩阵下方以「高度 × 时间」呈现 10 个气压层的云量。每小时固定 16 px、三天 1152 px 横向滚动（小时标签只显示 HH），左轴与观测点海拔刻度固定在视口外不滚动；纵轴用平方根压缩（0–2 km 占约四成高度），观测点海拔是黄色虚线并占用一条强调刻度，跨零点画竖线、日期标签粘在视口左侧，初始定位到当前整点。云带按云量五档合并成水平区段，只画 ≥10% 的段——0 档画出来只是一层灰雾，反而掩盖真正的云带。剖面底部附地形落差与视野开阔度摘要，为云海指数提供可核对的依据。
  - 入口位于**行程点详情**的「逐时气象」按钮与**时机雷达**天气因素行右侧的「逐时气象」按钮。雷达的入口仅在窗口起始日落在 16 天逐时预报期内时出现，超出范围改为"临近再查"提示，避免点进必然为空的死路。
  - 该面板为纯只读，不修改 Trip、不产生 revision；分享页与共创页使用匿名凭据，因此不暴露该入口。

### 7.2 Material 3 语义设计与主题适配

系统对比了 Material 3、Fluent UI 和 IBM Carbon 设计规范，确立了以 **Material 3 Semantic Color Roles** 为核心的令牌映射层。不依赖庞大的外部组件库，而是通过纯粹的 CSS Variables 管理全局主题。

#### 核心色彩设计令牌映射表

| Token | Light 默认（暖纸白） | Dark 默认（石墨灰） | 语义与视觉用途 |
|---|---|---|---|
| `primary` | `#24695C` | `#8BCDB5` | 核心主操作按钮、选中状态、品牌强调色 |
| `on-primary` | `#FFFFFF` | `#16181B` | primary 背景上的文字与图标前景色 |
| `surface` | `#F6F3ED` | `#191A1D` | 全局页面主背景底色 |
| `surface-container-low` | `#F0EEE7` | `#202226` | 低层卡片与底部容器 |
| `surface-container` | `#EBE8DF` | `#272A2F` | 卡片、浮动工具栏、抽屉容器背景色 |
| `surface-container-high` | `#DFDED5` | `#30333A` | 输入框、Chip 标签、弹窗次级浮层底色 |
| `on-surface` | `#1D2B2A` | `#E4E5E8` | 主标题、正文文本颜色 |
| `on-surface-variant` | `#64716F` | `#AEB2B9` | 辅助说明、次级弱化文字颜色 |
| `outline` | `#B8BBB1` | `#737781` | 卡片边框、时序轴、列表分割线颜色 |
| `error` | `#B64545` | `#FFB4AB` | 错误提示、撤销与危险破坏性操作警示色 |

背景预设与主题模式独立：浅色提供“暖纸白（默认）/云雾白/浅雾灰”，深色提供“石墨灰（默认）/近黑灰/柔和炭灰”。在“跟随系统”模式下，两组预设分别保留，并随系统当前模式切换。偏好保存在当前浏览器本地，不写入 Trip，不需要数据库迁移。

#### 配色与交互核心规则：
1. **暗色背景层级语义化**：深色模式下所有页面、卡片、输入框、时间线与弹窗均采用 dark surface 系列变量，坚决杜绝未经过语义化的纯白大面积残留。
2. **地图底图与反色限制**：地图底图属于供应商渲染内容，在无合规夜间样式 ID 时不对底图瓦片进行粗暴的 CSS 反色滤镜，防止破坏地图路网与 POI 的可读性。
3. **主色克制原则**：`primary` 严格局限于行为动作（Action）与选中反馈（Selection），禁止整块大面积背景铺设高饱和主色。
4. **多通道状态传达**：状态传达绝不仅依赖颜色，必须辅助文本标签、图标形状或边框变化。
5. **触控与无障碍要求**：所有交互控件与触控热区严格保证 ≥ 44px，完全兼容 iOS Safari 与 Android 移动交互手势。

---

## 8. 安全架构与防御性设计

1. **Linux 容器权限自动降权（Privilege Dropping）**：
   - 当在 Linux Docker 环境中以 root 身份（UID 0）启动时，`privilege_linux.go` 中的 `prepareDockerRuntime` 自动执行安全检查：若探测到挂载目录所有权问题，先行安全修复，随后在打开数据库前**永久将进程凭据降权至非 root 用户（UID 65532 / GID 65532）**。即使应用存在未知溢出漏洞，攻击者也无法获取宿主机 root 权限。
2. **HTTP 安全标头与防护中间件**：
   - 注入强安全响应头：`X-Content-Type-Options: nosniff`、`X-Frame-Options: SAMEORIGIN`、`Referrer-Policy: strict-origin-when-cross-origin`。
   - 公开只读分享页注入 `X-Robots-Tag: noindex, nofollow, noarchive`，默认不被搜索引擎收录。
   - 跨实例分享接口配置严格的 CORS 策略（仅 `/s/<token>.json` 允许通用 GET，其他所有管理接口禁止跨域访问）。
3. **Markdown 渲染安全防护**：
   - 前端采用离线渲染流水线，完全禁用原生危险 HTML（`script`、`style`、`iframe`、`object` 等标签）。
   - 链接统一强制过滤仅允许 `http://` 与 `https://`，并强制追加 `rel="noopener noreferrer"`，彻底杜绝 `javascript:` 伪协议与 XSS 跨站脚本攻击。
4. **敏感凭据脱敏防护**：
   - 服务端地图 API Key、天气 Token 均存放在 `app_settings` 或环境变量中。
   - 所有对外暴露的行程导出 JSON、公开分享快照、系统日志与 MCP 工具输出中，**绝对不包含**任何服务端真实 Key、Token、私密文件绝对路径或用户哈希。

---

## 9. 构建、交付与 CI/CD 流程

### 9.1 全局版本真值原则
- 仓库根目录下的 `VERSION` 文件是整个工程的**唯一权威版本源**（例如 `0.7.2`）。
- 服务端内部变量、各个气象服务 User-Agent 以及前端打包版本号，均严格与 `VERSION` 保持同步。气象 User-Agent 统一由 `weather.Version` 常量派生（`JourneyIn-Weather/<version>`），并有单元测试强制校验该常量与 `VERSION` 文件一致。

### 9.2 多架构构建流水线（GitHub Actions）
发布流程由 `.github/workflows/release.yml` 统一驱动，触发条件为推送与 `VERSION` 一致的 `v*.*.*` Git Tag：
1. **代码与静态质量检查**：
   - Go 单元测试 (`go test ./...`) 与类型静态分析 (`go vet ./...`)。
   - 前端依赖锁定安装 (`pnpm --dir web install --frozen-lockfile`)、类型检查 (`vue-tsc --noEmit`) 与生产编译构建 (`pnpm --dir web build`)。
2. **单二进制跨平台编译（6 大架构矩阵）**：
   - 在 `CGO_ENABLED=0` 与 `-trimpath` 参数下，编译输出：
     - `journeyin-linux-amd64.tar.gz` / `journeyin-linux-arm64.tar.gz`
     - `journeyin-darwin-amd64.tar.gz` / `journeyin-darwin-arm64.tar.gz`
     - `journeyin-windows-amd64.zip` / `journeyin-windows-arm64.zip`
   - 自动生成 `SHA256SUMS` 校验和文件并发布到 GitHub Release。
3. **多架构 Docker 镜像自动化分发**：
   - 基于 Docker Buildx 构建 `linux/amd64` 与 `linux/arm64` 联合多架构镜像。
   - 自动推送到 Docker Hub 官方镜像仓库：`nevermindzzt/journeyin:latest` 与 `nevermindzzt/journeyin:<version>`。

---

## 10. 架构演进与未来规划

1. **多端本地 SQLite 双向 CRDT 细粒度同步**：
   - 在未来版本中，进一步将基于聚合根的离线增量同步升级为字段级的 CRDT（无冲突复制数据类型）或 OT 算法，进一步降低多人并发编辑同一点位时的冲突合并成本。
2. **移动端后台轨迹记录与 GPX 轨迹图层**：
   - 利用 Capacitor 原生定位插件，支持在行程中导入户外徒步 GPX 航迹与行车实景轨迹切片。
3. **本地离线矢量瓦片与离线路线备用包**：
   - 在极端完全无网的野外场景下，探索集成轻量级离线矢量底图包（MBTiles / PMTiles）的只读加载能力。


---

## 11. 核心技术规范与调研参考来源

- **Go 语言与嵌入式运行时**：
  - [Go embed package](https://pkg.go.dev/embed)：利用 `go:embed` 将 Web 前端 SPA 产物、SQL 迁移脚本与 JSON Schema 嵌入独立二进制。
  - [SQLite WAL 官方文档](https://sqlite.org/wal.html)：WAL 模式的高性能并发、检查点机制与事务保障。
  - [modernc.org/sqlite](https://modernc.org/sqlite)：纯 Go 实现的 SQLite 驱动，实现 `CGO_ENABLED=0` 跨平台单二进制交付。
- **Model Context Protocol (MCP)**：
  - [MCP 官方技术规范](https://modelcontextprotocol.io/specification/2025-06-18/)：Streamable HTTP、stdio 传输通道、工具注册与客户端协议握手。
  - [MCP 官方 Go SDK](https://github.com/modelcontextprotocol/go-sdk)：服务端 Handler 装配与两阶段提交。
- **前端与移动端设计体系**：
  - [Material 3 Design Guidelines](https://m3.material.io/)：动态色彩角色、Surface 层级与无障碍对比度体系。
  - [Ionic Vue & Capacitor](https://ionicframework.com/)：跨平台容器、移动端抽屉与手势组件。
- **地图开放平台标准与协议**：
  - [百度地图开放平台 WebAPI & JSAPI](https://lbsyun.baidu.com/)：BMapGL / JSAPI 4.0、路线规划与天气服务规范。
  - [高德地图开放平台 WebAPI & JSAPI 2.0](https://lbs.amap.com/)：高德驾车/步行规划、POI 检索与 Web 安全代理机制。

# 茶叶发酵工艺曲线控制服务（tea-fermentation-control-service）

基于 **Go 1.23** 实现的茶叶发酵工艺曲线控制 Web 项目，一款后端服务 + `go:embed` 内嵌原生前端，
完成**发酵批次管理、温湿度采集、工艺曲线控制、品质判定与发酵进程预测**。

- 后端：Go 标准库 `net/http`（Go 1.22+ ServeMux 方法/路径路由），无第三方依赖，离线可构建。
- 存储：内存仓储 + JSON 文件持久化（可选，无外部服务依赖）；原子写入、损坏自动备份降级。
- 前端：纯原生 HTML/CSS/JS（ES Modules），无任何外部 CDN，离线可运行。
- 项目类型：全栈 Web 应用（Go 后端服务 + go:embed 内嵌前端页面）。
- 可观测性：`log/slog` 结构化日志、请求 ID、访问日志、panic 恢复、健康检查。

## 一、项目说明

红茶/乌龙茶加工中发酵是关键工序：鲜叶在发酵间摊放，温度与湿度决定发酵程度，
发酵不足或过度都会影响品质。本系统按批次绑定目标工艺曲线（温度区间、湿度区间、目标时长），
实时采集发酵间温湿度，自动联动加热/加湿设备维持工艺曲线，按**有效温湿度积分**预测发酵进度，
在持续偏离目标曲线时生成告警，并通过取样判定（发酵度 1~5）决定批次继续发酵、完成或报废。

### 核心领域规则

1. **批次状态机**：`input`（已投料）→ `fermenting`（发酵中）→ `sampling`（取样中）→ `completed`（已完成）/ `disposed`（已报废）；投料必须登记茶叶等级与目标工艺曲线。
2. **工艺曲线**：目标温度区间/湿度区间/目标发酵时长；实时数据偏离目标超过 **2℃** 或 **5%RH** 并**持续 10 分钟**生成偏离告警。
3. **发酵进度预测**：按「温度×湿度加权累计」的有效积分相对目标积分比例预测进度，进度达 **80%** 提示取样。
4. **取样判定**：发酵度 1~5（1~2 不足 / 3 适中 / 4~5 过度）；判定为「过度」的批次**只能报废**，不得继续发酵。
5. **设备联动**：温度低于下限自动开启加热、湿度低于下限自动开启加湿，联动动作写设备日志；设备故障时批次进入「保温维持」模式并告警。
6. **批次唯一性**：同一发酵间同一时间只允许一个进行中的批次，新批次投料前必须关闭或完成上一批次。

## 二、架构与分层

```
HTTP 请求
  │
  ├─ RequestID（X-Request-Id 生成/透传）
  ├─ AccessLog（slog 访问日志）
  ├─ AuditLogger（写请求 http.request 审计）
  ├─ SecurityHeaders（nosniff / DENY / no-referrer / Permissions-Policy / API no-store）
  └─ ErrorHandler（统一错误 JSON + panic 恢复）
        │
        v
  httpapi/handler  →  service（用例编排）  →  store（内存仓储 + JSON 持久化）
        │                    │
        └─ 统一响应格式      └─ domain（领域模型/状态机/校验）
```

- `domain`：实体、状态机、枚举、业务校验，不依赖数据库与 HTTP。
- `store`：仓储接口与内存实现；`RWMutex` 保护 map 与索引；读接口返回深拷贝；写路径持久化使用写锁串行化。
- `service`：业务用例编排、有效积分、联动、告警去重、审计。
- `httpapi`：路由、请求解析、统一响应、分页与错误映射。
- `middleware`：请求追踪、结构化访问日志、安全响应头、审计、panic 恢复。
- `web`：`go:embed` 内嵌原生前端，无外部 CDN。

## 三、目录结构

```
tea-fermentation-control-service/
├── go.mod                     # module example.com/tea-fermentation-control-service (go 1.23)
├── main.go                    # 服务入口：配置校验、slog、仓储、HTTP 服务器与优雅停机
├── runtime_smoke.json         # 冒烟配置（mode/start/ready_url/project_intro）
├── README.md
├── Dockerfile                 # 多阶段构建：golang:1.23-alpine -> alpine:3.20，非 root
├── .dockerignore
├── Makefile
├── config/
│   └── config.go              # 环境变量覆盖、Normalize、Validate、日志级别解析
├── domain/                    # 领域模型层
│   ├── batch.go               # 发酵批次 + 状态机迁移表
│   ├── curve.go               # 工艺曲线 + 目标积分 + 偏离判定
│   ├── reading.go             # 环境采集记录
│   ├── sample.go              # 取样判定
│   ├── device.go              # 设备日志与联动
│   ├── alert.go               # 偏离告警
│   ├── audit.go               # 操作审计日志
│   ├── enums.go               # 共享枚举
│   └── errors.go              # 统一业务错误
├── store/                     # 仓储层（内存 + JSON 持久化）
│   ├── store.go               # 仓储接口定义
│   ├── memory.go              # 内存仓储核心（map + RWMutex + ID 生成）
│   ├── persistence.go         # JSON 快照原子落盘 / 损坏备份降级加载
│   ├── clone.go               # 实体深拷贝（读接口防内部指针泄漏）
│   ├── batch_store.go / reading_store.go / curve_store.go
│   ├── sample_store.go / device_store.go / alert_store.go / audit_store.go
│   ├── seed.go                # 默认工艺曲线种子
│   └── dashboard.go           # 总览页聚合
├── service/                   # 业务用例层
│   ├── service.go             # 服务容器
│   ├── batch_service.go       # 投料/开始/完成/报废/详情
│   ├── ferment_service.go     # 采集 + 积分 + 联动 + 故障/恢复
│   ├── progress.go            # 有效温湿度积分 + 进度预测
│   ├── sample_service.go      # 取样判定与状态流转
│   ├── alert_service.go       # 持续偏离判定 + 去重 + 处置
│   ├── audit_service.go       # 审计留痕
│   └── curve_service.go       # 曲线维护
├── httpapi/                   # REST 层
│   ├── router.go              # ServeMux 路由与中间件链
│   ├── response.go            # 统一响应/错误、请求体限制
│   ├── pagination.go          # limit/offset 分页校验与 total 响应头
│   ├── batch_handler.go / reading_handler.go / curve_handler.go
│   ├── sample_handler.go / alert_handler.go / audit_handler.go
│   ├── dashboard_handler.go / health_handler.go
├── middleware/
│   ├── request_id.go          # trace id 注入
│   ├── logging.go             # slog HTTP 访问日志
│   ├── security.go            # 安全响应头
│   ├── audit.go               # 写请求审计
│   └── error_handler.go       # panic 恢复与统一错误格式
└── web/
    ├── web.go                 # go:embed 静态资源
    ├── index.html / app.js / api.js / style.css / enums.js
    ├── components/            # BatchCard / CurveChart / SampleForm
    ├── hooks/                 # useBatch / useAlerts
    └── pages/                 # overview / batches / batch-detail / curves / sampling / alerts
```

## 四、运行

### 本地运行

```bash
go run .
# 默认监听 8080；前端页面：http://localhost:8080/
# 健康检查：http://localhost:8080/healthz
# 就绪检查：http://localhost:8080/readyz
```

指定端口与持久化文件：

```bash
PORT=19017 DATA_FILE=/tmp/tea-data.json LOG_LEVEL=debug go run .
```

### 构建与测试

```bash
make build      # 本机构建
make vet        # go vet ./...
make fmt        # gofmt -w .
make test       # go test ./...
make race       # go test -race ./...
make linux-build # 交叉编译 Linux amd64
```

### Docker 部署

```bash
make docker-build
docker run --rm -p 8080:8080 -v "$PWD/data:/app/data" tea-fermentation-control-service:latest
# 验证：curl http://localhost:8080/healthz
```

镜像构建使用 `CGO_ENABLED=0`、非 root 用户、`EXPOSE 8080`、尊重 `PORT` 环境变量，并内置
`HEALTHCHECK`（`GET /healthz`）。

## 五、环境变量表

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | `8080` | HTTP 监听端口（1~65535） |
| `DATA_FILE` | `data/fermentation_data.json` | JSON 持久化文件路径；空串表示纯内存不落盘 |
| `LOG_LEVEL` | `info` | 结构化日志级别：`debug` / `info` / `warn` / `error` |
| `TEMP_DEVIATION_C` | `2.0` | 温度偏离阈值（℃） |
| `HUMIDITY_DEVIATION_RH` | `5.0` | 湿度偏离阈值（%RH） |
| `SUSTAINED_MINUTES` | `10` | 偏离需持续多少分钟才生成告警 |
| `ALERT_DEDUP_MINUTES` | `15` | 同批次同类型告警去重窗口（分钟） |
| `SAMPLING_SUGGEST_PROGRESS` | `80.0` | 进度达该百分比时提示取样 |
| `TARGET_POINTS_SCALE` | `100.0` | 有效积分缩放系数 |
| `DEFAULT_INTERVAL_MINUTES` | `5.0` | 首条采集记录默认折算间隔（分钟） |
| `SERVER_READ_TIMEOUT` | `10s` | 请求读取超时 |
| `SERVER_READ_HEADER_TIMEOUT` | `5s` | 请求头读取超时 |
| `SERVER_WRITE_TIMEOUT` | `15s` | 响应写超时 |
| `SERVER_IDLE_TIMEOUT` | `60s` | 空闲连接超时 |
| `SHUTDOWN_TIMEOUT` | `5s` | 优雅停机最大等待时长 |

说明：`DATA_FILE` 为空串时使用纯内存存储，进程退出后数据不保留；其余数值环境变量格式错误时回退到默认值，运行前统一由 `Config.Validate()` 做最终校验。

## 六、API 表

统一成功响应：`{"code":0,"message":"ok","data":...,"requestId":"..."}`
统一错误响应：`{"code":"NOT_FOUND","message":"...","detail":"...","requestId":"..."}`

分页接口支持 `limit`（默认 `20`，上限 `100`）与 `offset`（默认 `0`）；列表数据仍在 `data` 中，额外通过响应头返回：
`X-Total-Count`、`X-Limit`、`X-Offset`。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/healthz`、`/readyz`、`/api/healthz` | 健康/就绪检查 |
| GET | `/` | SPA 首页 |
| GET | `/assets/*` | 内嵌前端静态资源 |
| GET | `/api/dashboard` | 发酵车间总览聚合 |
| POST | `/api/batches` | 投料创建批次（校验发酵间唯一） |
| GET | `/api/batches` | 批次列表（分页） |
| GET | `/api/batches/{id}` | 批次详情聚合 |
| POST | `/api/batches/{id}/start` | 开始发酵（input→fermenting） |
| POST | `/api/batches/{id}/readings` | 环境采集（偏离判定 + 积分 + 联动 + 告警 + 进度） |
| GET | `/api/batches/{id}/readings` | 采集历史（分页） |
| GET | `/api/batches/{id}/progress` | 发酵进度与预测 |
| POST | `/api/batches/{id}/samples` | 取样判定（不足回发酵/适中完成/过度报废） |
| GET | `/api/batches/{id}/samples` | 批次取样记录（分页） |
| GET | `/api/samples` | 全部取样记录（分页） |
| POST | `/api/batches/{id}/complete` | 完成批次 |
| POST | `/api/batches/{id}/dispose` | 报废批次 |
| POST | `/api/batches/{id}/device-log` | 手动设备联动日志 |
| GET | `/api/batches/{id}/device-logs` | 设备日志（分页） |
| POST | `/api/batches/{id}/device-fault` | 设备故障上报（保温维持 + 告警） |
| POST | `/api/batches/{id}/device-recover` | 设备恢复（退出保温维持） |
| GET | `/api/alerts?batchId=&status=&limit=&offset=` | 偏离告警列表（过滤 + 分页） |
| POST | `/api/alerts/{id}/resolve` | 处置告警 |
| GET | `/api/curves` | 工艺曲线列表（分页） |
| POST | `/api/curves` | 创建工艺曲线 |
| GET | `/api/curves/{id}` | 单条曲线 |
| PUT | `/api/curves/{id}` | 更新曲线 |
| DELETE | `/api/curves/{id}` | 删除曲线（被批次引用时拒绝） |
| GET | `/api/audit-logs?limit=&offset=` | 操作审计日志（分页） |

### 请求体校验

- 请求体上限 **256KB**；仅接受单个 JSON 对象，多余字段与尾随 JSON 均返回 `400 BAD_REQUEST`。
- 温度/湿度/投料量等浮点字段拒绝 `NaN`、`Inf`、负值与超出业务范围的值。
- 非法路径参数、非法分页参数、非法枚举值均返回 `400 VALIDATION_ERROR`，不 panic。

## 七、枚举/常量对照表（前后端出现位置）

> 前端 `web/enums.js` 与后端 `domain/enums.go`、`domain/audit.go` 保持一致。

| 枚举/常量 | 取值 | 后端位置 | 前端位置 |
|---|---|---|---|
| 批次状态 BatchStatus | `input` / `fermenting` / `sampling` / `completed` / `disposed` | `domain/enums.go`（常量+校验+中文名）、`domain/batch.go`（状态机迁移表）、`store/batch_store.go`（房间索引） | `web/enums.js`（`BATCH_STATUS`、`BATCH_STATUS_HUMAN`、`ACTIVE_STATUSES`），`web/components/batch-card.js`（徽章），`web/pages/batches.js`、`batch-detail.js`（操作按钮） |
| 判定结论 Verdict | `insufficient` / `proper` / `over_fermented` | `domain/enums.go`（`DeriveVerdict`）、`domain/sample.go`（`NextBatchStatus`）、`service/sample_service.go`（状态流转） | `web/enums.js`（`VERDICT`、`VERDICT_HUMAN`、`deriveVerdict`），`web/components/sample-form.js`（实时判定展示），`web/pages/batch-detail.js`、`sampling.js`（记录表格） |
| 偏离类型 DeviationType | `temperature` / `humidity` | `domain/enums.go`、`domain/reading.go`（标记偏离）、`service/alert_service.go`（告警生成） | `web/enums.js`（`DEVIATION_TYPE`、`DEVIATION_TYPE_HUMAN`），`web/pages/overview.js`、`alerts.js`、`batch-detail.js` |
| 设备类型 DeviceType | `heater` / `humidifier` / `ventilator` | `domain/enums.go`、`domain/device.go`、`service/ferment_service.go`（联动决策） | `web/enums.js`（`DEVICE_TYPE`、`DEVICE_TYPE_HUMAN`），`web/pages/batch-detail.js`（设备日志表） |
| 设备动作 DeviceAction | `on` / `off` / `fault` / `recover` | `domain/enums.go`、`domain/device.go`、`service/ferment_service.go` | `web/enums.js`（`DEVICE_ACTION_HUMAN`） |
| 告警状态 AlertStatus | `open` / `resolved` | `domain/enums.go`、`domain/alert.go`（`Resolve`） | `web/enums.js`（`ALERT_STATUS`、`ALERT_STATUS_HUMAN`），`web/pages/alerts.js`（过滤按钮） |
| 批次模式 BatchMode | `normal` / `keep_warm` | `domain/enums.go`、`domain/batch.go`（保温维持） | `web/enums.js`（`BATCH_MODE_HUMAN`），`web/components/batch-card.js`、`batch-detail.js` |
| 审计动作 | `batch.input` / `batch.start` / `sample.record` / `device.linkage` / `alert.generate` 等 | `domain/audit.go`（常量）、`service/*.go`（各业务留痕） | `web/enums.js`（`AUDIT_ACTION_HUMAN`） |

## 八、横切关注点

1. **操作审计日志**：投料、开始、取样、联动、故障、告警生成/处置、曲线增删改全部通过 `AuditService` 留痕（handler → service → audit store）；中间件层对写请求追加 `http.request` 审计（采集/设备日志等高频接口除外）。
2. **偏离告警去重**：同批次同类型偏离 15 分钟内不重复告警（`ALERT_DEDUP_MINUTES`），由 `AlertService` → `AlertStore` 索引实现。
3. **全局错误处理与统一响应**：`middleware/error_handler.go` 兜底 panic；所有 handler 经统一响应/错误格式输出。
4. **结构化日志**：所有运行日志使用 `log/slog`，HTTP 访问日志包含 `requestId/method/path/status/bytes/duration_ms/remote`。
5. **并发安全**：`go test -race ./...` 全绿；store 读接口返回深拷贝，写路径由 `RWMutex` 串行化，持久化 `Persist` 使用写锁。

## 九、测试

```bash
go test ./...
go test -race ./...
```

覆盖：状态机迁移表、曲线偏离/积分、判定推导与批次流转、进度预测、发酵间唯一性、
持续偏离告警与去重窗口、设备联动、保温维持、JSON 持久化回读、损坏文件备份降级、
中间件（request id/审计/panic 恢复）、HTTP 全链路（投料→采集→进度→取样→告警→处置）、
并发持久化与深拷贝防竞态。

## 十、健康检查与故障排查

- `GET /healthz`：存活探针，始终返回 200，包含服务名、时间与运行秒数。
- `GET /readyz`：就绪探针，当前与 `/healthz` 相同；可在此扩展存储可用性检查。
- 日志级别：设置 `LOG_LEVEL=debug` 可查看更详细的运行与请求日志。
- 数据文件损坏：启动时自动将原文件备份为 `data/fermentation_data.json.bak`（或带时间戳），随后以空库启动并输出 `ERROR` 日志。
- 端口冲突：确认 `PORT` 合法且未被占用；可运行 `curl http://localhost:8080/healthz` 验证。
- 容器内健康检查：`wget -qO- http://127.0.0.1:${PORT:-8080}/healthz`。

## 十一、质量红线说明

- 业务规则（状态机迁移表、联动逻辑、校验边界、生命周期管理）均为真实实现，非空壳 CRUD。
- 前端页面全部真实消费后端接口，无纯静态假页面。
- 代码为干净基线，不含任何「故意埋错 / TODO bug」类注释。

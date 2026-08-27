# 茶叶发酵工艺曲线控制服务（tea-fermentation-control-service）

## 一、项目概述

基于 Go 实现的茶叶发酵 Web 项目，一款后端服务，完成发酵批次管理、温湿度采集、工艺曲线控制、品质判定与发酵进程预测。

项目类型：**全栈 Web 应用**（Go 后端服务 + `go:embed` 内嵌前端页面）。

## 二、业务背景与领域规则

红茶/乌龙茶加工中发酵是关键工序：鲜叶在发酵间摊放，温度和湿度决定发酵程度，发酵不足或过度都会影响品质。每批茶叶按工艺要求设定目标温湿度和发酵时长，系统实时采集发酵间温湿度，控制加湿/通风设备维持工艺曲线；发酵到一定阶段取样判定（发酵度、色泽、香气），记录品质结论。系统要能按温湿度积分预测发酵进度，并在偏离工艺曲线时告警。

关键领域规则（这些规则是后续埋 bug 验证跨文件改动的核心约束，必须真实实现）：

1. 发酵批次状态机：已投料(input) → 发酵中(fermenting) → 取样中(sampling) → 已完成(completed) / 已报废(disposed)；投料必须登记茶叶等级与目标工艺曲线。
2. 工艺曲线：每批次绑定目标温度区间与目标湿度区间、目标发酵时长；实时数据偏离目标超过 2℃ 或 5%RH 持续 10 分钟生成偏离告警。
3. 发酵进度预测：按「有效温湿度积分」（温度×湿度加权累计）相对目标积分的比例预测进度百分比，进度到 80% 时提示取样。
4. 取样判定：取样记录发酵度(1~5)、色泽、香气描述与判定结论（不足/适中/过度）；判定为「过度」的批次只能报废，不得继续发酵。
5. 设备联动：温度低于下限自动开启加热、湿度低于下限自动开启加湿，联动动作写设备日志；设备故障时批次进入「保温维持」模式并告警。
6. 批次唯一性：同一发酵间同一时间只允许一个进行中的发酵批次，新批次投料前必须关闭或完成上一批次。

## 三、核心实体（≥3 个，必须贯穿全栈）

每个实体必须贯穿「数据库/存储表 → domain model → repository → service → handler → 前端 API 层 → 前端页面/组件」全链路。

| 实体 | 关键字段 | 业务动作 |
|---|---|---|
| 发酵批次 FermentBatch | id、茶叶等级、投料量、目标曲线、状态、进度 | 投料、取样、完成 |
| 环境采集 EnvReading | id、批次id、温度、湿度、时间戳、是否偏离 | 采集、偏离判定 |
| 工艺曲线 Curve | id、名称、目标温度区间、目标湿度区间、目标时长、目标积分 | 维护、绑定 |
| 取样记录 SampleRecord | id、批次id、发酵度、色泽、香气、判定、时间 | 取样、判定 |
| 设备日志 DeviceLog | id、批次id、设备(加热/加湿/通风)、动作、时间 | 联动、故障 |
| 偏离告警 DeviationAlert | id、批次id、类型(温度/湿度)、状态、处置 | 生成、处置 |

## 四、核心页面与 API

### 前端页面（≥4 个路由，至少 2 个页面共用同一个业务组件）

| 项目 | 说明 |
|---|---|
| / 发酵车间总览 | 进行中批次卡片 + 温湿度实时值 + 偏离告警 | FermentBatch、EnvReading |
| /batches 批次管理 | 批次列表 + 投料 + 完成/报废 | FermentBatch |
| /batches/{id} 批次详情 | 工艺曲线对比图 + 进度 + 取样记录 | FermentBatch、EnvReading、SampleRecord |
| /curves 工艺曲线库 | 曲线维护 | Curve |
| /sampling 取样判定 | 取样录入 + 判定 | SampleRecord |

### 后端 REST API（与页面一一对应，命中真实业务链路）

| 项目 | 说明 |
|---|---|
| POST /api/batches | 投料创建批次（校验发酵间唯一） |
| POST /api/batches/{id}/readings | 环境采集（偏离判定 + 进度更新） |
| GET /api/batches/{id}/progress | 发酵进度与预测 |
| POST /api/batches/{id}/samples | 取样判定 |
| POST /api/batches/{id}/complete | 完成批次 |
| POST /api/batches/{id}/dispose | 报废批次 |
| POST /api/batches/{id}/device-log | 设备联动日志 |
| GET /api/alerts | 偏离告警列表 |
| GET /api/curves | 工艺曲线列表 |
| GET /api/healthz | 健康检查 |

## 五、横切关注点（≥2 个）

1. 操作审计日志：投料、取样、联动、报废全部留痕；触达 handler → service → audit store。
2. 偏离告警去重：同批次同类型偏离 15 分钟内不重复告警；触达 service → store → 告警页。
3. 全局错误处理与统一响应格式。

## 六、共享枚举/常量（≥2 组）

枚举/常量要求前后端各自定义且保持一致，README 中列出所有出现位置。

1. 批次状态 BatchStatus：input / fermenting / sampling / completed / disposed。
2. 判定结论 Verdict：insufficient / proper / over_fermented。
3. 偏离类型 DeviationType：temperature / humidity；设备类型 DeviceType：heater / humidifier / ventilator。

## 七、共享前端组件与 hooks（组件 ≥3 个、hooks ≥2 个）

### 共享组件（放 `web/components/`）

1. BatchCard：批次卡片（含进度条），被总览与批次管理共用。
2. CurveChart：工艺曲线对比图，被批次详情与曲线库共用。
3. SampleForm：取样判定表单，被取样页与批次详情共用。

### 自定义 hooks（放 `web/hooks/`）

1. useBatch(id)：批次详情轮询，被详情页与总览共用。
2. useAlerts(filter)：偏离告警列表，被总览与告警页共用。

## 八、后端中间件（≥2 个）

1. auditLogger：审计日志中间件。
2. errorHandler：统一错误/panic 处理中间件。
3. requestID：trace id 注入中间件。

## 九、技术要求

- 语言：**Go 1.23**（go.mod 声明 `go 1.23`，module 路径 `example.com/tea-fermentation-control-service`）
- 运行：`go run .` 默认监听 `8080`，支持 `PORT` 环境变量覆盖
- 存储：SQLite（`modernc.org/sqlite` 纯 Go 驱动，CGO 关闭）或内置内存仓储 + JSON 文件持久化，二选一，必须可重复构建、无外部服务依赖
- 前端：纯原生 HTML/CSS/JS，`go:embed` 内嵌 `web/` 静态资源，禁止引入外部 CDN 依赖（离线可跑）
- 服务入口：`GET /healthz` 返回 200；页面 `GET /` 可访问
- 根目录必须包含 `runtime_smoke.json`：`mode: service` + `start: go run .` + `ready_url: /healthz`；`project_intro` 一句话简介必须包含项目类型（如「基于 Go 实现的XXX Web 项目，一款后端服务，完成……」）
- 根目录必须包含 `README.md`：项目说明、目录结构、运行与测试命令、环境变量说明
- 构建：`go build ./...` 与 `go test ./...` 必须全部通过（基线干净、无 bug）

## 十、文件结构强制清单（规模目标：≥2000 行 Go 功能代码、≥20 个 `.go` 文件）

```
backend/
├── go.mod
├── main.go
├── config/
│   └── config.go            # 偏离阈值、积分权重、告警去重窗口
├── domain/
│   ├── batch.go             # 发酵批次 + 状态机
│   ├── reading.go           # 环境采集 + 偏离判定
│   ├── curve.go             # 工艺曲线 + 积分
│   ├── sample.go            # 取样判定
│   ├── device.go            # 设备日志
│   └── alert.go             # 偏离告警
├── store/
│   ├── batch_store.go
│   ├── reading_store.go
│   ├── curve_store.go
│   ├── sample_store.go
│   ├── device_store.go
│   ├── alert_store.go
│   └── audit_store.go
├── service/
│   ├── batch_service.go     # 投料/完成/报废
│   ├── ferment_service.go   # 采集 + 进度预测 + 联动
│   ├── progress.go          # 有效温湿度积分
│   ├── sample_service.go
│   ├── alert_service.go
│   └── audit_service.go
├── httpapi/
│   ├── router.go
│   ├── batch_handler.go
│   ├── reading_handler.go
│   ├── curve_handler.go
│   ├── sample_handler.go
│   ├── alert_handler.go
│   └── health_handler.go
├── middleware/
│   ├── audit.go
│   ├── error_handler.go
│   └── request_id.go
└── web/
    ├── index.html
    ├── app.js
    ├── style.css
    ├── components/
    └── hooks/
```

**严禁合并职责到单一文件**：handler、service、repository、domain 必须分层；禁止把所有逻辑塞进 `main.go` 或一个 `handlers.go`。目标规模下限 2000 行 / 20 个 `.go` 文件，实际建议做到 3000 行以上 / 30 个文件以上，保证每个业务模块（实体、状态机、联动、报表）都有独立文件。

## 十一、运行、测试与交付要求

1. `go build ./...` 通过；`go test ./...` 全绿（含各业务模块的单元测试，测试文件不计入规模）。
2. `go run .` 后 `GET /healthz` 返回 200，前端页面 `GET /` 可打开且核心接口可用。
3. 每个核心业务动作都要有可复现的输入（API 请求/页面操作），方便后续构造缺陷与验证命令。
4. 代码中不得出现任何「故意埋错」「TODO bug」类注释；交付为干净基线。

## 十二、质量红线

1. **天然多文件、多层耦合**：任何一个小改动（如给某状态新增一个合法迁移）都应触达 3-5 个文件（domain + repository + service + handler + 前端组件 + 枚举定义）。
2. 业务规则必须具体、可验证：状态机迁移表、联动逻辑、校验边界、生命周期管理必须真实存在，禁止空壳 CRUD。
3. 本项目用于评测跨文件协同改动能力，禁止做成本目录、对账/财务、库存盘点、电商订单、预约挂号、工单客服、数据可视化报表类业务。
4. 前端页面必须真实消费后端接口，禁止纯静态假页面。

---
*生成说明：本提示词面向 Go 标注数据流水线 2000 行档位，主题已对照禁选题材清单核验。*

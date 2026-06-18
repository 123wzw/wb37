# 硬件监控系统

一个轻量级的本地硬件监控程序，不依赖云平台。使用 Go 编写后端服务，Vue 3 构建前端仪表盘，InfluxDB 存储时序数据。

## 功能特性

- 🖥️ **CPU 监控** - 实时使用率、核心数、型号
- 🧠 **内存监控** - 使用率、已用/总量
- 💾 **磁盘监控** - 使用率、读写速度、IO 统计
- 🌐 **网络监控** - 上传/下载速度、流量统计
- 📊 **实时仪表盘** - 动态图表展示各项指标趋势
- ⚖️ **历史对比** - 任意两个时间点的指标对比
- � **动态阈值告警** - 基于24小时基线（中位数+方差）自动学习，智能标记异常波动
- � **时序存储** - 基于 InfluxDB 的高效时序数据存储

## 项目结构

```
wb37/
├── backend/              # Go 后端服务
│   ├── main.go          # 主入口
│   ├── collector/       # 硬件数据采集模块
│   ├── storage/         # InfluxDB 存储模块
│   ├── anomaly/         # 异常检测（基线+动态阈值）
│   ├── go.mod
│   └── .env.example
├── frontend/            # Vue 前端
│   ├── src/
│   │   ├── components/  # 组件
│   │   ├── api/         # API 封装
│   │   ├── App.vue
│   │   └── main.js
│   ├── index.html
│   ├── vite.config.js
│   └── package.json
└── docker-compose.yml   # InfluxDB 部署
```

## 快速开始

### 1. 启动 InfluxDB

使用 Docker 启动（推荐）：

```bash
docker-compose up -d
```

或者本地安装 InfluxDB 2.x，创建 bucket: `hardware-monitor`, org: `my-org`, token: `my-token`

### 2. 启动后端服务

```bash
cd backend

# 安装依赖
go mod tidy

# 启动服务
go run main.go
```

服务默认运行在 `http://localhost:8080`

### 3. 启动前端

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端默认运行在 `http://localhost:5173`

## API 接口

### 获取实时数据（含基线与异常标记）
```
GET /api/metrics/realtime
```
响应:
```json
{
  "metrics": { /* 实时硬件指标 */ },
  "baselines": { /* 24小时基线：中位数、方差、上下阈值 */ },
  "anomaly": { /* 各指标异常标记 */ }
}
```

### 获取基线数据
```
GET /api/metrics/baseline
```

### 获取历史数据
```
GET /api/metrics/history?start={RFC3339时间}&end={RFC3339时间}
```

### 对比两个时间点
```
GET /api/metrics/compare?time1={RFC3339时间}&time2={RFC3339时间}
```

### 系统信息
```
GET /api/system/info
```

### 健康检查
```
GET /api/health
```

## 动态阈值告警原理

系统启动后会自动从 InfluxDB 拉取 **过去 24 小时** 的历史数据，每 **10 分钟**重新计算一次基线：

- **中位数 (Median)**: 对波动更鲁棒，不受极端值影响
- **标准差 (StdDev)**: 基于中位数计算，衡量负载波动幅度
- **动态阈值**: `[中位数 - 2.5×标准差, 中位数 + 2.5×标准差]`
- **异常判定**: 当前值超出阈值范围即标记为异常

前端展示:
- 📊 图表中显示三条虚线：上限(红)、中位数(黄)、下限(绿)
- 📍 异常数据点用红色图钉标记
- 🔴 异常指标卡片会高亮边框并闪烁
- ℹ️ 每个卡片显示基线值和正常范围

## 环境变量

后端可通过环境变量配置：

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| INFLUXDB_URL | http://localhost:8086 | InfluxDB 地址 |
| INFLUXDB_TOKEN | my-token | InfluxDB Token |
| INFLUXDB_ORG | my-org | InfluxDB 组织 |
| INFLUXDB_BUCKET | hardware-monitor | InfluxDB Bucket |
| SERVER_PORT | 8080 | HTTP 服务端口 |
| COLLECT_INTERVAL | 5 | 数据采集间隔（秒） |

## 技术栈

- **后端**: Go + Gin + gopsutil + InfluxDB Client
- **前端**: Vue 3 + Vite + ECharts + Axios
- **数据库**: InfluxDB 2.x

# Outpatient-Matching-Scheduler（门诊号源稳定匹配公平分配器）

基于 Deferred Acceptance 稳定匹配算法的门诊号源分配工具，使「等待时间方差最小」而非「先到先得」。输出公平指数仪表盘 + CLI 查询工具，辅助门诊办决策。

## 项目简介

本项目解决传统「先到先得」挂号模式导致的等待时间不均问题。通过稳定匹配算法，让等待时间长的患者优先选择，实现公平分配。

### 核心特性

- **稳定匹配算法**：基于 Deferred Acceptance 算法，保证分配结果稳定
- **公平性度量**：等待时间方差、最大等待时间、分配率等指标
- **CLI 工具**：支持导入、分配、查询、统计等功能
- **Web 仪表盘**：实时展示分配进度和公平指数

## 技术栈

- **Golang**：核心算法实现
- **Node.js/TypeScript**：Web API 和前端
- **SQLite**：数据存储

## 快速开始

### 前置条件

- Go 1.21+
- Node.js 18+
- SQLite3

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd outpatient-matching-scheduler

# Golang CLI 工具
cd matcher
go build -o matcher main.go

# Node.js Web 服务
cd web
npm install
```

### 使用方法

```bash
# 执行分配
./matcher assign --date 2026-05-20

# 查询分配结果
./matcher query --patient-id 12345

# 查看公平指数
./matcher stats --date 2026-05-20

# 导入数据
./matcher import --type patients --file data/patients.csv

# 查看号源
./matcher slots --date 2026-05-20 --department 内科
```

### Web 服务

```bash
cd web
npm run dev
```

访问 http://localhost:3000 查看仪表盘。

## 项目结构

```
outpatient-matching-scheduler/
├── matcher/                 # Golang CLI 工具
│   ├── algorithm/          # 稳定匹配算法
│   ├── cmd/                 # CLI 命令
│   ├── db/                  # 数据库
│   ├── data/                # 数据导入导出
│   └── models/              # 数据模型
├── web/                    # Node.js Web 服务
│   ├── src/
│   │   ├── server/         # Express API
│   │   ├── client/         # React 前端
│   │   └── shared/         # 共享类型
│   └── package.json
└── data/                   # 示例数据
```

## 算法说明

### Deferred Acceptance 算法

1. 患者按优先级排序（等待时间越长优先级越高）
2. 每轮每位患者向首选可用科室申请
3. 科室在容量内接受申请，被拒患者进入下一轮
4. 重复直到所有患者分配完成或无剩余名额

### 公平性指标

- **等待时间方差**：衡量分配均匀度
- **最大等待时间**：确保无人等待过久
- **分配率**：成功分配比例

## 数据格式

### 患者数据 (patients.csv)

```csv
patient_id,name,phone,department_id,preferred_slots,registration_time
P001,张三,13800138000,DEP01,"08:00,09:00",2026-05-20 08:30:00
```

### 科室数据 (departments.csv)

```csv
department_id,name,capacity_per_hour,open_hours
DEP01,内科,10,"08:00-12:00,14:00-17:00"
```

### 号源数据 (slots.csv)

```csv
slot_id,department_id,doctor_id,date,time,remaining_capacity
SL001,DEP01,DOC01,2026-05-20,08:00,10
```

## 架构图

```mermaid
graph TB
    subgraph Data Layer
        SQLite[("SQLite Database")]
    end

    subgraph Golang Core
        CLI[("CLI Tool<br/>matcher")]
        Algo[("Algorithm<br/>Stable Matching")]
        FM[("Fairness Metrics")]
    end

    subgraph Node.js Web
        API[("Express API<br/>:3000")]
        WS[("WebSocket")]
        Routes[("REST Routes")]
    end

    subgraph Frontend
        REACT[("React Dashboard<br/>:3000")]
    end

    CLI --> SQLite
    Algo --> FM
    API --> CLI
    API --> SQLite
    WS --> REACT
    Routes --> SQLite
    REACT --> API
    REACT --> WS

    style CLI fill:#f96,stroke:#333
    style Algo fill:#96f,stroke:#333
    style API fill:#9f9,stroke:#333
    style REACT fill:#f9f,stroke:#333
```

## 数据流

```
患者挂号数据 → CSV 导入 → SQLite 存储
                              ↓
CLI (matcher assign) ← API 调用 ← 前端触发
                              ↓
稳定匹配算法执行 → 分配结果写入 SQLite
                              ↓
WebSocket 推送进度 → 前端实时显示
```

## 演示故事线

场景：周三下午，门诊办李主任发现内科等候区人多嘈杂，投诉率上升。
使用本工具：
1. 导入今日挂号数据（50 患者）
2. 执行稳定匹配分配
3. 查看公平指数：等待时间方差从 45 降至 12
4. 确认各科室分配均衡

## 常见问题 FAQ

**Q: 稳定匹配算法如何保证公平性？**

A: 算法以「等待时间」作为优先级权重，等待时间越长的患者越优先选择科室。相比「先到先得」，能让等待时间更均匀分布。

**Q: 如何处理科室容量不足的情况？**

A: 当某科室容量满时，低优先级患者会被拒绝并进入下一轮，重新申请次选科室。最终无科室可分配的患者会进入待分配队列。

**Q: 支持哪些数据导入格式？**

A: 支持 CSV 格式的患者、科室、号源数据导入。CSV 文件需包含表头行，字段名需与示例文件一致。

**Q: 如何查看历史公平指数？**

A: 使用 `curl http://localhost:3000/api/fairness/history?days=30` 或在 Web 仪表盘的公平指数页面查看趋势图。

**Q: Docker 环境如何启动？**

```bash
docker-compose up -d
# 访问 http://localhost:3000
```

**Q: 如何调整科室容量配置？**

A: 编辑 `departments.csv` 中的 `capacity_per_hour` 字段，或在 `config.yaml` 中修改默认容量配置。

## License

MIT

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAUqvbWW92zabJdCmN3CSwpsVM6sd` |
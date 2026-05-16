# CLI 使用文档

## 概述

门诊号源稳定匹配公平分配器（Outpatient-Matching-Scheduler）命令行工具，基于 Deferred Acceptance 稳定匹配算法，实现门诊号源的公平分配。

## 快速开始

```bash
# 初始化数据库
./scripts/init_db.ps1  # Windows
./scripts/init_db.sh   # Linux/Mac

# 导入示例数据
./matcher import --type patients --path ./data/mock/patients.csv
./matcher import --type departments --path ./data/mock/departments.csv
./matcher import --type slots --path ./data/mock/slots.csv

# 执行分配
./matcher assign --date 2026-05-20

# 查询分配结果
./matcher query --patient-id 1

# 查看公平指数
./matcher stats --date 2026-05-20
```

## 命令详解

### assign - 执行门诊号源分配

```bash
./matcher assign [flags]
```

**参数：**
- `-d, --date string`: 指定分配日期（格式：YYYY-MM-DD）
- `--department string`: 指定科室（可选，默认为所有科室）
- `-o, --output string`: 输出格式（json/csv，默认：json）

**示例：**
```bash
# 分配 2026-05-20 的号源
./matcher assign --date 2026-05-20

# 指定科室分配
./matcher assign --date 2026-05-20 --department 内科

# 输出为 CSV 格式
./matcher assign --date 2026-05-20 --output csv
```

### query - 查询分配结果

```bash
./matcher query [flags]
```

**参数：**
- `--patient-id int`: 患者 ID
- `--date string`: 查询日期（格式：YYYY-MM-DD）
- `--department string`: 科室名称
- `-o, --output string`: 输出格式（json/csv，默认：json）

**示例：**
```bash
# 按患者 ID 查询
./matcher query --patient-id 12345

# 按日期查询
./matcher query --date 2026-05-20

# 按科室查询
./matcher query --department 内科

# 组合查询
./matcher query --date 2026-05-20 --department 内科 --output csv
```

### stats - 统计公平指数

```bash
./matcher stats [flags]
```

**参数：**
- `-d, --date string`: 指定日期（格式：YYYY-MM-DD）
- `--history int`: 查看历史趋势（天数）

**示例：**
```bash
# 查看当日公平指数
./matcher stats --date 2026-05-20

# 查看最近 30 天趋势
./matcher stats --history 30
```

### import - 导入数据

```bash
./matcher import [flags]
```

**参数：**
- `--type string`: 数据类型（patients/departments/slots）
- `--path string`: CSV 文件路径

**示例：**
```bash
# 导入患者数据
./matcher import --type patients --path ./data/patients.csv

# 导入科室数据
./matcher import --type departments --path ./data/departments.csv

# 导入号源数据
./matcher import --type slots --path ./data/slots.csv
```

### export - 导出数据

```bash
./matcher export [flags]
```

**参数：**
- `--type string`: 导出类型（assignments/fairness/slots）
- `--path string`: 输出文件路径
- `-o, --output string`: 输出格式（json/csv，默认：json）

**示例：**
```bash
# 导出分配结果
./matcher export --type assignments --path ./output/assignments.json

# 导出公平指数
./matcher export --type fairness --path ./output/fairness.csv

# 导出号源数据
./matcher export --type slots --path ./output/slots.csv
```

## 全局参数

- `-d, --db string`: 数据库路径（默认：`./data/clinic.db`）
- `-v, --verbose`: 详细输出模式
- `-h, --help`: 显示帮助信息
- `--version`: 显示版本信息

## 数据格式

### 患者 CSV 格式
```csv
patient_id,name,phone,preferred_department,preferred_slots,registration_time
P001,张伟,13800138001,内科,08:00|09:00,2026-05-16 07:30:00
```

### 科室 CSV 格式
```csv
department_id,name,capacity_per_hour,open_hours
D001,内科,10,08:00-12:00|14:00-17:00
```

### 号源 CSV 格式
```csv
slot_id,department_id,doctor_id,date,time,remaining_capacity
S001,D001,DR001,2026-05-20,08:00,10
```

## 算法说明

本工具使用 **Deferred Acceptance（延迟接受）算法**实现稳定匹配：

1. **患者申请**：每位患者按优先级排序，向首选科室提交申请
2. **科室决策**：科室在容量范围内接受申请，超容时保留优先级最高的患者
3. **拒绝与重试**：被拒的患者转向次选科室，继续申请流程
4. **迭代终止**：当所有患者都已分配或遍历完所有偏好，算法终止

**优势：**
- 保证匹配稳定性（无患者愿意单方面换更好的科室）
- 最大化患者满意度
- 避免先到先得的饥饿问题

## 公平性指标

- **等待时间方差**：衡量患者间等待时间分布的均匀程度
- **最大等待时间**：最不利患者的等待时长
- **分配率**：成功分配患者数 / 总患者数

## 故障排除

### 数据库初始化失败
```bash
# 手动初始化
sqlite3 ./data/clinic.db < ./db/init.sql
```

### 导入数据失败
```bash
# 检查 CSV 格式
head -5 ./data/patients.csv

# 查看详细错误
./matcher import --type patients --path ./data/patients.csv -v
```

### 分配算法无响应
```bash
# 查看日志
./matcher assign --date 2026-05-20 -v
```
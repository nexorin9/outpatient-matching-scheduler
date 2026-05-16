# API 文档

## 概述

门诊号源稳定匹配公平分配器提供 RESTful API 和 WebSocket 接口，用于前端仪表盘展示和实时分配进度推送。

**基础 URL**: `http://localhost:3000/api`

## REST API

### 分配管理

#### 执行分配
```
POST /api/assign
```

触发分配算法执行。

**请求体：**
```json
{
  "date": "2026-05-20",
  "department": "内科"  // 可选
}
```

**响应：**
```json
{
  "success": true,
  "message": "分配完成",
  "data": {
    "total_patients": 50,
    "assigned_patients": 48,
    "assignment_rate": 0.96,
    "fairness": {
      "wait_time_variance": 125.5,
      "max_wait_time": 45,
      "fairness_score": 92.3
    }
  }
}
```

#### 获取分配结果
```
GET /api/assignments
```

查询分配结果列表。

**查询参数：**
- `date`: 日期（YYYY-MM-DD）
- `department`: 科室名称
- `patient_id`: 患者 ID

**响应：**
```json
{
  "success": true,
  "data": [
    {
      "record_id": 1,
      "patient_id": 123,
      "patient_name": "张伟",
      "department": "内科",
      "slot_time": "09:00",
      "wait_time": 30,
      "status": "assigned"
    }
  ]
}
```

### 公平指数

#### 获取公平指数
```
GET /api/fairness
```

查询当前公平指数。

**查询参数：**
- `date`: 日期（YYYY-MM-DD）

**响应：**
```json
{
  "success": true,
  "data": {
    "wait_time_variance": 125.5,
    "max_wait_time": 45,
    "assignment_rate": 0.96,
    "total_patients": 50,
    "assigned_patients": 48,
    "fairness_score": 92.3
  }
}
```

#### 获取历史趋势
```
GET /api/fairness/history
```

查询公平指数历史趋势。

**查询参数：**
- `days`: 天数（默认：30）

**响应：**
```json
{
  "success": true,
  "data": [
    {
      "date": "2026-05-20",
      "wait_time_variance": 125.5,
      "max_wait_time": 45,
      "assignment_rate": 0.96,
      "fairness_score": 92.3
    },
    {
      "date": "2026-05-19",
      "wait_time_variance": 130.2,
      "max_wait_time": 48,
      "assignment_rate": 0.94,
      "fairness_score": 91.5
    }
  ]
}
```

### 号源查询

#### 查询号源
```
GET /api/slots/:date
```

查询指定日期的号源情况。

**路径参数：**
- `date`: 日期（YYYY-MM-DD）

**查询参数：**
- `department`: 科室名称（可选）

**响应：**
```json
{
  "success": true,
  "data": [
    {
      "slot_id": 1,
      "department": "内科",
      "time": "08:00",
      "total_capacity": 10,
      "remaining_capacity": 7,
      "utilization_rate": 0.3
    }
  ]
}
```

## WebSocket API

### 连接
```
ws://localhost:3000/ws
```

### 客户端 → 服务器

#### 订阅分配进度
```json
{
  "type": "subscribe_progress",
  "date": "2026-05-20"
}
```

#### 订阅分配结果
```json
{
  "type": "subscribe_assignments",
  "date": "2026-05-20"
}
```

### 服务器 → 客户端

#### 分配进度更新
```json
{
  "type": "progress",
  "data": {
    "progress": 0.5,
    "message": "正在处理患者 25/50",
    "current_round": 3
  }
}
```

#### 分配完成通知
```json
{
  "type": "assignment_complete",
  "data": {
    "date": "2026-05-20",
    "total_patients": 50,
    "assigned_patients": 48,
    "fairness_score": 92.3
  }
}
```

#### 实时分配更新
```json
{
  "type": "assignment_update",
  "data": {
    "patient_id": 123,
    "patient_name": "张伟",
    "department": "内科",
    "slot_time": "09:00",
    "wait_time": 30
  }
}
```

## 错误响应

所有 API 错误遵循以下格式：

```json
{
  "success": false,
  "error": {
    "code": "INVALID_DATE",
    "message": "日期格式不正确，应为 YYYY-MM-DD"
  }
}
```

### 错误代码

| 代码 | 说明 |
|------|------|
| INVALID_DATE | 日期格式不正确 |
| DATABASE_ERROR | 数据库错误 |
| ALLOCATION_IN_PROGRESS | 分配正在进行中 |
| NO_DATA | 无数据 |
| INVALID_PARAMETER | 参数无效 |

## CORS 配置

API 服务配置了 CORS，允许所有来源访问：
- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`

## 速率限制

暂无速率限制。请合理使用 API，避免对服务器造成过大压力。

## 认证

当前版本无需认证，后续版本将添加 API Key 认证机制。
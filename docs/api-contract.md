# 总控制台前端接口契约

前端默认请求 `window.MonitorConfig.apiBaseUrl`，当前默认值是 `/api`。如果页面通过 `file://` 打开，或接口不可用，前端会自动切换到 `src/data.js` 中的 Mock 数据。

## 前端配置

```html
<script>
  window.MonitorConfig = {
    apiBaseUrl: "/api",
    mockMode: false,
    requestTimeoutMs: 6000
  };
</script>
```

也可以在浏览器控制台临时调整：

```js
localStorage.setItem("monitor.apiBaseUrl", "http://127.0.0.1:8080/api");
localStorage.setItem("monitor.mockMode", "false");
location.reload();
```

## 1. 获取总控制台数据

```http
GET /api/dashboard?network=online&status=warning&keyword=redis
```

查询参数：

| 参数 | 说明 |
| --- | --- |
| network | `all`、`online`、`offline`，可省略 |
| status | `all`、`healthy`、`warning`、`critical`，可省略 |
| keyword | 搜索关键字，可省略 |

响应：

```json
{
  "sites": [],
  "alerts": [],
  "customMetrics": [],
  "topology": [],
  "topologyLinks": [],
  "serverTime": "2026-05-08T10:00:00+08:00"
}
```

## 2. 平台实例列表

```http
GET /api/sites?network=online&status=critical&keyword=postgres
```

响应：

```json
[
  {
    "id": "school-west",
    "name": "高校客户 D",
    "region": "成都",
    "network": "online",
    "health": 45,
    "status": "critical",
    "lastSeen": "7 分钟前",
    "chain": "业务库连接池耗尽，课程学习受影响",
    "availability": 97.21,
    "components": {
      "nginx": "healthy",
      "tomcat": "critical",
      "spring": "critical",
      "redis": "warning",
      "activemq": "healthy",
      "rocketmq": "healthy",
      "nacos": "healthy",
      "zookeeper": "healthy",
      "xxlJob": "healthy",
      "elasticsearch": "healthy",
      "mysql": "healthy",
      "postgres": "critical"
    }
  }
]
```

## 3. 告警列表

```http
GET /api/alerts?level=critical&keyword=RocketMQ
```

响应：

```json
[
  {
    "id": "AL-2109",
    "level": "critical",
    "site": "高校客户 D",
    "title": "PostgreSQL 活跃连接超过阈值",
    "detail": "连接池等待线程 64，课程学习接口 P95 4.8s。",
    "time": "09:41"
  }
]
```

## 4. 批量确认告警

```http
POST /api/alerts/ack
Content-Type: application/json
```

请求：

```json
{
  "alertIds": ["AL-2108", "AL-2107"]
}
```

响应：

```json
{
  "acknowledged": ["AL-2108", "AL-2107"],
  "acknowledgedAt": "2026-05-08T10:03:00+08:00"
}
```

## 5. 新增自定义指标

```http
POST /api/custom-metrics
Content-Type: application/json
```

请求：

```json
{
  "name": "课程播放成功率",
  "type": "promql",
  "query": "sum(course_play_success_total) / sum(course_play_total)",
  "threshold": "低于 99.5% 告警"
}
```

响应：

```json
{
  "id": "CM-10001",
  "name": "课程播放成功率",
  "owner": "自定义",
  "value": "待采集",
  "trend": "新建",
  "status": "healthy",
  "query": "sum(course_play_success_total) / sum(course_play_total)",
  "type": "promql",
  "threshold": "低于 99.5% 告警"
}
```

## 状态枚举

- 网络模式：`online`、`offline`
- 健康状态：`healthy`、`warning`、`critical`
- 告警等级：`info`、`warning`、`critical`
- 自定义指标类型：`promql`、`sql`、`http`、`script`

# 学习平台监控架构设计

## 目标

总控制台和客户内网控制台使用同一套数据模型。外网可访问的平台向中心上报，中心形成多客户总览；外网不可访问的平台在客户内网部署本地控制台，采集、存储和告警都在客户侧闭环。

## 推荐技术栈

- 总控制台前端：TypeScript + Vue 3 或 React + Vite。当前原型用静态 HTML/CSS/JS，方便在隔离环境直接打开和评审。
- 中心服务：Java 21 + Spring Boot 3。你的业务后端已经是 Tomcat/Spring，团队复用成本最低。
- 采集 Agent：Go。适合做单二进制、低依赖、跨 Linux/Windows 部署，尤其适合客户内网和无外网环境。
- 指标存储：Prometheus 或 VictoriaMetrics。客户侧轻量部署可选 Prometheus，中心多租户聚合建议 VictoriaMetrics。
- 配置与业务元数据：PostgreSQL。记录客户、实例、组件、指标模板、告警规则、通知策略。
- 日志检索：保留 Elasticsearch，用于日志、慢查询、错误堆栈检索，不建议把 ES 当时序指标库。

## 模块划分

1. center-console
   - 多客户总览、实例状态、告警中心、指标模板、自定义指标配置。
   - 只展示允许同步到中心的数据。

2. local-console
   - 部署在客户内网。
   - 无外网环境下提供完整看板、告警和诊断。
   - 有外网时可作为边缘节点向中心同步汇总数据。

3. collector-agent
   - 采集 Nginx、Tomcat、Spring Actuator、Redis、ActiveMQ、RocketMQ、Nacos、ZooKeeper、XXL-JOB、Elasticsearch、MySQL、PostgreSQL。
   - 支持端口探测、HTTP 探测、JMX、SQL 探测、Prometheus Exporter 拉取、脚本探测。

4. metric-gateway
   - 统一接收 Agent 上报。
   - 做租户鉴权、数据压缩、限流、标签标准化。
   - 网络不可达时由 local-console 直接接收。

5. alert-engine
   - 规则计算、静默、升级、确认、恢复通知。
   - 支持系统规则和自定义业务规则。

6. custom-metric
   - 指标模板、PromQL 表达式、SQL 检查、HTTP 检查、脚本检查。
   - 每个指标携带租户、环境、组件、严重级别、阈值和恢复条件。

## 常规监控项

- 主机：CPU、内存、磁盘、网络、进程存活、时间同步。
- Nginx：端口、状态码、QPS、连接数、上游错误、证书过期。
- Tomcat/Spring：JVM、线程池、GC、接口 P95/P99、错误率、Actuator 健康状态。
- Redis：连接数、内存、命中率、慢查询、主从复制、过期键。
- ActiveMQ/RocketMQ：Broker 状态、队列积压、消费延迟、失败重试。
- Nacos/ZooKeeper：节点存活、Leader、连接数、配置发布状态。
- XXL-JOB：调度中心存活、执行器在线、任务失败率、触发积压。
- Elasticsearch：集群状态、分片、查询延迟、磁盘水位。
- MySQL：Nacos/XXL 库连接、慢查询、复制、锁等待。
- PostgreSQL：连接池、慢 SQL、锁等待、TPS、缓存命中率、表膨胀。

## 部署形态

```mermaid
flowchart LR
  subgraph Center["中心侧"]
    C1["总控制台"]
    C2["中心 API"]
    C3["时序库"]
    C4["告警引擎"]
    C1 --> C2 --> C3
    C2 --> C4
  end

  subgraph Online["外网可达客户"]
    A1["Agent"]
    A2["学习平台组件"]
    A1 --> A2
    A1 --> C2
  end

  subgraph Offline["外网不可达客户"]
    L1["内网控制台"]
    L2["本地 API"]
    L3["本地时序库"]
    L4["Agent"]
    L4 --> L2 --> L3
    L1 --> L2
  end
```

## 数据模型建议

- tenant：客户租户。
- environment：生产、预发、测试等环境。
- site_instance：一个客户的一套学习平台。
- component_instance：Nginx、Tomcat、Redis 等组件实例。
- metric_definition：指标定义，区分系统指标和自定义指标。
- metric_sample：时序样本，落到 Prometheus/VictoriaMetrics。
- alert_rule：告警规则。
- alert_event：告警事件。

核心标签建议固定为：

```text
tenant_id, site_id, env, component, instance, network_mode, region, severity
```

## 自定义指标设计

自定义指标不要只做脚本执行，建议支持四类：

- PromQL：基于已有采集指标组合计算。
- SQL：查询 PostgreSQL/MySQL 中的业务状态。
- HTTP：探测业务接口返回码、字段、耗时。
- Script：客户特有检查，必须做超时、权限和输出格式限制。

统一输出：

```json
{
  "name": "course_play_success_rate",
  "value": 99.72,
  "unit": "%",
  "status": "healthy",
  "labels": {
    "tenant_id": "tenant-a",
    "component": "business"
  },
  "observed_at": "2026-05-08T09:42:00+08:00"
}
```

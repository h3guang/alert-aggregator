# Alert Aggregator - SOC告警聚合降噪系统

日均告警从 **10万条 → 2000个事件**（降噪98%），高危响应 **小时级 → 分钟级**。

## 核心功能

- **告警聚合**：相同IP/Pod/规则 → 5分钟窗口合并为1个事件
- **智能升级**：50次+ → HIGH，100次+ → CRITICAL
- **上下文补全**：自动补齐 Owner/Team

## 踩过的坑

- AlertKey 用指针导致匹配不上 → 改值类型解决
- 聚合窗口结束前告警丢失 → 加 Flush 定时任务兜底

## License

MIT
## 架构图

```mermaid
flowchart LR
    A[("Kafka<br/>告警源")] --> B["聚合器 (Go)"]
    B --> C[("Redis<br/>去重缓存")]
    B --> D["输出"]
    D --> E[("文件")]
    D --> F[("Webhook")]
    
    style A fill:#ff6b6b,color:#fff
    style B fill:#4ecdc4,color:#fff
    style C fill:#ffe66d,color:#333
    style D fill:#a8e6cf,color:#333
    style E fill:#74b9ff,color:#fff
    style F fill:#74b9ff,color:#fff







# DNSense Architecture

## 概述

DNSense 是一个模块化的 DNS 测试和管理工具,采用 TDD 开发方法,使用 Go 语言和 Fyne UI 框架构建。

## 技术栈

- **语言**: Go 1.22+
- **UI 框架**: Fyne v2
- **DNS 库**: miekg/dns
- **平台**: macOS (优先), 后续支持 Windows/Linux
- **测试**: Go testing, 覆盖率 > 40%

## 模块架构

```
dnsense/
├── cmd/dnsense/           # 应用入口
│   └── main.go
├── internal/
│   ├── config/            # 配置管理
│   │   └── config.go      # 默认配置和路径
│   ├── probe/             # DNS 探测核心
│   │   ├── model.go       # 数据模型
│   │   ├── query.go       # DNS 查询实现
│   │   ├── aggregator.go  # 统计聚合
│   │   └── *_test.go      # 单元测试
│   ├── recommend/         # 推荐引擎
│   │   ├── scorer.go      # 评分算法
│   │   └── scorer_test.go # 测试
│   ├── systemdns/         # 系统 DNS 适配
│   │   ├── macos.go       # macOS 实现
│   │   └── snapshot.go    # 快照管理
│   └── ui/                # 用户界面
│       ├── app.go         # 应用主入口
│       ├── theme.go       # 毛玻璃主题
│       ├── card.go        # 自定义组件
│       ├── tests_tab.go   # 测试页面
│       ├── analysis_tab.go # 分析页面
│       └── system_tab.go  # 系统页面
├── docs/                  # 文档
├── Makefile              # 构建脚本
└── go.mod                # 依赖管理
```

## 核心模块详解

### 1. probe - DNS 探测模块

**职责**: 执行 DNS 查询、收集性能指标、聚合统计数据

**关键组件**:

- `DNSServer`: DNS 服务器模型（地址、名称、备注）
- `TestTarget`: 测试目标（域名、类型、权重）
- `ProbeResult`: 单次查询结果（RTT、成功状态、TCP 回退）
- `ServerStats`: 服务器聚合统计（成功率、P50/P95、抖动）

**核心函数**:

```go
// 单次 DNS 查询
QueryDNS(server DNSServer, domain string, qtype string, timeout time.Duration) ProbeResult

// 批量并发查询
BatchQuery(servers []DNSServer, domains []string, qtype string, timeout time.Duration, rounds int) []ProbeResult

// 按服务器聚合统计
AggregateByServer(results []ProbeResult) map[string]ServerStats
```

**测试策略**:

- UDP 优先,超时后自动回退到 TCP
- 并发查询,每个 server × domain × round 组合独立 goroutine
- 统计 P50/P95/avg/jitter/success rate/TCP fallback rate
- 支持 NXDOMAIN 测试（反缓存）

### 2. recommend - 推荐引擎

**职责**: 基于测试结果计算评分,生成 DNS 推荐

**评分算法**:

```
Score = 100 - (w1*P95_normalized + w2*jitter_normalized + w3*failure_penalty + w4*tcp_penalty)

其中:
- w1, w2, w3, w4 为可调权重
- P95_normalized: 归一化的 P95 延迟
- jitter_normalized: 归一化的抖动
- failure_penalty: 失败率惩罚
- tcp_penalty: TCP 回退惩罚
```

**权重配置**:

- `Latency` (0.4): 延迟敏感度
- `Stability` (0.5): 稳定性敏感度
- `Locality` (0.1): 本地化偏好（预留）

**输出**:

- Top 3 推荐（Primary/Secondary/Tertiary）
- 每个推荐包含评分和理由

### 3. systemdns - 系统集成

**职责**: 读取和设置系统 DNS 配置（平台相关）

**macOS 实现**:

使用 `networksetup` 和 `scutil` 命令:

```bash
# 列出网络服务
networksetup -listallnetworkservices

# 获取 DNS
networksetup -getdnsservers "Wi-Fi"

# 设置 DNS
networksetup -setdnsservers "Wi-Fi" 1.1.1.1 8.8.8.8

# 查看当前 DNS
scutil --dns
```

**快照功能**:

- `CaptureSnapshot()`: 保存当前所有服务的 DNS 配置
- `SaveSnapshot()`: 写入 JSON 文件
- `LoadSnapshot()`: 从文件读取
- `RestoreSnapshot()`: 恢复配置

**权限要求**: 需要管理员权限（sudo）

### 4. ui - 用户界面

**设计理念**: 毛玻璃风格（Glass-morphism）

**主题特性**:

- 半透明背景 (alpha: 180-230)
- 圆角卡片 (radius: 12px)
- 细边框高光 (1px, alpha: 46)
- macOS 系统蓝 (#0A84FF)
- 状态指示器（绿/黄/红）

**页面结构**:

1. **Tests Tab**:

   - 左侧: 服务器列表（30% 宽度）
   - 右侧: 测试控制 + 结果表格（70% 宽度）

2. **Analysis Tab**:

   - 权重滑块（顶部）
   - 推荐卡片（主/备/次备）
   - 应用按钮

3. **System DNS Tab**:
   - 网络服务列表
   - DNS 配置表单
   - 操作按钮（应用/恢复/快照）

**自定义组件**:

- `Card`: 毛玻璃卡片容器
- `StatusIndicator`: 状态圆点（12px）
- `GlassTheme`: 自定义主题

## 数据流

```
用户操作 → UI 事件
    ↓
Tests Tab: 配置测试参数
    ↓
probe.BatchQuery() → 并发 DNS 查询
    ↓
probe.AggregateByServer() → 统计聚合
    ↓
UI 更新结果表格
    ↓
Analysis Tab: 查看结果
    ↓
recommend.ScoreServers() → 计算评分
    ↓
recommend.GenerateRecommendation() → 生成推荐
    ↓
UI 显示 Top 3
    ↓
System DNS Tab: 应用推荐
    ↓
systemdns.SetNameServers() → 设置系统 DNS
    ↓
systemdns.CaptureSnapshot() → 保存快照
```

## 并发模型

### DNS 查询并发

```go
// 每个 server × domain × round 组合启动一个 goroutine
for _, server := range servers {
    for _, domain := range domains {
        for round := 1; round <= rounds; round++ {
            go func(srv, dom, r) {
                result := QueryDNS(srv, dom, qtype, timeout)
                resultChan <- result
            }(server, domain, round)
        }
    }
}
```

**优势**:

- 最大化并发,缩短总测试时间
- 独立失败,不影响其他查询
- 通过 channel 安全收集结果

**注意事项**:

- 控制并发数避免资源耗尽
- 超时机制防止 goroutine 泄漏

## 测试策略

### 单元测试

- `probe`: 固定超时、模拟响应的集成测试
- `recommend`: 基准数据快照的一致性测试
- `systemdns`: 命令解析单测 + macOS 环境集成测试（CI 可跳过）

### 覆盖率目标

- `probe`: > 45%
- `recommend`: > 80%
- 整体: > 40%

## 扩展性设计

### 平台适配

通过 build tags 实现平台特定代码:

```go
//go:build darwin
package systemdns
// macOS 实现
```

未来可添加:

- `systemdns_windows.go`
- `systemdns_linux.go`

### 配置持久化

预留配置文件支持:

```yaml
# ~/.config/dnsense/config.yaml
servers:
  - address: 1.1.1.1
    name: Cloudflare
domains:
  - apple.com
  - cloudflare.com
policy:
  rounds: 10
  timeout: 2s
  concurrency: 4
```

### 历史数据

预留数据库支持（Badger/SQLite）:

- 存储历史测试结果
- 生成趋势图
- 时间序列分析

## 性能考虑

- **内存**: 每次测试约 1-5 MB（取决于服务器和轮次数）
- **CPU**: 并发查询,多核利用率高
- **网络**: UDP 优先,减少 TCP 握手开销
- **UI**: Fyne 原生渲染,60 FPS 流畅

## 安全性

- 不存储敏感信息
- 快照文件权限 0644
- 系统 DNS 修改需显式用户授权
- 不自动执行需要 sudo 的操作

## 未来规划

1. **功能增强**:

   - 自定义域名列表
   - DoH/DoT 支持
   - DNS 劫持/污染检测
   - CDN 亲和性测试

2. **平台支持**:

   - Windows DNS 管理
   - Linux systemd-resolved 集成

3. **数据分析**:

   - 历史趋势图
   - 时段分析
   - 自动定时测试

4. **UI 增强**:
   - 暗色模式完善
   - 动画效果
   - 国际化（i18n）

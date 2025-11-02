# DNS Scout Quick Start Guide

## 快速开始

### 1. 安装依赖

```bash
# 确保已安装 Go 1.22+
go version

# 克隆项目
cd dnsense

# 下载依赖
go mod download
```

### 2. 运行应用

```bash
# 开发模式运行
make dev

# 或直接运行
go run ./cmd/dnsense
```

### 3. 使用流程

#### 步骤 1: 测试 DNS 服务器

1. 打开 **Tests** 标签页
2. 查看预置的 DNS 服务器列表（路由器、AliDNS、DNSPod、Cloudflare、Google）
3. 可选：点击 **Add** 添加自定义 DNS 服务器
4. 配置测试参数：
   - Rounds: 测试轮次（默认 10）
   - Timeout: 超时时间（默认 2 秒）
   - Concurrency: 并发数（默认 4）
5. 点击 **▶ Start Test** 开始测试
6. 查看结果表格，包含：
   - Success: 成功率
   - Avg: 平均延迟
   - P50/P95: 延迟分位数
   - Jitter: 抖动

#### 步骤 2: 查看推荐

1. 测试完成后，切换到 **Analysis** 标签页
2. 调整评分权重（可选）：
   - Latency: 延迟权重
   - Stability: 稳定性权重
   - Locality: 本地化权重
3. 点击 **🔄 Recalculate** 重新计算
4. 查看 Top 3 推荐：
   - 🥇 Primary: 主 DNS
   - 🥈 Backup: 备用 DNS
   - 🥉 Tertiary: 第三备选
5. 每个推荐包含评分和详细理由

#### 步骤 3: 应用到系统（macOS）

1. 切换到 **System DNS** 标签页
2. 点击 **🔄 Refresh** 查看当前网络服务
3. 点击 **💾 Create Snapshot** 创建配置备份（推荐）
4. 在 DNS Configuration 区域：
   - 手动输入 DNS 地址，或
   - 点击 **Load from Recommendation** 加载推荐配置
5. 点击 **✓ Apply** 应用配置
   - ⚠️ 需要管理员权限
   - 首次运行可能需要 `sudo`
6. 如需恢复：点击 **↶ Restore Backup**

## 常见问题

### Q: 测试失败或超时？

A: 检查：
- 网络连接是否正常
- 防火墙是否阻止 DNS 查询（UDP/TCP 53 端口）
- 增加 Timeout 值

### Q: 无法应用系统 DNS 设置？

A: 
- 确保在 macOS 系统上运行
- 使用管理员权限：`sudo ./bin/dnsscout`
- 检查网络服务名称是否正确

### Q: 如何添加自定义测试域名？

A: 当前版本使用固定域名集合（apple.com, cloudflare.com, bilibili.com, qq.com）。自定义域名功能将在后续版本添加。

### Q: 推荐结果不理想？

A: 尝试：
- 增加测试轮次（Rounds）以获得更准确的统计
- 调整评分权重以匹配你的需求
- 在不同时间段多次测试

## 高级用法

### 命令行测试

```bash
# 运行单元测试
make test

# 查看测试覆盖率
go test ./... -cover

# 运行特定包的测试
go test -v ./internal/probe
```

### 构建和打包

```bash
# 构建二进制
make build

# 打包 macOS 应用
make package

# 清理构建产物
make clean
```

### 配置文件位置

- 配置目录: `~/.config/dnsscout/`
- 快照文件: `~/.config/dnsscout/snapshot.json`

## 下一步

- 阅读完整文档: [README.md](../README.md)
- 查看架构设计: [ARCHITECTURE.md](./ARCHITECTURE.md)
- 贡献代码: [CONTRIBUTING.md](./CONTRIBUTING.md)

# Quick Start Guide

## 安装依赖

```bash
cd frontend
npm install
```

## 开发模式

```bash
npm run dev
```

浏览器访问：`http://localhost:5173`

## 项目结构概览

```
frontend/
├── src/
│   ├── components/
│   │   ├── ui/              # 可复用 UI 组件
│   │   ├── TestsTab.tsx     # 测试页面
│   │   ├── AnalysisTab.tsx  # 分析页面
│   │   └── SystemTab.tsx    # 系统设置页面
│   ├── types/               # TypeScript 类型定义
│   ├── App.tsx              # 主应用
│   └── index.css            # 全局样式
└── package.json
```

## 核心功能

### 1. Tests Tab - DNS 测试

- 添加/删除 DNS 服务器
- 配置测试参数（轮次、超时、并发）
- 查看实时测试结果
- 迷你图表显示延迟趋势

### 2. Analysis Tab - 智能分析

- 调整评分权重
- 查看 Top 3 推荐
- 详细指标与理由
- 一键应用到系统

### 3. System DNS Tab - 系统设置

- 查看网络服务
- 配置 DNS 服务器
- 创建/恢复快照
- 管理员权限提示

## 自定义主题

编辑 `src/index.css` 中的 CSS 变量：

```css
:root {
  --primary: #0a84ff;        /* 主色调 */
  --success: #34c759;        /* 成功状态 */
  --warning: #ff9500;        /* 警告状态 */
  --danger: #ff3b30;         /* 危险状态 */
}
```

## 添加新组件

1. 在 `src/components/ui/` 创建组件文件
2. 使用 `GlassCard` 作为容器
3. 遵循设计系统规范（见 `DESIGN.md`）
4. 导出到 `src/components/ui/index.ts`

示例：

```tsx
import type { ReactNode } from "react";

interface MyComponentProps {
  children: ReactNode;
}

export default function MyComponent({ children }: MyComponentProps) {
  return (
    <div className="backdrop-blur-xl bg-white/50 dark:bg-gray-900/50 rounded-xl p-4">
      {children}
    </div>
  );
}
```

## 常见问题

### Q: 如何切换暗色模式？

A: 点击右上角的月亮/太阳图标。

### Q: 如何修改渐变背景？

A: 编辑 `src/index.css` 中的 `body` 样式：

```css
body {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}
```

### Q: 如何添加新的 Tab？

A: 在 `App.tsx` 中：

1. 添加新的 Tab 类型
2. 在 `tabs` 数组中添加配置
3. 在渲染部分添加条件渲染
4. 创建对应的 Tab 组件

### Q: 毛玻璃效果不明显？

A: 确保：
- 使用了 `backdrop-blur-xl` 类
- 背景有半透明度（如 `bg-white/50`）
- 父元素有背景色或图片

## 构建生产版本

```bash
npm run build
```

输出目录：`dist/`

## 与 Wails 集成

前端通过 Wails 生成的绑定与 Go 后端通信：

```tsx
import { StartTest } from "./wailsjs/go/main/App";

// 调用后端方法
const result = await StartTest(config);
```

## 性能优化建议

1. **懒加载**：使用 `React.lazy()` 加载大组件
2. **Memo 化**：对复杂组件使用 `React.memo()`
3. **虚拟滚动**：长列表使用虚拟滚动库
4. **减少重渲染**：合理使用 `useMemo` 和 `useCallback`

## 调试技巧

### React DevTools

安装浏览器扩展查看组件树和状态。

### Vite 热更新

修改代码后自动刷新，保留状态。

### 控制台日志

```tsx
console.log("Debug:", { state, props });
```

## 下一步

- 阅读 `DESIGN.md` 了解设计系统
- 查看 `README.md` 了解完整文档
- 探索 `src/components/` 学习组件实现
- 根据需求定制功能

## 获取帮助

- 查看源码注释
- 参考 Tailwind CSS 文档
- 参考 Lucide React 图标库
- 参考 Wails 官方文档

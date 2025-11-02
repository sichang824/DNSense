# DNSense Frontend

现代化的 DNS 测试与分析工具前端界面，采用毛玻璃风格设计。

## 技术栈

- **React 19** - UI 框架
- **TypeScript** - 类型安全
- **Vite (Rolldown)** - 构建工具
- **Tailwind CSS v4** - 样式框架
- **Lucide React** - 图标库
- **Wails** - 桌面应用框架

## 设计特点

### 毛玻璃效果 (Glassmorphism)
- 半透明背景 + 模糊效果
- 柔和的边框高光
- 渐变背景与阴影
- 支持亮色/暗色主题

### 现代化交互
- 流畅的动画过渡
- 悬停状态反馈
- 响应式布局
- 直观的视觉层次

## 项目结构

```
src/
├── components/
│   ├── ui/                    # 基础 UI 组件
│   │   ├── GlassCard.tsx     # 毛玻璃卡片容器
│   │   ├── Button.tsx        # 按钮组件
│   │   ├── StatusIndicator.tsx # 状态指示器
│   │   ├── Sparkline.tsx     # 迷你图表
│   │   ├── ProgressRing.tsx  # 进度环
│   │   ├── Toast.tsx         # 通知提示
│   │   └── Modal.tsx         # 对话框
│   ├── TestsTab.tsx          # 测试页面
│   ├── AnalysisTab.tsx       # 分析页面
│   ├── SystemTab.tsx         # 系统设置页面
│   └── AddServerModal.tsx    # 添加服务器对话框
├── App.tsx                    # 主应用组件
├── index.css                  # 全局样式与主题
└── main.tsx                   # 应用入口

## 核心组件

### GlassCard
毛玻璃风格的卡片容器，支持悬停效果。

```tsx
<GlassCard hover className="p-6">
  <h2>Content</h2>
</GlassCard>
```

### Button
多变体按钮组件，支持加载状态和图标。

```tsx
<Button 
  variant="primary" 
  size="lg" 
  icon={<Play />}
  loading={isLoading}
>
  Start Test
</Button>
```

### StatusIndicator
带动画的状态指示器。

```tsx
<StatusIndicator status="online" size="md" />
```

### Sparkline
轻量级迷你图表，用于显示趋势。

```tsx
<Sparkline data={[10, 12, 11, 13]} width={80} height={24} />
```

## 页面功能

### Tests Tab
- DNS 服务器管理（增删改查）
- 测试参数配置（轮次、超时、并发）
- 实时测试进度
- 结果表格与可视化

### Analysis Tab
- 评分权重调整（延迟、稳定性、本地化）
- Top 3 推荐展示
- 详细指标与理由
- 一键应用到系统

### System DNS Tab
- 网络服务列表
- DNS 配置管理
- 快照与恢复
- 权限管理

## 开发指南

### 启动开发服务器

```bash
npm run dev
```

### 构建生产版本

```bash
npm run build
```

### 代码检查

```bash
npm run lint
```

## 样式规范

### 颜色变量

```css
--primary: #0a84ff        /* 主色调 */
--success: #34c759        /* 成功状态 */
--warning: #ff9500        /* 警告状态 */
--danger: #ff3b30         /* 危险状态 */
```

### 间距系统
基于 8px 网格：8, 16, 24, 32, 40, 48...

### 圆角
- 卡片：12px
- 按钮：8px
- 输入框：8px

### 阴影
- 卡片：`shadow-lg`
- 悬停：`shadow-2xl`
- 按钮：`shadow-lg`

## 动画效果

- **淡入**：`fade-in` (300ms)
- **滑入**：`slide-in-from-top` (300ms)
- **缩放**：`zoom-in` (200ms)
- **悬停**：`hover:scale-[1.02]` (300ms)

## 响应式设计

- **最小宽度**：1024px
- **推荐宽度**：1280px+
- **断点**：
  - < 1200px：侧边栏收起
  - < 900px：表格列自适应

## 暗色模式

通过 `dark:` 前缀自动适配：

```tsx
className="bg-white/50 dark:bg-gray-900/50"
```

## 与后端集成

使用 Wails 生成的绑定：

```tsx
import { probe } from "./wailsjs/go/models";
```

## 最佳实践

1. **组件拆分**：保持组件单一职责
2. **类型安全**：充分利用 TypeScript
3. **性能优化**：使用 React.memo 和 useMemo
4. **可访问性**：添加适当的 ARIA 属性
5. **代码风格**：遵循 ESLint 规则

---

This template provides a minimal setup to get React working in Vite with HMR and some ESLint rules.

Currently, two official plugins are available:

- [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react) uses [Babel](https://babeljs.io/) (or [oxc](https://oxc.rs) when used in [rolldown-vite](https://vite.dev/guide/rolldown)) for Fast Refresh
- [@vitejs/plugin-react-swc](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react-swc) uses [SWC](https://swc.rs/) for Fast Refresh

## React Compiler

The React Compiler is not enabled on this template because of its impact on dev & build performances. To add it, see [this documentation](https://react.dev/learn/react-compiler/installation).

## Expanding the ESLint configuration

If you are developing a production application, we recommend updating the configuration to enable type-aware lint rules:

```js
export default defineConfig([
  globalIgnores(['dist']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      // Other configs...

      // Remove tseslint.configs.recommended and replace with this
      tseslint.configs.recommendedTypeChecked,
      // Alternatively, use this for stricter rules
      tseslint.configs.strictTypeChecked,
      // Optionally, add this for stylistic rules
      tseslint.configs.stylisticTypeChecked,

      // Other configs...
    ],
    languageOptions: {
      parserOptions: {
        project: ['./tsconfig.node.json', './tsconfig.app.json'],
        tsconfigRootDir: import.meta.dirname,
      },
      // other options...
    },
  },
])
```

You can also install [eslint-plugin-react-x](https://github.com/Rel1cx/eslint-react/tree/main/packages/plugins/eslint-plugin-react-x) and [eslint-plugin-react-dom](https://github.com/Rel1cx/eslint-react/tree/main/packages/plugins/eslint-plugin-react-dom) for React-specific lint rules:

```js
// eslint.config.js
import reactX from 'eslint-plugin-react-x'
import reactDom from 'eslint-plugin-react-dom'

export default defineConfig([
  globalIgnores(['dist']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      // Other configs...
      // Enable lint rules for React
      reactX.configs['recommended-typescript'],
      // Enable lint rules for React DOM
      reactDom.configs.recommended,
    ],
    languageOptions: {
      parserOptions: {
        project: ['./tsconfig.node.json', './tsconfig.app.json'],
        tsconfigRootDir: import.meta.dirname,
      },
      // other options...
    },
  },
])
```

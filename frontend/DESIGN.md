# DNSense Design System

## 设计理念

DNSense 采用现代化的毛玻璃风格（Glassmorphism），营造轻盈、透明、层次分明的视觉体验。

## 视觉风格

### 毛玻璃效果

```css
backdrop-blur-xl              /* 背景模糊 */
bg-white/50                   /* 半透明白色 */
border border-white/20        /* 柔和边框 */
shadow-lg                     /* 柔和阴影 */
```

### 渐变背景

主背景使用紫色渐变，营造科技感：

```css
background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
```

## 颜色系统

### 主色调

| 颜色 | 值 | 用途 |
|------|-----|------|
| Primary | `#0a84ff` | 主要操作、链接、选中状态 |
| Success | `#34c759` | 成功状态、在线指示 |
| Warning | `#ff9500` | 警告状态、慢速指示 |
| Danger | `#ff3b30` | 错误状态、离线指示 |

### 中性色

| 颜色 | 亮色模式 | 暗色模式 |
|------|----------|----------|
| 背景 | `rgba(255,255,255,0.7)` | `rgba(30,30,30,0.7)` |
| 卡片 | `rgba(255,255,255,0.5)` | `rgba(50,50,50,0.6)` |
| 文字 | `#1f2937` | `#f9fafb` |
| 次要文字 | `#6b7280` | `#9ca3af` |

## 排版

### 字体

- **系统字体栈**：`-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif`
- **等宽字体**：用于 IP 地址、代码等

### 字号

| 用途 | 大小 | 行高 |
|------|------|------|
| 标题 | 18px | 1.5 |
| 正文 | 14px | 1.5 |
| 小字 | 12px | 1.4 |
| 标签 | 11px | 1.3 |

### 字重

- **Regular (400)**：正文
- **Medium (500)**：标签、次要标题
- **Semibold (600)**：标题、按钮
- **Bold (700)**：数字、强调

## 间距系统

基于 8px 网格：

```
4px  → gap-1, p-1
8px  → gap-2, p-2
12px → gap-3, p-3
16px → gap-4, p-4
24px → gap-6, p-6
32px → gap-8, p-8
```

## 圆角

| 元素 | 圆角 |
|------|------|
| 卡片 | 12px (`rounded-xl`) |
| 按钮 | 8px (`rounded-lg`) |
| 输入框 | 8px (`rounded-lg`) |
| 标签 | 9999px (`rounded-full`) |

## 阴影

```css
/* 卡片 */
shadow-lg: 0 10px 15px -3px rgba(0, 0, 0, 0.1)

/* 悬停 */
shadow-2xl: 0 25px 50px -12px rgba(0, 0, 0, 0.25)

/* 按钮 */
shadow-lg + drop-shadow
```

## 动画

### 过渡时间

- **快速**：150ms - 小元素状态变化
- **标准**：200ms - 按钮、链接悬停
- **流畅**：300ms - 卡片、模态框
- **缓慢**：500ms - 页面切换

### 缓动函数

```css
transition-all       /* 默认 cubic-bezier(0.4, 0, 0.2, 1) */
ease-in-out         /* 进出缓动 */
```

### 关键帧动画

```css
/* 淡入 */
@keyframes fade-in {
  from { opacity: 0; }
  to { opacity: 1; }
}

/* 滑入 */
@keyframes slide-in-from-top {
  from { transform: translateY(-100%); opacity: 0; }
  to { transform: translateY(0); opacity: 1; }
}

/* 缩放 */
@keyframes zoom-in {
  from { transform: scale(0.95); opacity: 0; }
  to { transform: scale(1); opacity: 1; }
}
```

## 组件规范

### 按钮

**尺寸**

- Small: `px-3 py-1.5 text-sm`
- Medium: `px-4 py-2 text-base`
- Large: `px-6 py-3 text-lg`

**变体**

- Primary: 主色背景，白色文字
- Secondary: 半透明背景，毛玻璃效果
- Danger: 红色背景，白色文字
- Ghost: 透明背景，悬停显示

### 输入框

```css
px-4 py-2
rounded-lg
bg-white/50 dark:bg-gray-800/50
border border-white/30
focus:border-[var(--primary)]
focus:ring-2 focus:ring-[var(--primary)]/20
```

### 卡片

```css
backdrop-blur-xl
bg-white/50 dark:bg-gray-900/50
border border-white/20
rounded-xl
shadow-lg
```

### 状态指示器

- 🟢 在线：绿色 + 脉冲动画
- 🟡 慢速：黄色 + 脉冲动画
- 🔴 离线：红色 + 脉冲动画

## 布局

### 窗口结构

```
┌─────────────────────────────────┐
│ Title Bar (52px)                │ ← 可拖拽区域
├─────────────────────────────────┤
│ Tab Navigation (56px)           │
├─────────────────────────────────┤
│                                 │
│ Content Area (flex-1)           │
│                                 │
└─────────────────────────────────┘
```

### 网格系统

- **2 列**：侧边栏 + 主内容 (30% / 70%)
- **3 列**：配置项均分
- **间距**：16px (`gap-4`)

## 响应式

### 断点

```css
< 900px  → 隐藏次要列
< 1200px → 侧边栏收起
≥ 1280px → 最佳体验
```

### 最小尺寸

- 宽度：1024px
- 高度：768px

## 可访问性

### 对比度

- 正文文字：至少 4.5:1
- 大字号：至少 3:1
- 交互元素：明确的视觉反馈

### 键盘导航

- Tab 键顺序合理
- Focus 状态清晰
- 支持快捷键

### 屏幕阅读器

- 语义化 HTML
- ARIA 标签
- 描述性文本

## 暗色模式

### 自动切换

```tsx
const [darkMode, setDarkMode] = useState(false);
<div className={darkMode ? "dark" : ""}>
```

### 颜色映射

| 元素 | 亮色 | 暗色 |
|------|------|------|
| 背景 | `bg-white/70` | `bg-gray-900/70` |
| 卡片 | `bg-white/50` | `bg-gray-900/50` |
| 文字 | `text-gray-900` | `text-white` |
| 边框 | `border-white/20` | `border-white/10` |

## 图标

使用 **Lucide React**：

```tsx
import { Activity, TrendingUp, Settings } from "lucide-react";

<Activity className="w-5 h-5" />
```

### 尺寸

- 小：16px (`w-4 h-4`)
- 中：20px (`w-5 h-5`)
- 大：24px (`w-6 h-6`)

## 数据可视化

### 迷你图表 (Sparkline)

- 宽度：80px
- 高度：24px
- 线宽：2px
- 颜色：主色调

### 进度条

- 高度：8px
- 圆角：9999px
- 动画：300ms 过渡

### 进度环

- 尺寸：120px
- 线宽：8px
- 动画：圆周进度

## 最佳实践

1. **保持一致性**：使用设计系统定义的值
2. **层次分明**：通过大小、颜色、间距建立视觉层次
3. **性能优先**：避免过度使用模糊和阴影
4. **可访问性**：确保足够的对比度和可操作性
5. **响应式**：适配不同屏幕尺寸

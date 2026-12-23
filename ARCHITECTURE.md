# Pi Desktop — 纯 Go + MyGo 原生 Windows 桌面端架构契约

## 1. 模块划分
- `internal/pi`：Windows 下定位并无黑窗启动 `pi --mode rpc` 子进程，管理生命周期（退出清理）、NDJSON 双向通信、流式指标（TTFT / token/s / cacheHit）与 Extension UI Bridge（confirm/select/input/editor/notify）。
- `internal/session`：异步增量扫描 `~/.pi/agent/sessions/*.jsonl`，维护会话元索引（置顶、未读、归档、重命名、Fork）、项目列表（含绝对路径、手动/名称排序、会话拖入归属）、7/30/90/总计 Token 热力图聚合、Git Worktree 隔离分支与文件变更 Diff 汇总。
- `internal/config`：共享读写 `~/.pi/agent/models.json`、`mcp.json`、`extensions`、`skills`、`ProjectTrustStore`，以及桌面端独立配置 `desktop-settings.json`（快捷键、主题、语言、工具预设、codemode、统一 MCP exposure）；集成 `memlog.exe` 进行历史原文检索与睡眠巩固。
- `internal/ui`：基于 `github.com/egoist/mygo/ui` 实现完全对标 `UI_SPEC.md` 的 Nova 极简高级原生界面（含全量自绘控件、中英双语 i18n、按钮 Tooltip + 快捷键联动）。
- `main.go`：MyGo 窗口入口、菜单与快捷键全局注册。

## 2. 编码约束
- 线性控制流、高内聚低耦合、强类型、无 Mock（集成测试真实文件与进程）。
- 启动零阻塞：UI 先渲染缓存，后台 goroutine 增量扫描会话与项目目录。

## 3. 启动性能与模型发现硬性约束
- **零开屏动画**：禁止 Splash Screen，进程启动直接渲染主窗口。
- **缓存优先 + 后台增量扫描**：启动首帧直接读取本地缓存索引秒出项目与会话列表；后台 goroutine 异步扫描 `~/.pi/agent/sessions` 与项目目录并增量更新缓存，绝不阻塞 UI 线程。
- **模型自动发现与原生思考标注**：启动时后台同步 `~/.pi/agent/models.json` 与 `pi --list-models` 真实可用模型，清晰区分来源（本机发现 / 手动添加）；添加模型表单中明确标注「原生思考」开关。

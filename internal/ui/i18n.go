package ui

import (
	"fmt"
	"sort"
	"strings"
)

// Supported UI languages.
const (
	LanguageSimplifiedChinese = "zh-CN"
	LanguageEnglish           = "en"

	LangZHCN = LanguageSimplifiedChinese
	LangEN   = LanguageEnglish

	DefaultLanguage = LanguageSimplifiedChinese
)

// SupportedLanguages lists every language the interface ships with.
var SupportedLanguages = []string{LanguageSimplifiedChinese, LanguageEnglish}

// localizedPhrase keeps the two translations of one message together so a
// key can never exist in only one language.
type localizedPhrase struct {
	zh string
	en string
}

// phrases is the complete UI dictionary. Keys identify actions, labels,
// placeholders, settings, tooltips, notifications and errors.
var phrases = map[string]localizedPhrase{
	// General.
	"appName":      {"Pi Desktop", "Pi Desktop"},
	"ok":           {"确定", "OK"},
	"cancel":       {"取消", "Cancel"},
	"close":        {"关闭", "Close"},
	"save":         {"保存", "Save"},
	"saveChanges":  {"保存更改", "Save Changes"},
	"delete":       {"删除", "Delete"},
	"edit":         {"编辑", "Edit"},
	"rename":       {"重命名", "Rename"},
	"copy":         {"复制", "Copy"},
	"paste":        {"粘贴", "Paste"},
	"cut":          {"剪切", "Cut"},
	"undo":         {"撤销", "Undo"},
	"redo":         {"重做", "Redo"},
	"retry":        {"重试", "Retry"},
	"refresh":      {"刷新", "Refresh"},
	"loading":      {"加载中…", "Loading…"},
	"search":       {"搜索", "Search"},
	"add":          {"添加", "Add"},
	"remove":       {"移除", "Remove"},
	"create":       {"创建", "Create"},
	"open":         {"打开", "Open"},
	"browse":       {"浏览…", "Browse…"},
	"more":         {"更多", "More"},
	"back":         {"返回", "Back"},
	"next":         {"下一步", "Next"},
	"previous":     {"上一步", "Previous"},
	"done":         {"完成", "Done"},
	"apply":        {"应用", "Apply"},
	"reset":        {"重置", "Reset"},
	"enable":       {"启用", "Enable"},
	"disable":      {"停用", "Disable"},
	"enabled":      {"已启用", "Enabled"},
	"disabled":     {"已停用", "Disabled"},
	"none":         {"无", "None"},
	"default":      {"默认", "Default"},
	"custom":       {"自定义", "Custom"},
	"optional":     {"可选", "Optional"},
	"required":     {"必填", "Required"},
	"confirm":      {"确认", "Confirm"},
	"warning":      {"警告", "Warning"},
	"error":        {"错误", "Error"},
	"info":         {"提示", "Info"},
	"unknownError": {"未知错误", "Unknown error"},
	"networkError": {"网络错误", "Network error"},
	"loadFailed":   {"加载失败", "Failed to load"},

	// Integrated top bar and window controls.
	"minimize":            {"最小化", "Minimize"},
	"maximize":            {"最大化", "Maximize"},
	"restore":             {"还原", "Restore"},
	"closeWindow":         {"关闭窗口", "Close Window"},
	"toggleLeftSidebar":   {"折叠左侧栏", "Collapse Sidebar"},
	"expandLeftSidebar":   {"展开左侧栏", "Expand Sidebar"},
	"toggleRightSidebar":  {"折叠右侧栏", "Collapse Right Panel"},
	"expandRightSidebar":  {"展开右侧栏", "Expand Right Panel"},
	"toggleLeft":          {"折叠左侧栏", "Collapse Sidebar"},
	"toggleRight":         {"折叠右侧栏", "Collapse Right Panel"},
	"searchConversations": {"搜索对话与项目", "Search Conversations and Projects"},
	"conversationActions": {"当前对话操作", "Conversation Actions"},
	"conversationMenu":    {"对话菜单", "Conversation Menu"},
	"filesDiff":           {"文件 / Diff", "Files / Diff"},
	"showFilesDiff":       {"显示文件与 Diff", "Show Files & Diff"},

	// Left sidebar.
	"newChat":                   {"新建对话", "New Chat"},
	"pinned":                    {"置顶", "Pinned"},
	"projects":                  {"项目", "Projects"},
	"recent":                    {"最近", "Recent"},
	"settings":                  {"设置", "Settings"},
	"sortProjects":              {"切换项目排序", "Toggle Project Sorting"},
	"newProject":                {"新建项目", "New Project"},
	"projectName":               {"项目名称", "Project Name"},
	"projectPath":               {"源文件夹（绝对路径）", "Source Folder (Absolute Path)"},
	"projectNamePlaceholder":    {"例如：memlog", "e.g. memlog"},
	"projectPathPlaceholder":    {"例如：D:\\用户\\trevv\\桌面\\memlog", "e.g. D:\\Users\\trevv\\Desktop\\memlog"},
	"createProject":             {"创建项目", "Create Project"},
	"noPinned":                  {"暂无置顶对话", "No pinned conversations"},
	"noProjects":                {"暂无项目", "No projects"},
	"noRecent":                  {"暂无最近对话", "No recent conversations"},
	"archive":                   {"归档", "Archive"},
	"archiveConversation":       {"归档当前对话", "Archive Current Conversation"},
	"pinConversation":           {"置顶对话", "Pin Conversation"},
	"unpinConversation":         {"取消置顶", "Unpin Conversation"},
	"markRead":                  {"标为已读", "Mark as Read"},
	"markUnread":                {"标为未读", "Mark as Unread"},
	"renameConversation":        {"重命名对话", "Rename Conversation"},
	"deleteConversation":        {"删除对话", "Delete Conversation"},
	"forkConversation":          {"创建分支对话", "Fork Conversation"},
	"splitConversation":         {"拆分对话", "Split Conversation"},
	"copyConversationTitle":     {"复制标题", "Copy Title"},
	"duplicateConversation":     {"复制对话", "Duplicate Conversation"},
	"moveToProject":             {"移动到项目", "Move to Project"},
	"unread":                    {"未读", "Unread"},
	"running":                   {"运行中", "Running"},
	"newConversationTitle":      {"新对话", "New Chat"},
	"dragToProject":             {"拖入项目", "Drag into a project"},
	"deleteConversationConfirm": {"确定要删除此对话吗？此操作无法撤销。", "Delete this conversation? This action cannot be undone."},
	"projectSortManual":         {"手动排序", "Manual"},
	"projectSortName":           {"按名称排序", "By Name"},
	"projectSortRecent":         {"按最近排序", "By Recent"},

	// Composer, queue and context popover.
	"messagePlaceholder":  {"输入消息，/ 调出斜杠命令；运行中发送自动排队…", "Message pi, type / for commands; sending while busy queues…"},
	"addAttachment":       {"添加文件 / 附件", "Add File / Attachment"},
	"attachFile":          {"添加文件", "Add File"},
	"attachImage":         {"添加图片", "Add Image"},
	"pasteImage":          {"粘贴图片", "Paste Image"},
	"approvalMode":        {"授权模式", "Approval Mode"},
	"alwaysAllow":         {"始终授权", "Always Allow"},
	"askConfirm":          {"Ask 确认", "Ask Confirm"},
	"planReadOnly":        {"Plan 只读", "Plan Read-Only"},
	"alwaysAllowDesc":     {"自动执行所有工具与命令", "Run all tools and commands automatically"},
	"askConfirmDesc":      {"写入文件与执行命令前弹窗确认", "Ask before writing files or running commands"},
	"planReadOnlyDesc":    {"仅允许只读分析工具", "Only allow read-only analysis tools"},
	"authModes":           {"始终授权 / Ask 确认 / Plan 只读", "Always Allow / Ask Confirm / Plan Read-Only"},
	"skills":              {"Skills", "Skills"},
	"chooseSkills":        {"选择 Skills", "Choose Skills"},
	"skillsSelected":      {"已选择 %d 个 Skills", "%d Skills selected"},
	"removeSkill":         {"移除技能", "Remove Skill"},
	"gitWorktree":         {"使用独立 Git Worktree 隔离分支", "Use an Isolated Git Worktree Branch"},
	"worktreeEnabled":     {"Worktree 隔离已启用", "Worktree isolation enabled"},
	"worktreeDisabled":    {"Worktree 隔离未启用", "Worktree isolation disabled"},
	"contextWindow":       {"上下文窗口详情", "Context Window Details"},
	"contextUsage":        {"上下文占用", "Context Usage"},
	"contextTotal":        {"总计", "Total"},
	"contextMessages":     {"消息", "Messages"},
	"contextTools":        {"工具", "Tools"},
	"contextSystemPrompt": {"系统提示词", "System Prompt"},
	"contextSkills":       {"技能", "Skills"},
	"contextMemory":       {"记忆", "Memory"},
	"contextOther":        {"其他", "Other"},
	"cacheHitRate":        {"缓存命中率", "Cache Hit Rate"},
	"model":               {"模型", "Model"},
	"chooseModel":         {"选择模型", "Choose Model"},
	"thinkingLevel":       {"思考程度", "Thinking Level"},
	"thinkingOff":         {"关闭", "Off"},
	"thinkingLow":         {"低", "Low"},
	"thinkingMedium":      {"中", "Medium"},
	"thinkingHigh":        {"高", "High"},
	"thinkingUltra":       {"极高", "Ultra"},
	"noThinkingLevels":    {"当前模型不支持思考程度调节", "This model does not support thinking levels"},
	"voiceInput":          {"语音输入", "Voice Input"},
	"stopVoiceInput":      {"停止语音输入", "Stop Voice Input"},
	"send":                {"发送", "Send"},
	"stop":                {"停止生成", "Stop Generating"},
	"queue":               {"排队", "Queue"},
	"queueMessage":        {"排队消息", "Queued Message"},
	"queuedMessages":      {"排队消息", "Queued Messages"},
	"steer":               {"立即发送", "Steer"},
	"steerNow":            {"立即插队发送", "Steer Now"},
	"editQueued":          {"拉回编辑", "Edit"},
	"moveUp":              {"上移", "Move Up"},
	"moveDown":            {"下移", "Move Down"},
	"deleteQueued":        {"删除排队消息", "Delete Queued Message"},
	"sendingQueues":       {"运行中发送的消息将自动排队", "Messages sent while running will be queued"},
	"slashCommands":       {"斜杠命令", "Slash Commands"},
	"cmdCompact":          {"压缩当前会话上下文", "Compact Conversation Context"},
	"cmdFork":             {"从当前节点创建分支会话", "Fork Conversation From This Point"},
	"cmdClear":            {"清空当前对话视图", "Clear Conversation View"},
	"cmdDream":            {"触发 memlog 睡眠期记忆巩固", "Run memlog Sleep Consolidation"},
	"cmdHelp":             {"显示帮助", "Show Help"},
	"ttft":                {"首字延迟", "Time to First Token"},
	"tokensPerSecond":     {"token/s", "token/s"},
	"totalTokens":         {"总 Token", "Total Tokens"},
	"cacheHit":            {"缓存命中", "Cache Hit"},
	"tokenUnit":           {"tok", "tok"},

	// Conversation stream.
	"thinking":               {"思考过程", "Thinking"},
	"thinkingInProgress":     {"正在思考…", "Thinking…"},
	"workedFor":              {"共执行 %s", "Worked for %s"},
	"runningFor":             {"已执行 %s", "Running for %s"},
	"toolCall":               {"工具调用", "Tool Call"},
	"toolSuccess":            {"成功", "Success"},
	"toolFailed":             {"失败", "Failed"},
	"showOutput":             {"展开输出", "Show Output"},
	"hideOutput":             {"收起输出", "Hide Output"},
	"copyMessage":            {"复制消息", "Copy Message"},
	"copied":                 {"已复制", "Copied"},
	"copyFailed":             {"复制失败", "Copy failed"},
	"regenerate":             {"重新生成", "Regenerate"},
	"editMessage":            {"编辑消息", "Edit Message"},
	"goodResponse":           {"回答有帮助", "Good Response"},
	"badResponse":            {"回答没帮助", "Bad Response"},
	"changedFiles":           {"工作区改动文件", "Changed Files"},
	"filesChangedSummary":    {"%d 个文件已更改 +%d -%d", "%d files changed +%d -%d"},
	"review":                 {"审查", "Review"},
	"collapse":               {"折叠", "Collapse"},
	"expand":                 {"展开", "Expand"},
	"jumpToMessage":          {"跳转到消息", "Jump to Message"},
	"copyCode":               {"复制代码", "Copy Code"},
	"codeCopied":             {"已复制代码", "Code Copied"},
	"newMessages":            {"有新消息", "New messages"},
	"waitingForResponse":     {"等待响应…", "Waiting for response…"},
	"messageActions":         {"消息操作", "Message Actions"},
	"executing":              {"执行中", "Executing"},
	"durationSeconds":        {"%d 秒", "%d s"},
	"durationMinutesSeconds": {"%d 分 %d 秒", "%d m %d s"},
	"durationHoursMinutes":   {"%d 小时 %d 分 %d 秒", "%d h %d m %d s"},

	// Right panel.
	"fileTree":           {"文件树", "File Tree"},
	"noFiles":            {"暂无文件", "No Files"},
	"diff":               {"Diff", "Diff"},
	"openFile":           {"打开文件", "Open File"},
	"preview":            {"预览", "Preview"},
	"reviewChanges":      {"审查改动", "Review Changes"},
	"executionTrace":     {"执行轨迹", "Execution Trace"},
	"timeline":           {"时间线", "Timeline"},
	"collapseAll":        {"全部折叠", "Collapse All"},
	"expandAll":          {"全部展开", "Expand All"},
	"binaryFile":         {"二进制文件", "Binary file"},
	"previewUnavailable": {"预览不可用", "Preview unavailable"},

	// Settings: navigation.
	"settingsTitle": {"设置", "Settings"},
	"closeSettings": {"关闭设置", "Close Settings"},
	"tabModels":     {"模型管理", "Models"},
	"tabExtensions": {"扩展与 MCP", "Extensions & MCP"},
	"tabAdvanced":   {"高级选项", "Advanced"},
	"tabUsage":      {"用量热力图", "Usage Heatmap"},
	"tabShortcuts":  {"快捷键", "Shortcuts"},
	"tabAppearance": {"外观与语言", "Appearance & Language"},
	"tabUpdates":    {"版本与更新", "Updates"},

	// Settings: models.
	"modelManagement":    {"模型管理", "Model Management"},
	"addModel":           {"添加模型", "Add Model"},
	"editModel":          {"编辑模型", "Edit Model"},
	"deleteModel":        {"删除模型", "Delete Model"},
	"modelName":          {"模型名称", "Model Name"},
	"modelID":            {"模型 ID", "Model ID"},
	"provider":           {"提供方", "Provider"},
	"baseURL":            {"Base URL", "Base URL"},
	"apiProtocol":        {"API 协议", "API Protocol"},
	"apiKey":             {"API Key", "API Key"},
	"modelContextWindow": {"上下文窗口", "Context Window"},
	"maxOutputTokens":    {"最大输出 Token", "Max Output Tokens"},
	"thinkingLevels":     {"思考级别", "Thinking Levels"},
	"defaultModel":       {"默认模型", "Default Model"},
	"noModels":           {"暂无模型", "No models"},
	"testConnection":     {"测试连接", "Test Connection"},
	"connectionOK":       {"连接成功", "Connection OK"},
	"connectionFailed":   {"连接失败", "Connection Failed"},

	// Settings: extensions, MCP and skills.
	"extensions":      {"扩展", "Extensions"},
	"mcpServers":      {"MCP Server", "MCP Servers"},
	"skillsTitle":     {"技能", "Skills"},
	"scope":           {"范围", "Scope"},
	"global":          {"全局", "Global"},
	"project":         {"项目", "Project"},
	"path":            {"路径", "Path"},
	"addExtension":    {"添加扩展", "Add Extension"},
	"addMCPServer":    {"添加 MCP Server", "Add MCP Server"},
	"addSkill":        {"添加技能", "Add Skill"},
	"removeExtension": {"移除扩展", "Remove Extension"},
	"toolsCount":      {"%d 个工具", "%d tools"},
	"exposure":        {"暴露方式", "Exposure"},

	// Settings: advanced.
	"builtinToolPreset":     {"内置工具预设", "Built-in Tool Preset"},
	"builtinToolPresetDesc": {"控制 pi 默认暴露给模型的内置工具集合", "Controls the built-in tools pi exposes to the model"},
	"toolPresetNone":        {"关闭（无工具，仅对话）", "Off (chat only, no tools)"},
	"toolPresetDefault":     {"默认（4 项内置工具）", "Default (4 built-in tools)"},
	"toolPresetFull":        {"完整（全部 7 项工具）", "Full (all 7 tools)"},
	"codemode":              {"Code Mode", "Code Mode"},
	"codemodeDesc":          {"开启 pi 原生 codemode 工具按需调用 MCP", "Enable pi's native Code Mode for on-demand MCP calls"},
	"mcpExposure":           {"MCP 统一暴露方式", "MCP Exposure"},
	"mcpExposureDesc":       {"所有 MCP Server 默认采用的上下文暴露策略", "Default context exposure strategy for all MCP servers"},
	"memlog":                {"memlog 长期记忆", "memlog Long-term Memory"},
	"memlogDesc":            {"接入 L2 原始日志与中文分词检索引擎", "Connect L2 raw logs and the Chinese-aware retrieval engine"},
	"memlogDataDir":         {"数据目录", "Data Directory"},
	"memlogDataDirDesc":     {"memlog 长期记忆的存储目录", "Storage directory for memlog long-term memory"},
	"chooseFolder":          {"选择文件夹", "Choose Folder"},

	// Settings: usage heatmap.
	"usageStats":         {"用量统计", "Usage Statistics"},
	"tokenActivity":      {"Token 活动", "Token Activity"},
	"selectedRangeTotal": {"所选范围总计：%s", "Total in range: %s"},
	"range7Days":         {"7 天", "7 days"},
	"range30Days":        {"30 天", "30 days"},
	"range90Days":        {"90 天", "90 days"},
	"rangeAll":           {"总共", "All time"},
	"heatmapHint":        {"悬停任意圆点查看具体日期、Token 用量与缓存命中率", "Hover any cell to see its date, token usage, and cache hit rate"},
	"heatmapTooltip":     {"%s · %s · 缓存命中 %d%%", "%s · %s · %d%% cache hit"},

	// Settings: shortcuts.
	"shortcutsTitle":   {"快捷键（点击右侧按键重新录制）", "Shortcuts (click a binding to re-record)"},
	"shortcutsDesc":    {"点击快捷键即可重新录制；所有按钮 Tooltip 会实时同步", "Click a shortcut to re-record it; button tooltips update in real time"},
	"pressShortcut":    {"请按下快捷键…", "Press a shortcut…"},
	"shortcutConflict": {"该快捷键已被占用", "Shortcut already in use"},
	"resetShortcuts":   {"恢复默认快捷键", "Reset to Defaults"},

	// Settings: appearance and language.
	"appearance":            {"外观与语言", "Appearance & Language"},
	"theme":                 {"主题模式", "Theme"},
	"themeDesc":             {"切换浅色 / 深色 Nova 设计 Token", "Switch between light and dark Nova design tokens"},
	"themeLight":            {"浅色", "Light"},
	"themeDark":             {"深色", "Dark"},
	"themeSystem":           {"跟随系统", "System"},
	"language":              {"界面语言", "Interface Language"},
	"languageDesc":          {"切换界面显示语言", "Switch the interface language"},
	"langSimplifiedChinese": {"简体中文", "Simplified Chinese"},
	"langEnglish":           {"English", "English"},
	"sparkleEffect":         {"输入框星光闪烁特效", "Composer Sparkle Effect"},
	"sparkleEffectDesc":     {"输入框边框的微妙星光微光动画", "Subtle shimmering starlight around the composer border"},

	// Settings: about and updates.
	"updates":            {"版本与更新", "Updates"},
	"currentVersion":     {"当前版本", "Current Version"},
	"checkForUpdates":    {"检查更新", "Check for Updates"},
	"checkingForUpdates": {"正在检查更新…", "Checking for updates…"},
	"upToDate":           {"当前已是最新版本", "You're up to date"},
	"updateAvailable":    {"发现新版本 %s", "Version %s is available"},
	"downloadUpdate":     {"下载更新", "Download Update"},
	"autoUpdate":         {"自动检查更新", "Check for Updates Automatically"},
	"autoUpdateDesc":     {"启动时后台检测新版本发布", "Check for new releases in the background at launch"},
	"updateFailed":       {"检查更新失败", "Failed to check for updates"},
	"about":              {"关于", "About"},

	// Command palette and context menus.
	"commandPalette":            {"命令面板", "Command Palette"},
	"commandPalettePlaceholder": {"搜索对话、项目或命令…", "Search conversations, projects, or commands…"},
	"noResults":                 {"无匹配结果", "No results"},
	"quickActions":              {"快捷操作", "Quick Actions"},
	"fileMention":               {"文件引用", "File Mention"},
	"atFileHint":                {"输入 @ 引用文件", "Type @ to reference a file"},
	"openInNewWindow":           {"在新窗口打开", "Open in New Window"},
	"exportConversation":        {"导出对话", "Export Conversation"},
	"importConversation":        {"导入对话", "Import Conversation"},
	"share":                     {"分享", "Share"},
	"print":                     {"打印", "Print"},
	"revealInExplorer":          {"在资源管理器中显示", "Reveal in Explorer"},
	"openWithDefaultApp":        {"用默认应用打开", "Open with Default App"},

	// Toasts, status and errors.
	"copiedToClipboard":    {"已复制到剪贴板", "Copied to clipboard"},
	"saveFailed":           {"保存失败", "Save failed"},
	"deleteFailed":         {"删除失败", "Delete failed"},
	"projectCreated":       {"项目「%s」已创建", "Project “%s” created"},
	"projectCreateFailed":  {"创建项目失败", "Failed to create project"},
	"conversationDeleted":  {"对话已删除", "Conversation deleted"},
	"conversationArchived": {"对话已归档", "Conversation archived"},
	"conversationForked":   {"已创建分支对话", "Conversation forked"},
	"renamedSuccess":       {"已重命名", "Renamed successfully"},
	"settingsSaved":        {"设置已保存", "Settings saved"},
	"skillAdded":           {"已添加技能", "Skill added"},
	"skillRemoved":         {"已移除技能", "Skill removed"},
	"messageQueued":        {"消息已加入队列", "Message queued"},
	"messageSteered":       {"已立即发送", "Message steered"},
	"messageDeleted":       {"消息已删除", "Message deleted"},
	"connected":            {"已连接", "Connected"},
	"disconnected":         {"未连接", "Disconnected"},
	"connecting":           {"连接中…", "Connecting…"},
	"ready":                {"就绪", "Ready"},
	"busy":                 {"处理中", "Busy"},
	"today":                {"今天", "Today"},
	"yesterday":            {"昨天", "Yesterday"},
	"tokens":               {"Token", "tokens"},

	// Miscellaneous nouns.
	"new":        {"新建", "New"},
	"chat":       {"对话", "Chat"},
	"file":       {"文件", "File"},
	"folder":     {"文件夹", "Folder"},
	"image":      {"图片", "Image"},
	"attachment": {"附件", "Attachment"},
	"lines":      {"行", "lines"},
	"characters": {"字符", "characters"},
}

// phraseAliases lets callers use the names that read best at each call site
// while keeping one canonical message per concept.
var phraseAliases = map[string]string{
	"windowMinimize":     "minimize",
	"windowMaximize":     "maximize",
	"windowClose":        "closeWindow",
	"newConversation":    "newChat",
	"openSettings":       "settings",
	"toggleSidebarLeft":  "toggleLeftSidebar",
	"toggleSidebarRight": "toggleRightSidebar",
	"filesPanel":         "filesDiff",
	"modelPicker":        "chooseModel",
	"sendMessage":        "send",
	"stopGeneration":     "stop",
	"attach":             "addAttachment",
}

// NormalizeLang returns one of the supported language codes. Chinese and
// English variants (zh_CN, zh-Hans, en-US, EN…) collapse to their catalog.
func NormalizeLang(lang string) string {
	normalized := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(lang, "_", "-")))
	switch {
	case normalized == "":
		return DefaultLanguage
	case strings.HasPrefix(normalized, "zh"):
		return LanguageSimplifiedChinese
	case strings.HasPrefix(normalized, "en"):
		return LanguageEnglish
	default:
		return normalized
	}
}

// phraseFor resolves a message key, dotted prefixes and aliases included.
func phraseFor(key string) (localizedPhrase, bool) {
	key = strings.TrimSpace(key)
	if alias, ok := phraseAliases[key]; ok {
		key = alias
	}
	if phrase, ok := phrases[key]; ok {
		return phrase, true
	}
	for _, prefix := range []string{"action.", "tooltip.", "menu.", "queue.", "settings."} {
		if strings.HasPrefix(key, prefix) {
			if phrase, ok := phrases[strings.TrimPrefix(key, prefix)]; ok {
				return phrase, true
			}
		}
	}
	return localizedPhrase{}, false
}

// T returns the message for key in lang. Unknown keys return the key itself
// so a missing translation is visible instead of silently empty.
func T(lang, key string) string {
	phrase, ok := phraseFor(key)
	if !ok {
		return key
	}
	switch NormalizeLang(lang) {
	case LanguageEnglish:
		return phrase.en
	default:
		return phrase.zh
	}
}

// Translate is an alias for T.
func Translate(lang, key string) string { return T(lang, key) }

// Format returns a translated message formatted with fmt.Sprintf.
func Format(lang, key string, args ...any) string {
	message := T(lang, key)
	if len(args) == 0 {
		return message
	}
	return fmt.Sprintf(message, args...)
}

// TooltipWithShortcut is the one tooltip format used by every icon button
// and shortcut-bound action: "<localized name> (<shortcut>)". With no
// shortcut it returns just the localized name, as UI_SPEC.md requires.
func TooltipWithShortcut(lang, key, shortcut string) string {
	name := T(lang, key)
	shortcut = strings.TrimSpace(shortcut)
	if shortcut == "" {
		return name
	}
	return name + " (" + shortcut + ")"
}

// Tooltip returns a tooltip without a shortcut.
func Tooltip(lang, key string) string {
	return TooltipWithShortcut(lang, key, "")
}

// TooltipFor resolves a tooltip from a live shortcut-binding map, so a
// custom binding recorded in Settings immediately updates every hover tip.
func TooltipFor(lang, key string, bindings map[string]string) string {
	if bindings == nil {
		return Tooltip(lang, key)
	}
	return TooltipWithShortcut(lang, key, bindings[key])
}

// DefaultShortcuts lists the shortcut actions shown in Settings.
var DefaultShortcuts = map[string]string{
	"newChat":             "Ctrl+N",
	"toggleLeft":          "Ctrl+B",
	"toggleLeftSidebar":   "Ctrl+B",
	"toggleRight":         "Ctrl+Alt+B",
	"toggleRightSidebar":  "Ctrl+Alt+B",
	"search":              "Ctrl+K",
	"searchConversations": "Ctrl+K",
	"steer":               "Ctrl+Enter",
	"archive":             "Ctrl+Alt+A",
	"archiveConversation": "Ctrl+Alt+A",
	"settings":            "Ctrl+,",
}

// Catalog returns a copy of every message in lang.
func Catalog(lang string) map[string]string {
	english := NormalizeLang(lang) == LanguageEnglish
	out := make(map[string]string, len(phrases))
	for key, phrase := range phrases {
		if english {
			out[key] = phrase.en
		} else {
			out[key] = phrase.zh
		}
	}
	return out
}

// Messages is an alias for Catalog.
func Messages(lang string) map[string]string { return Catalog(lang) }

// MessageKeys returns every dictionary key in sorted order.
func MessageKeys() []string {
	keys := make([]string, 0, len(phrases))
	for key := range phrases {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// HasMessage reports whether key exists in the dictionary.
func HasMessage(key string) bool {
	_, ok := phraseFor(key)
	return ok
}

// AuthModes returns the three approval-mode labels in display order.
func AuthModes(lang string) []string {
	return []string{
		T(lang, "alwaysAllow"),
		T(lang, "askConfirm"),
		T(lang, "planReadOnly"),
	}
}

// ThinkingLevels returns the five thinking-level labels in display order.
func ThinkingLevels(lang string) []string {
	return []string{
		T(lang, "thinkingOff"),
		T(lang, "thinkingLow"),
		T(lang, "thinkingMedium"),
		T(lang, "thinkingHigh"),
		T(lang, "thinkingUltra"),
	}
}

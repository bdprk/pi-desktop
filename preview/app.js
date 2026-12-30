import { initialState } from "./state.js";

const $ = (id) => document.getElementById(id);
const $$ = (selector, root = document) => Array.from(root.querySelectorAll(selector));
const state = structuredClone(initialState);
const LOCAL_HEATMAP = structuredClone(initialState.heatmapData || []);
const LS_KEY = ["pi", "desktop", "preview", "settings"].join("-") + "-v2";
const SKILL_PREFS_KEY = `${LS_KEY}-skills`;
const FALLBACK_CONTEXT_WINDOW = 200000;

/* -------------------------------------------------------------------------- */
/* i18n                                                                       */
/* -------------------------------------------------------------------------- */

const STRINGS = {
  appTitle: ["Pi Desktop", "Pi Desktop"],
  newChat: ["新建对话", "New Chat"],
  pinned: ["置顶", "Pinned"],
  projects: ["项目", "Projects"],
  recent: ["最近", "Recent"],
  settings: ["设置", "Settings"],
  filesDiff: ["文件 / Diff", "Files / Diff"],
  settingsTitle: ["设置", "Settings"],
  placeholder: ["输入消息，/ 调出斜杠命令；运行中发送自动排队…", "Message pi — type / for commands; messages sent while running are queued…"],
  tabModels: ["模型管理", "Models"],
  tabExtensions: ["扩展与 MCP", "Extensions & MCP"],
  tabAdvanced: ["高级选项", "Advanced"],
  tabUsage: ["用量热力图", "Usage Heatmap"],
  tabArchived: ["已归档会话", "Archived"],
  tabShortcuts: ["快捷键", "Shortcuts"],
  tabAppearance: ["外观与语言", "Appearance & Language"],
  tabUpdates: ["版本与更新", "Updates"],
  changedFiles: ["工作区改动文件", "Changed files"],
  cacheHit: ["缓存命中", "Cache hit"],
  backendConnected: ["已连接 Go 后端 API", "Connected to Go backend API"],
  localMode: ["本地预览模式", "Local preview mode"],
  backendUnavailable: ["无法连接桌面后端：{message}", "Could not reach the desktop backend: {message}"],
  apiBadge: ["API", "API"],
  localBadge: ["LOCAL", "LOCAL"],
  searchPlaceholder: ["搜索对话、项目与 memlog…", "Search conversations, projects and memlog…"],
  clear: ["清空", "Clear"],
  skillsSearch: ["搜索技能…", "Search skills…"],
  searchConversations: ["对话", "Conversations"],
  searchProjects: ["项目", "Projects"],
  searchMemlog: ["memlog 记忆", "Memlog memory"],
  searchHint: ["输入关键词搜索对话、项目与 memlog 记忆", "Search conversations, projects and memlog memory"],
  searchNoResults: ["没有找到匹配结果", "No matching results"],
  searchNavigate: ["↑↓ 选择 · Enter 打开 · Esc 关闭", "↑↓ navigate · Enter open · Esc close"],
  review: ["Review", "Review"],
  filesChanged: ["{count} files changed", "{count} files changed"],
  moreLines: ["+{count} more lines", "+{count} more lines"],
  showFewerLines: ["收起未变区域", "Show fewer lines"],
  forTurn: ["For Turn", "For Turn"],
  copyReply: ["复制回答", "Copy reply"],
  quoteReply: ["引用回答", "Quote reply"],
  forkReply: ["Fork 回答", "Fork answer"],
  copy: ["复制", "Copy"],
  quote: ["引用", "Quote"],
  fork: ["Fork", "Fork"],
  copyCode: ["复制代码", "Copy code"],
  thought: ["思考过程", "Thought process"],
  toolCalls: ["工具调用", "Tool calls"],
  toolOutput: ["输出", "Output"],
  running: ["运行中…", "Running…"],
  seconds: ["共执行 {seconds} 秒", "Ran for {seconds}s"],
  emptyConversation: ["新建对话已就绪，输入内容开始与 pi 协作。", "New conversation ready. Send a message to start working with pi."],
  noProject: ["未绑定项目", "No project"],
  task: ["任务", "Task"],
  queueBadge: ["排队 #{number}", "Queued #{number}"],
  steerBadge: ["插话", "Steer"],
  steerHint: ["Ctrl+Enter / Enter 立即插话", "Ctrl+Enter / Enter to steer"],
  queueHint: ["点「排队」Follow-up", "Click Queue for follow-up"],
  queueSend: ["排队发送", "Queue follow-up"],
  queueShort: ["排队", "Queue"],
  queueSteer: ["立即发送", "Steer"],
  queueEdit: ["拉回编辑", "Edit"],
  queueUp: ["上移", "Move up"],
  queueDown: ["下移", "Move down"],
  queueDelete: ["删除", "Delete"],
  queued: ["已加入排队队列", "Added to queue"],
  steered: ["已插队发送", "Message steered"],
  stopped: ["已停止生成", "Generation stopped"],
  interrupted: ["已中断上一轮生成。", "Previous generation was interrupted."],
  copied: ["已复制到剪贴板", "Copied to clipboard"],
  quoted: ["已引用到输入框", "Quoted into composer"],
  forked: ["已创建 Fork 会话", "Forked into a new conversation"],
  archivedToast: ["会话已归档", "Conversation archived"],
  restoredToast: ["会话已恢复", "Conversation restored"],
  deletedToast: ["会话已删除", "Conversation deleted"],
  deleteAllArchivedConfirm: ["删除全部 {count} 条已归档会话？此操作不可撤销。", "Delete all {count} archived conversations? This cannot be undone."],
  renamePrompt: ["重命名对话", "Rename conversation"],
  rename: ["重命名", "Rename"],
  pin: ["置顶", "Pin"],
  unpin: ["取消置顶", "Unpin"],
  markRead: ["标记已读", "Mark as read"],
  markUnread: ["标记未读", "Mark as unread"],
  archive: ["归档", "Archive"],
  delete: ["删除", "Delete"],
  restore: ["恢复", "Restore"],
  closeDialog: ["关闭", "Close"],
  cancel: ["取消", "Cancel"],
  confirm: ["确认", "Confirm"],
  save: ["保存", "Save"],
  add: ["添加", "Add"],
  close: ["关闭", "Close"],
  remove: ["移除", "Remove"],
  testConnection: ["测试连接", "Test connection"],
  testing: ["测试中…", "Testing…"],
  testOk: ["连接正常", "Connected"],
  testFail: ["连接失败", "Connection failed"],
  addMcp: ["添加 MCP Server", "Add MCP server"],
  serverId: ["服务器 ID", "Server ID"],
  displayName: ["显示名称", "Display name"],
  transport: ["传输方式", "Transport"],
  command: ["命令", "Command"],
  args: ["参数", "Arguments"],
  env: ["环境变量", "Environment"],
  addExtension: ["添加扩展", "Add extension"],
  addSkill: ["添加技能", "Add skill"],
  filePath: ["文件路径", "File path"],
  directoryPath: ["目录路径", "Directory path"],
  browse: ["浏览…", "Browse…"],
  pathSelected: ["已选择路径", "Path selected"],
  displayNamePlaceholder: ["例如：memlog", "e.g. memlog"],
  argsPlaceholder: ["--flag value", "--flag value"],
  envPlaceholder: ["KEY=VALUE，用逗号分隔", "KEY=VALUE, comma separated"],
  mcpTools: ["{count} tools · {transport} · exposure: {exposure}", "{count} tools · {transport} · exposure: {exposure}"],
  addModel: ["添加模型", "Add model"],
  provider: ["Provider", "Provider"],
  modelId: ["模型 ID", "Model ID"],
  baseUrl: ["Base URL", "Base URL"],
  apiKey: ["API Key", "API Key"],
  apiType: ["API 类型", "API type"],
  nativeThinking: ["原生思考", "Native thinking"],
  nativeThinkingHint: ["模型自身支持 reasoning / thinking 参数", "The model natively supports reasoning / thinking"],
  savedModels: ["已保存模型（{count}）", "Saved models ({count})"],
  noModels: ["暂无模型，请添加一个模型", "No models yet — add one above"],
  deleteModelConfirm: ["删除模型「{name}」？", "Delete model “{name}”?"],
  modelSaved: ["模型已保存", "Model saved"],
  modelDeleted: ["模型已删除", "Model deleted"],
  extensionsTab: ["扩展 ({count})", "Extensions ({count})"],
  skillsTab: ["技能 ({count})", "Skills ({count})"],
  mcpTab: ["MCP ({count})", "MCP ({count})"],
  noExtensions: ["暂无扩展", "No extensions"],
  noSkills: ["暂无技能", "No skills"],
  noMcp: ["暂无 MCP Server", "No MCP servers"],
  extensionPath: ["扩展文件路径", "Extension file path"],
  skillPath: ["技能目录路径", "Skill directory path"],
  chooseFile: ["选择文件", "Choose file"],
  chooseDirectory: ["选择目录", "Choose directory"],
  toolPreset: ["内置工具预设", "Built-in tool preset"],
  toolPresetDesc: ["控制 pi 默认暴露给模型的内置工具集合", "Controls the built-in tools exposed to the model"],
  toolPresetNone: ["关闭（无工具，仅对话）", "Off (chat only)"],
  toolPresetDefault: ["默认（4 项内置工具）", "Default (4 built-in tools)"],
  toolPresetFull: ["完整（全部工具）", "Full (all tools)"],
  codemode: ["Code Mode", "Code Mode"],
  codemodeDesc: ["开启 pi 原生 codemode 工具按需调用 MCP", "Enable pi codemode to call MCP tools on demand"],
  mcpExposure: ["MCP 统一暴露方式", "MCP exposure"],
  mcpExposureDesc: ["所有 MCP Server 默认采用的上下文暴露策略", "Default context exposure strategy for all MCP servers"],
  memlog: ["memlog 长期记忆", "memlog long-term memory"],
  memlogDesc: ["接入 L2 原始日志与中文分词检索引擎", "Use L2 raw logs and the CJK-aware retrieval engine"],
  memlogDataDir: ["memlog 数据目录", "memlog data directory"],
  memlogDataDirDesc: ["用于原始日志索引与睡眠巩固的数据目录", "Data directory for raw log indexing and sleep consolidation"],
  privacyRedact: ["本地隐私脱敏", "Local privacy redaction"],
  privacyRedactDesc: ["默认开启；在本地发送上下文前脱敏敏感字段", "On by default; redacts sensitive fields before context leaves the app"],
  defaultOptimal: ["默认最优配置", "Default optimal configuration"],
  tokenActivity: ["Token 活动", "Token activity"],
  rangeTotal: ["所选范围总计：{value}", "Total for range: {value}"],
  days7: ["7 天", "7 days"],
  days30: ["30 天", "30 days"],
  days90: ["90 天", "90 days"],
  rangeAll: ["总共", "All"],
  heatmapHint: ["悬停任意圆点查看具体日期、Token 用量与缓存命中率", "Hover any dot for date, token usage and cache hit rate"],
  heatmapLoading: ["正在加载热力图…", "Loading heatmap…"],
  archivedTitle: ["已归档会话（保留原始 .jsonl 文件）", "Archived conversations (original .jsonl retained)"],
  noArchived: ["暂无已归档会话", "No archived conversations"],
  shortcutsTitle: ["快捷键（点击右侧按键重新录制）", "Shortcuts (click a key to record)"],
  shortcutsHint: ["Esc 取消 · Backspace 清除 · 与 Tooltip 实时联动", "Esc to cancel · Backspace to clear · synced with tooltips"],
  resetShortcuts: ["恢复默认快捷键", "Reset shortcuts"],
  recording: ["请按下快捷键…", "Press shortcut…"],
  shortcutSaved: ["快捷键已更新", "Shortcut updated"],
  shortcutConflict: ["快捷键与「{name}」重复", "Shortcut already used by “{name}”"],
  theme: ["主题模式", "Theme"],
  themeDesc: ["切换浅色或深色外观", "Switch between light and dark appearance"],
  light: ["浅色 (Light)", "Light"],
  dark: ["深色 (Dark)", "Dark"],
  language: ["界面语言", "Language"],
  languageDesc: ["实时切换界面语言", "Switch the interface language instantly"],
  sparkle: ["输入框星光闪烁特效", "Composer sparkle effect"],
  sparkleDesc: ["微妙优雅的边框微光与星尘粒子", "Subtle border glow and stardust particles"],
  currentVersion: ["当前版本", "Current version"],
  checkUpdates: ["检查更新", "Check for updates"],
  latestVersion: ["当前已是最新版本", "You are on the latest version"],
  autoUpdate: ["自动检查更新", "Automatically check for updates"],
  autoUpdateDesc: ["启动时后台检测新版本发布", "Check for new releases in the background at launch"],
  checkingForUpdates: ["正在检查更新…", "Checking for updates…"],
  updateAvailable: ["发现新版本 {version}", "Version {version} is available"],
  updateFailed: ["检查更新失败：{message}", "Failed to check for updates: {message}"],
  downloadUpdate: ["下载并安装", "Download and install"],
  downloadingUpdate: ["正在下载更新…", "Downloading update…"],
  installingUpdate: ["正在安装更新…", "Installing update…"],
  updateRestarting: ["更新已下载，应用即将自动重启完成安装", "Update downloaded. The app will restart to finish installing."],
  updateInstallFailed: ["下载或安装更新失败：{message}", "Failed to download or install the update: {message}"],
  releaseNotes: ["更新说明", "Release notes"],
  publishedAt: ["发布日期", "Published"],
  settingsSaved: ["设置已保存", "Settings saved"],
  projectModalTitle: ["创建项目", "Create project"],
  projectName: ["项目名称", "Project name"],
  projectPath: ["源文件夹（绝对路径）", "Source folder (absolute path)"],
  projectNamePlaceholder: ["例如：memlog", "e.g. memlog"],
  createProject: ["创建项目", "Create project"],
  editProject: ["编辑项目", "Edit project"],
  projectCreated: ["项目已创建", "Project created"],
  projectSaved: ["项目设置已保存", "Project settings saved"],
  projectRemoved: ["项目已移除", "Project removed"],
  projectMenuEdit: ["本地项目设置", "Local project settings"],
  projectMenuOpen: ["在资源管理器中打开", "Open in Explorer"],
  projectMenuRemove: ["移除项目", "Remove project"],
  projectRemoveQuestion: ["移除项目“{name}”？会话会保留，但项目归属会被清除。", "Remove “{name}”? Sessions stay, but their project assignment is cleared."],
  projectActionFailed: ["项目操作失败：{message}", "Project action failed: {message}"],
  projectPathInvalid: ["请输入有效的绝对路径", "Please enter a valid absolute path"],
  projectLocated: ["已定位项目", "Project located"],
  ctxWindow: ["上下文窗口", "Context window"],
  ctxMessages: ["消息", "Messages"],
  ctxTools: ["工具", "Tools"],
  ctxSystem: ["系统提示词", "System prompt"],
  ctxSkills: ["技能", "Skills"],
  ctxMemory: ["记忆 (memlog)", "Memory (memlog)"],
  ctxOther: ["其他", "Other"],
  ctxCache: ["缓存命中率", "Cache hit rate"],
  ctxTotal: ["总 Token", "Total tokens"],
  ctxUsed: ["已用", "Used"],
  ctxRemaining: ["剩余空间", "Remaining"],
  ctxBreakdownEstimated: ["上下文构成（估算）", "Context breakdown (estimated)"],
  model: ["模型", "Model"],
  projectEmpty: ["暂无归属会话", "No sessions in this project"],
  projectSessionCount: ["{count} 个会话", "{count} sessions"],
  runningTool: ["正在执行 {tool}…", "Running {tool}…"],
  thinkingOff: ["关闭", "Off"],
  thinkingLow: ["低", "Low"],
  thinkingMedium: ["中", "Medium"],
  thinkingHigh: ["高", "High"],
  thinkingUltra: ["极高", "Ultra"],
  thinkingMinimal: ["最低", "Minimal"],
  thinkingXhigh: ["极高", "XHigh"],
  thinkingMax: ["最高", "Max"],
  modelDone: ["确定", "Confirm"],
  chooseModel: ["选择模型", "Choose model"],
  searchModels: ["搜索模型…", "Search models…"],
  noModels: ["暂无可用模型", "No models available"],
  thinkingLevel: ["思考程度", "Thinking level"],
  noThinking: ["当前模型不支持思考程度调节", "This model does not support thinking levels"],
  chooseSkills: ["选择 Skills（可多选）", "Choose skills (multi-select)"],
  removeSkill: ["移除技能", "Remove skill"],
  gitWorktree: ["Git Worktree", "Git Worktree"],
  worktreeOn: ["使用独立 Git Worktree 隔离分支", "Use an isolated Git worktree branch"],
  addImage: ["添加图片", "Add image"],
  imageAttached: ["已添加图片", "Image attached"],
  imageMessage: ["[图片]", "[Image]"],
  imageReadFailed: ["无法读取图片内容，请重新拖入或粘贴", "Could not read the image. Please drop or paste it again."],
  authModeTitle: ["授权模式（.pi）", "Approval mode (.pi)"],
  authAlwaysDesc: ["自动执行所有工具与命令", "Run all tools and commands automatically"],
  authAskDesc: ["写入文件与执行命令前弹窗确认", "Confirm before writing files or running commands"],
  authPlanDesc: ["仅允许只读分析工具", "Allow read-only analysis tools only"],
  voiceUnavailable: ["预览模式暂不支持语音输入", "Voice input is unavailable in this preview"],
  windowPreview: ["预览模式：窗口 API 不可用", "Preview mode: window API unavailable"],
  windowCloseSent: ["已发送窗口关闭请求", "Window close requested"],
  noFiles: ["暂无改动文件", "No changed files"],
  noDiff: ["暂无 Diff 内容", "No diff available"],
  fileChanged: ["已定位到 {path}", "Focused {path}"],
  revealFile: ["在资源管理器中打开", "Open in File Explorer"],
  openFileLocally: ["在本地打开", "Open locally"],
  copyAbsolutePath: ["复制绝对路径", "Copy absolute path"],
  pathCopied: ["已复制绝对路径", "Absolute path copied"],
  fileActionFailed: ["文件操作失败：{message}", "File action failed: {message}"],
  directoryPickFailed: ["无法打开目录选择器：{message}", "Could not open folder picker: {message}"],
  forkEntryMissing: ["当前轮次缺少会话 Entry ID，请先完成一轮真实对话后重试", "This turn has no session entry ID yet; finish a live turn and try again"],
  forkFailed: ["Fork 失败：{message}", "Fork failed: {message}"],
  sendFailed: ["发送失败：{message}", "Send failed: {message}"],
  abortFailed: ["中断失败：{message}", "Abort failed: {message}"],
  sessionDetailFailed: ["加载会话详情失败：{message}", "Failed to load session detail: {message}"],
  loadEarlier: ["载入更早消息", "Load earlier messages"],
  streamUnavailable: ["聊天事件流不可用", "Chat event stream unavailable"],
  extensionUiReplyFailed: ["扩展交互回传失败：{message}", "Extension UI reply failed: {message}"],
  extensionUiCancelled: ["已取消扩展交互", "Extension prompt cancelled"],
  project: ["项目", "Project"],
  copyConversation: ["复制会话", "Copy conversation"],
  localReply: ["已在本地预览模式处理「{text}」。连接 Go 后端后，这里会实时显示 pi 的流式回答、工具调用与真实文件 Diff。", "Handled “{text}” in local preview mode. With the Go backend connected, pi's streaming answer, tool calls and real file diffs appear here."],
  apiUnavailable: ["后端 API 不可用，已降级到本地 state.js", "Backend API unavailable — fell back to local state.js"],
  queuedBadge: ["排队 #{number}", "Queued #{number}"],
  authModes: ["始终授权|Ask 确认|Plan 只读", "Always Allow|Ask Confirm|Plan Read-Only"],
  taskAnchor: ["任务 · {title}", "Task · {title}"]
};

Object.assign(STRINGS, {
  steerPlaceholder: ["立即插话到当前会话（Ctrl+Enter / Enter 发送）…", "Steer this run now (Ctrl+Enter / Enter to send)…"],
  followUpPlaceholder: ["排队 Follow-up，模型回答完后自动发送…", "Queue follow-up — sent after the current answer…"]
});

function t(key, vars = {}) {
  const entry = STRINGS[key];
  let text;
  if (Array.isArray(entry)) {
    text = entry[state.language === "en" ? 1 : 0];
  } else if (typeof entry === "object" && entry) {
    text = entry[state.language === "en" ? "en" : "zh"];
  } else {
    text = key;
  }
  return String(text).replace(/\{(\w+)\}/g, (_, name) => (vars[name] ?? `{${name}}`));
}

function authModeLabels() {
  return t("authModes").split("|");
}

/* -------------------------------------------------------------------------- */
/* Shortcuts & tooltips                                                       */
/* -------------------------------------------------------------------------- */

const SHORTCUT_DEFS = [
  { id: "newChat", nameKey: "newChat", def: "Ctrl+N" },
  { id: "toggleLeft", nameKey: "toggleLeft", def: "Ctrl+B" },
  { id: "toggleRight", nameKey: "toggleRight", def: "Ctrl+Alt+B" },
  { id: "search", nameKey: "search", def: "Ctrl+K" },
  { id: "steer", nameKey: "steer", def: "Ctrl+Enter" },
  { id: "archive", nameKey: "archive", def: "Ctrl+Alt+A" },
  { id: "settings", nameKey: "settings", def: "Ctrl+," },
  { id: "copyReply", nameKey: "copyReply", def: "Ctrl+Shift+C" },
  { id: "quoteReply", nameKey: "quoteReply", def: "Ctrl+Shift+Q" },
  { id: "forkReply", nameKey: "forkReply", def: "Ctrl+Shift+F" },
  { id: "reviewChanges", nameKey: "review", def: "Ctrl+Shift+R" },
  { id: "attachFile", nameKey: "attachFile", def: "Ctrl+U" },
  { id: "modelPicker", nameKey: "modelPicker", def: "Ctrl+M" },
  { id: "toggleFiles", nameKey: "filesDiff", def: "Ctrl+Shift+B" },
  { id: "convMenu", nameKey: "convMenu", def: "Alt+Shift+M" },
  { id: "send", nameKey: "send", def: "Enter" }
];

const TOOLTIP_NAMES = {
  search: "search",
  toggleLeft: "toggleLeft",
  toggleRight: "toggleRight",
  newChat: "newChat",
  sortProjects: "sortProjects",
  newProject: "newProject",
  settings: "settings",
  convMenu: "convMenu",
  toggleFiles: "filesDiff",
  minimize: "minimize",
  maximize: "maximize",
  restoreWindow: "restoreWindow",
  close: "closeWindow",
  attachFile: "attachFile",
  authMode: "authMode",
  skills: "skills",
  worktree: "worktree",
  contextWindow: "contextWindow",
  modelPicker: "modelPicker",
  voiceInput: "voiceInput",
  send: "send",
  stop: "stop",
  copyReply: "copyReply",
  quoteReply: "quoteReply",
  forkReply: "forkReply",
  review: "review",
  copyCode: "copyCode",
  more: "more",
  archiveItem: "archive",
  queueSteer: "queueSteer",
  queueEdit: "queueEdit",
  queueDelete: "queueDelete",
  mcpTest: "testConnection",
  browse: "browse",
  restore: "restore"
};

Object.assign(STRINGS, {
  toggleLeft: ["折叠/展开左侧栏", "Toggle left sidebar"],
  toggleRight: ["折叠/展开右侧栏", "Toggle right sidebar"],
  search: ["全局搜索", "Global search"],
  steer: ["立即发送 (Steer)", "Steer message"],
  attachFile: ["添加附件", "Add attachment"],
  modelPicker: ["选择模型", "Choose model"],
  voiceInput: ["语音输入", "Voice input"],
  convMenu: ["当前对话操作", "Conversation actions"],
  sortProjects: ["切换项目排序", "Sort projects"],
  newProject: ["新建项目", "New project"],
  worktree: ["Git Worktree 隔离", "Isolate with Git worktree"],
  contextWindow: ["上下文窗口详情", "Context window details"],
  minimize: ["最小化", "Minimize"],
  maximize: ["最大化", "Maximize"],
  restoreWindow: ["还原窗口", "Restore window"],
  closeWindow: ["关闭窗口", "Close window"],
  send: ["发送", "Send"],
  stop: ["停止生成", "Stop generating"],
  queueSend: ["排队发送", "Queue follow-up"],
  more: ["更多操作", "More actions"],
  queueSteer: ["立即发送", "Steer"],
  queueEdit: ["拉回编辑", "Edit"],
  queueDelete: ["删除排队消息", "Delete queued message"]
});

function shortcutEntry(id) {
  return state.shortcuts.find((item) => item.id === id);
}

function getShortcut(id) {
  const entry = shortcutEntry(id);
  return entry ? entry.keys || "" : "";
}

function tooltipName(key) {
  const entry = shortcutEntry(key);
  const nameKey = entry ? entry.nameKey : TOOLTIP_NAMES[key] || key;
  return t(nameKey);
}

function refreshTooltips(root = document) {
  $$("[data-tt-key]", root).forEach((el) => {
    const key = el.dataset.ttKey || "";
    const name = el.dataset.ttName || tooltipName(key);
    const keys = getShortcut(key);
    el.dataset.tooltip = keys ? `${name} (${keys})` : name;
    if (el.hasAttribute("title")) el.removeAttribute("title");
  });
}

let tooltipTarget = null;
let tooltipTimer = null;

function hideTooltip() {
  clearTimeout(tooltipTimer);
  tooltipTarget = null;
  const tip = $("tooltip");
  if (!tip) return;
  tip.classList.remove("visible");
  setTimeout(() => {
    if (!tip.classList.contains("visible")) tip.hidden = true;
  }, 130);
}

function showTooltip(target) {
  const text = target?.dataset?.tooltip;
  if (!text) return;
  const tip = $("tooltip");
  if (!tip) return;
  tip.textContent = text;
  tip.hidden = false;
  tip.classList.remove("visible");
  const rect = target.getBoundingClientRect();
  const tipRect = tip.getBoundingClientRect();
  let left = rect.left + rect.width / 2 - tipRect.width / 2;
  left = Math.max(8, Math.min(left, window.innerWidth - tipRect.width - 8));
  let top = rect.top - tipRect.height - 7;
  if (top < 8) top = rect.bottom + 7;
  tip.style.left = `${left}px`;
  tip.style.top = `${top}px`;
  requestAnimationFrame(() => tip.classList.add("visible"));
}

function bindTooltipEvents() {
  document.addEventListener("mouseover", (event) => {
    const target = event.target.closest("[data-tooltip]");
    if (!target || target === tooltipTarget) return;
    clearTimeout(tooltipTimer);
    tooltipTarget = target;
    tooltipTimer = setTimeout(() => showTooltip(target), 260);
  });
  document.addEventListener("mouseout", (event) => {
    const target = event.target.closest("[data-tooltip]");
    if (!target) return;
    if (event.relatedTarget && target.contains(event.relatedTarget)) return;
    hideTooltip();
  });
  document.addEventListener("focusin", (event) => {
    const target = event.target.closest("[data-tooltip]");
    if (target) showTooltip(target);
  });
  document.addEventListener("focusout", () => hideTooltip());
}

function matchShortcut(event, keys) {
  if (!keys) return false;
  const parts = String(keys).split("+").map((part) => part.trim().toLowerCase()).filter(Boolean);
  if (!parts.length) return false;
  const key = parts.pop();
  const needCtrl = parts.includes("ctrl");
  const needAlt = parts.includes("alt");
  const needShift = parts.includes("shift");
  const needMeta = parts.includes("meta");
  if (needCtrl !== event.ctrlKey) return false;
  if (needAlt !== event.altKey) return false;
  if (needShift !== event.shiftKey) return false;
  if (needMeta !== event.metaKey) return false;
  if (key === "enter") return event.key === "Enter";
  if (key === "escape") return event.key === "Escape";
  if (key === "space") return event.key === " ";
  return event.key.toLowerCase() === key;
}

/* -------------------------------------------------------------------------- */
/* Utilities                                                                  */
/* -------------------------------------------------------------------------- */

const escapeHtml = (value) => String(value ?? "").replace(/[&<>"']/g, (ch) => ({
  "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
}[ch]));

const escapeAttr = escapeHtml;

function delay(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function fmtTok(n) {
  const value = Number(n) || 0;
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(2)}M tok`;
  if (value >= 1_000) return `${(value / 1_000).toFixed(1)}K tok`;
  return `${value} tok`;
}

function fmtDuration(seconds) {
  return t("seconds", { seconds: Math.max(1, Math.round(seconds)) });
}

function fmtShortDuration(ms) {
  if (ms < 1000) return `${Math.round(ms)}ms`;
  return `${(ms / 1000).toFixed(1)}s`;
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(String(text ?? ""));
    return true;
  } catch {
    try {
      const area = document.createElement("textarea");
      area.value = String(text ?? "");
      area.style.position = "fixed";
      area.style.opacity = "0";
      document.body.appendChild(area);
      area.select();
      document.execCommand("copy");
      area.remove();
      return true;
    } catch {
      return false;
    }
  }
}

function contentText(content) {
  if (typeof content === "string") return content;
  if (Array.isArray(content)) {
    return content.map((part) => {
      if (typeof part === "string") return part;
      if (!part || typeof part !== "object") return "";
      if (typeof part.text === "string") return part.text;
      if (typeof part.content === "string") return part.content;
      return "";
    }).join("");
  }
  if (content && typeof content === "object") {
    if (typeof content.text === "string") return content.text;
    if (typeof content.content === "string") return content.content;
  }
  return "";
}

function contentImages(content) {
  if (!Array.isArray(content)) return [];
  return content
    .filter((part) => part && typeof part === "object" && part.type === "image")
    .map((part, index) => {
      let data = String(part.data || "").trim();
      let mimeType = String(part.mimeType || part.mime_type || "").trim();
      if (part.source && typeof part.source === "object") {
        if (!data) data = String(part.source.data || "").trim();
        if (!mimeType) mimeType = String(part.source.media_type || part.source.mediaType || "").trim();
        if (part.source.type === "url" && part.source.url) {
          return { name: `image-${index + 1}`, url: String(part.source.url) };
        }
      }
      return data ? { name: `image-${index + 1}`, data, mimeType: mimeType || "image/png" } : null;
    })
    .filter(Boolean);
}

function normalizeLanguage(value) {
  const text = String(value || "").toLowerCase();
  return text === "en" || text.startsWith("en-") || text === "english" ? "en" : "zh-CN";
}

function showToast(message, type = "info", duration = 2200) {
  const stack = $("toastStack");
  if (!stack) return;
  const toast = document.createElement("div");
  toast.className = `toast${type === "success" ? " success" : type === "danger" ? " danger" : ""}`;
  toast.textContent = message;
  stack.appendChild(toast);
  setTimeout(() => {
    toast.classList.add("out");
    setTimeout(() => toast.remove(), 190);
  }, duration);
  while (stack.children.length > 4) stack.firstElementChild.remove();
}

// Dialogs are queued so at most one overlay is ever on screen. Stacking
// confirm dialogs (e.g. "delete all archived" firing one per row) used to
// multiply the dimming overlay until the app looked like a black screen.
const dialogQueue = [];
let dialogActive = false;

function openDialog(options = {}) {
  return new Promise((resolve) => {
    dialogQueue.push({ options, resolve });
    pumpDialogQueue();
  });
}

function pumpDialogQueue() {
  if (dialogActive) return;
  const next = dialogQueue.shift();
  if (!next) return;
  dialogActive = true;
  renderDialog(next.options).then((value) => {
    dialogActive = false;
    next.resolve(value);
    pumpDialogQueue();
  });
}

function renderDialog(options = {}) {
  return new Promise((resolve) => {
    const overlay = document.createElement("div");
    overlay.className = "dialog-overlay";
    overlay.tabIndex = -1;
    const hasInput = Boolean(options.input);
    overlay.innerHTML = `
      <div class="dialog-card">
        <div class="dialog-head">${escapeHtml(options.title || t("confirm"))}</div>
        <div class="dialog-body">
          ${options.message ? `<div style="margin-bottom:${hasInput ? "10" : "0"}px">${escapeHtml(options.message)}</div>` : ""}
          ${hasInput ? `<input id="dialogInput" class="text-input" value="${escapeAttr(options.value || "")}" placeholder="${escapeAttr(options.placeholder || "")}" />` : ""}
        </div>
        <div class="dialog-actions">
          <button class="secondary-btn" type="button" data-dialog-cancel>${t("cancel")}</button>
          <button class="primary-btn" type="button" data-dialog-ok>${t("confirm")}</button>
        </div>
      </div>`;
    document.body.appendChild(overlay);
    const input = overlay.querySelector("#dialogInput");
    const done = (value) => {
      overlay.remove();
      resolve(value);
    };
    overlay.querySelector("[data-dialog-cancel]").onclick = () => done(null);
    overlay.querySelector("[data-dialog-ok]").onclick = () => done(hasInput ? input.value : true);
    overlay.addEventListener("click", (event) => {
      if (event.target === overlay) done(null);
    });
    overlay.addEventListener("keydown", (event) => {
      if (event.isComposing || event.keyCode === 229) return;
      if (event.key === "Escape") { event.preventDefault(); done(null); }
      if (event.key === "Enter" && hasInput) { event.preventDefault(); done(input.value); }
    });
    setTimeout(() => (hasInput ? input : overlay).focus(), 0);
  });
}

/* -------------------------------------------------------------------------- */
/* API client                                                                 */
/* -------------------------------------------------------------------------- */

const API = {
  async request(path, options = {}) {
    const {
      method = "GET",
      body,
      timeout = 2500,
      headers = {}
    } = options;
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeout);
    try {
      const response = await fetch(path, {
        method,
        headers: {
          Accept: "application/json",
          ...(body !== undefined ? { "Content-Type": "application/json" } : {}),
          ...headers
        },
        body: body !== undefined ? JSON.stringify(body) : undefined,
        signal: controller.signal
      });
      if (!response.ok) {
        let detail = `${response.status} ${response.statusText}`.trim();
        try {
          const failure = await response.json();
          detail = failure?.error || failure?.message || detail;
        } catch {
          // Keep the HTTP status fallback when the error body is not JSON.
        }
        const error = new Error(detail);
        error.status = response.status;
        throw error;
      }
      const contentType = response.headers.get("content-type") || "";
      if (contentType.includes("application/json")) return await response.json();
      const text = await response.text();
      if (!text) return {};
      try { return JSON.parse(text); } catch { return text; }
    } finally {
      clearTimeout(timer);
    }
  }
};

// Session-level operations (pin / archive / rename / delete / ...) are
// persisted through /api/sessions/action; /api/chat/* only carries the
// message pipeline (send / steer / followup / abort / fork / queue).
function sessionAction(action, payload = {}) {
  if (!state.backendOnline) return Promise.resolve();
  const body = { action, ...payload };
  if (body.sessionId == null && body.conversationId != null) {
    body.sessionId = body.conversationId;
  }
  delete body.conversationId;
  return API.request("/api/sessions/action", { method: "POST", body, timeout: 5000 }).catch(() => {});
}

/* -------------------------------------------------------------------------- */
/* State normalization                                                        */
/* -------------------------------------------------------------------------- */

const expandedProjectIds = new Set();

function normalizeLocalPath(value) {
  let normalized = String(value || "").trim().replace(/\\/g, "/");
  if (!normalized) return "";
  if (normalized !== "/") normalized = normalized.replace(/\/+$/, "");
  const windowsPath = /^[a-z]:\//i.test(normalized) || normalized.startsWith("//");
  return windowsPath ? normalized.toLowerCase() : normalized;
}

function sameLocalPath(left, right) {
  const normalizedLeft = normalizeLocalPath(left);
  const normalizedRight = normalizeLocalPath(right);
  return Boolean(normalizedLeft && normalizedRight && normalizedLeft === normalizedRight);
}

function projectMatchesConversation(conversation, project) {
  if (!conversation || !project) return false;
  const cwd = conversation.cwd || conversation.projectPath || "";
  return conversation.projectId === project.id
    || sameLocalPath(cwd, project.path)
    || sameLocalPath(cwd, project.id);
}

function findProjectByReference(projectId, cwd, name = "") {
  const rawId = String(projectId || "").trim();
  const rawCwd = String(cwd || "").trim();
  const rawName = String(name || "").trim();
  return (state.projects || []).find((project) =>
    (rawId && project.id === rawId)
    || sameLocalPath(project.id, rawId)
    || sameLocalPath(project.path, rawId)
    || sameLocalPath(project.path, rawCwd)
    || sameLocalPath(project.id, rawCwd)
    || (rawName && project.name === rawName)
  ) || null;
}

function finiteNumber(...values) {
  for (const value of values) {
    if (value === null || value === undefined || value === "") continue;
    const number = Number(value);
    if (Number.isFinite(number)) return number;
  }
  return null;
}

function clampPercent(value) {
  const number = finiteNumber(value);
  return number == null ? 0 : Math.min(100, Math.max(0, number));
}

function formatPercent(value) {
  return `${Math.round(clampPercent(value) * 10) / 10}%`;
}

function normalizeContextBreakdown(input) {
  if (!Array.isArray(input)) return null;
  return input.map((part, index) => ({
    label: String(part?.label || part?.name || `Item ${index + 1}`),
    pct: clampPercent(part?.pct ?? part?.percent ?? 0),
    color: String(part?.color || "")
  }));
}

function extractContextMetrics(raw = {}, explicitUsage = null, fallbackContextWindow = 0) {
  const root = raw && typeof raw === "object" ? raw : {};
  const nestedUsage = root.usage && typeof root.usage === "object" ? root.usage : null;
  const usage = explicitUsage && typeof explicitUsage === "object"
    ? explicitUsage
    : nestedUsage || root;
  const contextUsage = root.contextUsage && typeof root.contextUsage === "object"
    ? root.contextUsage
    : usage.contextUsage && typeof usage.contextUsage === "object"
      ? usage.contextUsage
      : {};
  const input = finiteNumber(usage.input, usage.inputTokens, usage.input_tokens, root.input, root.inputTokens);
  const output = finiteNumber(usage.output, usage.outputTokens, usage.output_tokens, root.output, root.outputTokens);
  const cacheRead = finiteNumber(usage.cacheRead, usage.cacheReadTokens, usage.cache_read_tokens, usage.cache_read, root.cacheRead);
  const cacheWrite = finiteNumber(usage.cacheWrite, usage.cacheWriteTokens, usage.cache_write_tokens, usage.cache_write, root.cacheWrite);
  const computedTotal = [input, output, cacheRead, cacheWrite].reduce((sum, value) => sum + (value || 0), 0);
  const totalTokens = finiteNumber(
    root.totalTokens,
    root.total_tokens,
    nestedUsage?.totalTokens,
    nestedUsage?.total_tokens,
    usage.totalTokens,
    usage.total_tokens,
    usage.total,
    computedTotal > 0 ? computedTotal : null
  );
  let contextPct = finiteNumber(
    root.contextPct,
    root.contextPercent,
    contextUsage.percent,
    contextUsage.pct,
    usage.contextPct,
    usage.contextPercent
  );
  const contextWindow = finiteNumber(root.contextWindow, contextUsage.contextWindow, usage.contextWindow)
    ?? (Number(fallbackContextWindow) || null);
  let contextTokens = finiteNumber(root.contextTokens, contextUsage.tokens, usage.contextTokens);
  if (contextTokens == null) {
    const computedContext = [input, cacheRead, cacheWrite].reduce((sum, value) => sum + (value || 0), 0);
    if (computedContext > 0) contextTokens = computedContext;
  }
  if (contextPct == null && contextWindow > 0) {
    const usedTokens = contextTokens ?? totalTokens;
    if (usedTokens != null) contextPct = (usedTokens / contextWindow) * 100;
  }
  let cacheHit = finiteNumber(
    root.cacheHit,
    root.cacheHitRate,
    root.cache_hit_rate,
    usage.cacheHit,
    usage.cacheHitRate,
    usage.cache_hit_rate
  );
  const cacheTotal = (input || 0) + (cacheRead || 0) + (cacheWrite || 0);
  if (cacheHit == null && cacheTotal > 0) cacheHit = ((cacheRead || 0) / cacheTotal) * 100;
  return {
    contextPct: contextPct == null ? null : clampPercent(contextPct),
    cacheHit: cacheHit == null ? null : clampPercent(cacheHit),
    totalTokens: totalTokens == null ? null : Math.max(0, totalTokens),
    contextTokens: contextTokens == null ? null : Math.max(0, contextTokens),
    contextWindow: contextWindow || 0,
    contextBreakdown: normalizeContextBreakdown(root.contextBreakdown)
      ?? normalizeContextBreakdown(usage.contextBreakdown)
  };
}

function applyContextMetrics(conversation, raw = {}, explicitUsage = null, fallbackContextWindow = 0) {
  if (!conversation || !raw || typeof raw !== "object") return null;
  const metrics = extractContextMetrics(raw, explicitUsage, fallbackContextWindow);
  conversation.metrics = conversation.metrics || {};
  if (metrics.contextPct != null) conversation.contextPct = metrics.contextPct;
  if (metrics.cacheHit != null) {
    conversation.cacheHit = metrics.cacheHit;
    conversation.metrics.cache = formatPercent(metrics.cacheHit);
  }
  if (metrics.totalTokens != null) {
    conversation.totalTokens = metrics.totalTokens;
    conversation.metrics.totalTok = fmtTok(metrics.totalTokens);
  }
  if (metrics.contextTokens != null) {
    conversation.contextTokens = metrics.contextTokens;
  }
  if (metrics.contextWindow > 0) {
    conversation.contextWindow = metrics.contextWindow;
  } else if (metrics.contextTokens > 0 && metrics.contextPct > 0) {
    conversation.contextWindow = Math.round(metrics.contextTokens / (metrics.contextPct / 100));
  }
  if (metrics.contextBreakdown != null) conversation.contextBreakdown = metrics.contextBreakdown;
  return metrics;
}

function parseDiffStats(diff) {
  let additions = 0;
  let deletions = 0;
  for (const line of String(diff || "").split("\n")) {
    if (line.startsWith("+") && !line.startsWith("+++")) additions++;
    if (line.startsWith("-") && !line.startsWith("---")) deletions++;
  }
  return { additions, deletions };
}

function normalizeFile(input, extras = {}) {
  if (!input) return null;
  if (typeof input === "string") {
    const existing = (state.files || []).find((file) => file.path === input);
    const diff = extras.diff || existing?.diff || "";
    const stats = parseDiffStats(diff);
    return {
      path: input,
      diff,
      additions: Number.isFinite(Number(extras.additions)) ? Number(extras.additions) : stats.additions,
      deletions: Number.isFinite(Number(extras.deletions)) ? Number(extras.deletions) : stats.deletions,
      status: extras.status || "modified"
    };
  }
  const raw = input || {};
  const path = raw.path || raw.file || raw.filename || raw.name || String(input);
  const diff = raw.diff || raw.patch || extras.diff || "";
  const stats = parseDiffStats(diff);
  return {
    path,
    diff,
    absPath: raw.absPath || "",
    additions: Number.isFinite(Number(raw.additions ?? raw.added ?? raw.linesAdded ?? extras.additions))
      ? Number(raw.additions ?? raw.added ?? raw.linesAdded ?? extras.additions)
      : stats.additions,
    deletions: Number.isFinite(Number(raw.deletions ?? raw.deleted ?? raw.linesDeleted ?? extras.deletions))
      ? Number(raw.deletions ?? raw.deleted ?? raw.linesDeleted ?? extras.deletions)
      : stats.deletions,
    status: raw.status || extras.status || "modified"
  };
}

function normalizeFiles(input) {
  if (!Array.isArray(input)) return [];
  return input.map((item) => normalizeFile(item)).filter(Boolean);
}

const IMAGE_EXTENSION_MIME = {
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".gif": "image/gif",
  ".webp": "image/webp",
  ".bmp": "image/bmp",
  ".svg": "image/svg+xml",
  ".ico": "image/x-icon",
  ".avif": "image/avif"
};

function attachmentId(prefix = "a") {
  return `${prefix}_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`;
}

function imageMimeForPath(value) {
  const path = String(value || "").trim();
  const dot = path.lastIndexOf(".");
  if (dot < 0) return "";
  return IMAGE_EXTENSION_MIME[path.slice(dot).toLowerCase()] || "";
}

function isImageMime(value) {
  return /^image\//i.test(String(value || "").trim());
}

function isImageAttachment(attachment) {
  if (!attachment) return false;
  if (attachment.kind === "image") return true;
  if (attachment.kind === "file" || attachment.kind === "folder") return false;
  return isImageMime(attachment.mimeType || attachment.type) || Boolean(imageMimeForPath(attachment.name || attachment.path));
}

function isImageFile(file) {
  return Boolean(file && (isImageMime(file.type) || imageMimeForPath(file.name)));
}

function attachmentNameFromPath(value) {
  const path = String(value || "").trim();
  return path.split(/[\\/]/).filter(Boolean).pop() || path;
}

function stripDataUrl(value) {
  const text = String(value || "");
  const comma = text.indexOf(",");
  return comma >= 0 ? text.slice(comma + 1) : text;
}

function parseDataUrl(value) {
  const text = String(value || "").trim();
  const match = /^data:([^;,]+)?(?:;[^,]*)?,(.*)$/is.exec(text);
  if (!match) return null;
  return {
    mimeType: String(match[1] || "image/png").trim() || "image/png",
    data: match[2] || ""
  };
}

function attachmentDataUrl(attachment) {
  if (!attachment) return "";
  const url = String(attachment.url || attachment.previewUrl || "").trim();
  if (/^(data:image\/|blob:|https?:\/\/)/i.test(url)) return url;
  let data = String(attachment.data || attachment.base64 || "").trim();
  if (data.startsWith("data:image/")) return data;
  if (!data) return "";
  data = stripDataUrl(data);
  const mime = attachment.mimeType || attachment.type || "image/png";
  return `data:${mime};base64,${data}`;
}

function normalizeImageAttachment(raw, index = 0) {
  if (!raw) return null;
  if (typeof raw === "string") {
    return raw
      ? {
          id: attachmentId("img"),
          kind: "image",
          name: `image-${index + 1}`,
          url: raw,
          mimeType: "image/png",
          type: "image/png"
        }
      : null;
  }
  let url = String(raw.url || raw.dataUrl || raw.previewUrl || raw.src || "").trim();
  let data = String(raw.data || raw.base64 || "").trim();
  let mimeType = String(raw.mimeType || raw.mime_type || raw.media_type || "").trim();
  if (!mimeType && isImageMime(raw.type)) mimeType = String(raw.type);
  if (url.startsWith("data:")) {
    const parsed = parseDataUrl(url);
    if (parsed) {
      if (!mimeType) mimeType = parsed.mimeType;
      if (!data) data = parsed.data;
    }
  }
  if (!url && data) {
    mimeType = mimeType || "image/png";
    url = `data:${mimeType};base64,${stripDataUrl(data)}`;
  }
  if (!url) return null;
  if (!mimeType) {
    const parsed = parseDataUrl(url);
    mimeType = parsed?.mimeType || "image/png";
  }
  return {
    id: String(raw.id || attachmentId("img")),
    kind: "image",
    name: String(raw.name || raw.fileName || raw.filename || `image-${index + 1}`),
    url,
    data,
    mimeType,
    type: mimeType
  };
}

function normalizePathAttachment(raw, index = 0) {
  if (!raw) return null;
  const path = String(raw.path || raw.filePath || raw.absolutePath || raw.name || "").trim();
  if (!path) return null;
  const kind = raw.kind === "folder" ? "folder" : "file";
  return {
    id: String(raw.id || attachmentId(kind === "folder" ? "f" : "p")),
    kind,
    name: String(raw.name || attachmentNameFromPath(path) || path),
    path
  };
}

function normalizeAttachment(raw, index = 0) {
  if (!raw) return null;
  if (typeof raw === "string") return normalizeImageAttachment(raw, index);
  if (raw.kind === "folder" || raw.kind === "file") return normalizePathAttachment(raw, index);
  if (raw.path && !raw.url && !raw.data) return normalizePathAttachment(raw, index);
  return normalizeImageAttachment(raw, index);
}

function normalizeAttachments(rawAttachments = [], rawImages = []) {
  const result = [];
  const seen = new Set();
  const push = (attachment) => {
    if (!attachment) return;
    const imageName = String(attachment.name || "");
    const key = attachment.kind === "image"
      ? (/^image-\d+$/i.test(imageName)
          ? `image:${attachment.url || attachment.data || imageName}`
          : `image:name:${imageName}`)
      : `${attachment.kind}:${String(attachment.path || "").toLowerCase()}`;
    if (seen.has(key)) return;
    seen.add(key);
    result.push(attachment);
  };
  (Array.isArray(rawAttachments) ? rawAttachments : []).forEach((item, index) => push(normalizeAttachment(item, index)));
  (Array.isArray(rawImages) ? rawImages : []).forEach((item, index) => push(normalizeImageAttachment(item, index)));
  return result;
}

function isAttachmentPlaceholder(value) {
  const text = String(value || "").trim();
  return text === t("imageMessage") || text === "[图片]" || text === "[Image]" || text === "[image]";
}

function extractPathMentions(value) {
  let text = String(value || "");
  const attachments = [];
  const add = (rawPath) => {
    const path = String(rawPath || "").trim().replace(/[\\/]+$/, "");
    if (!path) return;
    if (!attachments.some((item) => item.path.toLowerCase() === path.toLowerCase())) {
      attachments.push({
        id: attachmentId("p"),
        kind: /[\\/]$/.test(String(rawPath || "")) ? "folder" : "file",
        name: attachmentNameFromPath(path),
        path
      });
    }
  };
  text = text.replace(/@"([^"\r\n]+)"/g, (_, path) => {
    add(path);
    return " ";
  });
  text = text.replace(/(^|[\s])@((?:[A-Za-z]:[\\/]|\\\\)[^\s"<>|?*]+)/g, (_, prefix, path) => {
    add(path);
    return prefix;
  });
  text = text.replace(/[ \t]+\n/g, "\n").replace(/\n{3,}/g, "\n\n").trim();
  return { text, attachments };
}

function normalizeTools(input) {
  if (!Array.isArray(input)) return [];
  return input.map((tool, index) => {
    if (typeof tool === "string") {
      return { id: "", name: "", ok: true, running: false, cmd: tool, time: "", output: "" };
    }
    return {
      id: String(tool.id || tool.toolCallId || ""),
      name: String(tool.name || tool.toolName || ""),
      ok: tool.ok ?? tool.success ?? tool.status !== "error",
      running: Boolean(tool.running),
      cmd: tool.cmd || tool.command || tool.name || tool.tool || `tool ${index + 1}`,
      time: tool.time || tool.duration || (tool.durationMs ? fmtShortDuration(tool.durationMs) : ""),
      output: tool.output || tool.result || tool.message || ""
    };
  });
}

function extractInlineSkillBlocks(text) {
  const source = String(text || "");
  if (!source.includes("<skill ")) return { text: source, skills: [] };
  const skills = [];
  const cleaned = source.replace(/<skill\s+name="([^"]+)"[^>]*>[\s\S]*?<\/skill>\s*/g, (_, name) => {
    if (name && !skills.includes(name)) skills.push(name);
    return "";
  }).trim();
  if (!skills.length) return { text: source, skills: [] };
  return { text: cleaned, skills };
}

function normalizeTurn(raw = {}, index = 0) {
  const rawUser = raw.user ?? raw.prompt ?? raw.input ?? "";
  const reply = raw.reply ?? raw.answer ?? raw.text ?? raw.output ?? contentText(raw.content) ?? "";
  const turnFiles = normalizeFiles(raw.files || raw.filesChanged || raw.changedFiles);
  const rawSkills = Array.isArray(raw.skills)
    ? raw.skills
    : Array.isArray(raw.selectedSkills) ? raw.selectedSkills : [];
  const extracted = extractInlineSkillBlocks(rawUser);
  const pathExtraction = extractPathMentions(extracted.text);
  const attachments = normalizeAttachments(raw.attachments, raw.images);
  for (const attachment of pathExtraction.attachments) {
    if (!attachments.some((item) => item.kind !== "image" && item.path.toLowerCase() === attachment.path.toLowerCase())) {
      attachments.push(attachment);
    }
  }
  const images = attachments
    .filter((attachment) => attachment.kind === "image")
    .map((attachment) => ({ url: attachmentDataUrl(attachment), name: attachment.name }))
    .filter((image) => image.url);
  let rawAnchor = raw.anchor && !String(raw.anchor).includes("<skill ")
    ? extractPathMentions(raw.anchor).text.trim()
    : "";
  if (isAttachmentPlaceholder(rawAnchor)) rawAnchor = "";
  const anchorText = rawAnchor || pathExtraction.text || attachments[0]?.name || t("imageMessage");
  return {
    id: String(raw.id || `turn_${index + 1}`),
    entryId: raw.entryId || raw.entry_id || raw.userEntryId || raw.messageEntryId || "",
    assistantEntryId: raw.assistantEntryId || raw.assistant_entry_id || "",
    anchor: rawAnchor || raw.title || `${t("task")} · ${String(anchorText).slice(0, 36)}`,
    duration: raw.duration || (raw.durationMs ? fmtDuration(raw.durationMs / 1000) : ""),
    user: pathExtraction.text,
    skills: [...new Set([...rawSkills, ...extracted.skills].map((skill) => String(skill || "").trim()).filter(Boolean))],
    thinking: raw.thinking || raw.reasoning || "",
    tools: normalizeTools(raw.tools || raw.toolCalls),
    reply,
    files: turnFiles,
    turnFilesResolved: Boolean(raw.turnFilesResolved) || turnFiles.length > 0,
    attachments,
    images,
    pending: Boolean(raw.pending)
  };
}

function normalizeConversation(raw = {}, index = 0) {
  const rawCwd = raw.cwd || raw.projectPath || raw.project_path || "";
  const rawProjectId = raw.projectId || raw.project_id || "";
  const project = findProjectByReference(rawProjectId, rawCwd, raw.project);
  const context = extractContextMetrics(raw);
  const rawMetrics = raw.metrics && typeof raw.metrics === "object" ? raw.metrics : {};
  let turns = Array.isArray(raw.turns) ? raw.turns.map(normalizeTurn) : [];
  if (!turns.length && Array.isArray(raw.messages)) {
    let current = null;
    for (const message of raw.messages) {
      const role = message.role || message.type;
      const text = contentText(message.content ?? message.text ?? message.message);
      if (role === "user") {
        if (current) turns.push(current);
        current = normalizeTurn({ user: text, reply: "", id: message.id, images: contentImages(message.content) }, turns.length);
      } else if (role === "assistant") {
        if (!current) current = normalizeTurn({ user: "", reply: text, id: message.id }, turns.length);
        else current.reply = text;
      }
    }
    if (current) turns.push(current);
  }
  return {
    id: String(raw.id || raw.sessionId || `c_${index + 1}`),
    sessionId: String(raw.sessionId || raw.session_id || ((raw.filePath || raw.sessionPath) && raw.id ? raw.id : "") || ""),
    sessionPath: String(raw.sessionPath || raw.session_path || raw.filePath || raw.file_path || ""),
    parentSessionPath: String(raw.parentSessionPath || raw.parent_session_path || ""),
    cwd: String(rawCwd || project?.path || ""),
    lastEntryId: String(raw.lastEntryId || raw.last_entry_id || raw.leafId || ""),
    title: raw.title || raw.name || `Conversation ${index + 1}`,
    projectId: project?.id || rawProjectId || null,
    pinned: Boolean(raw.pinned),
    unread: Boolean(raw.unread),
    archived: Boolean(raw.archived),
    running: Boolean(raw.running),
    contextPct: context.contextPct ?? 0,
    contextBreakdown: context.contextBreakdown || [],
    cacheHit: context.cacheHit ?? 0,
    totalTokens: context.totalTokens ?? 0,
    contextTokens: context.contextTokens ?? 0,
    contextWindow: context.contextWindow || 0,
    model: String(raw.model || ""),
    provider: String(raw.provider || ""),
    metrics: {
      ttft: rawMetrics.ttft || raw.ttft || "0.0s",
      tps: rawMetrics.tps || raw.tps || "0 token/s",
      totalTok: context.totalTokens != null ? fmtTok(context.totalTokens) : (rawMetrics.totalTok || "0 tok"),
      cache: context.cacheHit != null ? formatPercent(context.cacheHit) : (rawMetrics.cache || "0%")
    },
    turns,
    files: normalizeFiles(raw.files)
  };
}

function normalizeProject(raw = {}, index = 0) {
  return {
    id: String(raw.id || `p_${index + 1}`),
    name: raw.name || raw.title || `Project ${index + 1}`,
    path: raw.path || raw.root || raw.projectPath || ""
  };
}

function rekeyConversation(oldId, newId) {
  if (!oldId || !newId || oldId === newId) return;
  if (state.activeConvId === oldId) state.activeConvId = newId;
  const run = activeRuns.get(oldId);
  if (run) {
    activeRuns.delete(oldId);
    run.conversationId = newId;
    activeRuns.set(newId, run);
  }
  for (const item of state.queue || []) {
    if (item && item.conversationId === oldId) item.conversationId = newId;
  }
  if (state.reviewFiles && state.reviewFiles.conversationId === oldId) {
    state.reviewFiles.conversationId = newId;
  }
  const detailReq = sessionDetailRequests.get(oldId);
  if (detailReq) {
    sessionDetailRequests.delete(oldId);
    sessionDetailRequests.set(newId, detailReq);
  }
  const pendingRender = pendingStreamRenders.get(oldId);
  if (pendingRender !== undefined) {
    pendingStreamRenders.delete(oldId);
    pendingStreamRenders.set(newId, pendingRender);
  }
}

function mergeConversationList(rawList) {
  const incoming = Array.isArray(rawList) ? rawList : [];
  const byId = new Map(state.conversations.map((conversation) => [conversation.id, conversation]));
  const bySessionId = new Map();
  const bySessionPath = new Map();
  for (const conversation of state.conversations) {
    if (conversation.sessionId) bySessionId.set(conversation.sessionId, conversation);
    if (conversation.sessionPath) bySessionPath.set(normalizeDiffPathKey(conversation.sessionPath), conversation);
  }
  const merged = [];
  const seen = new Set();
  for (const raw of incoming) {
    const rawId = String(raw.id || "");
    const rawSessionId = String(raw.sessionId || raw.session_id || "");
    const rawSessionPath = String(raw.filePath || raw.sessionPath || raw.session_path || "");
    const existing = (rawId ? byId.get(rawId) : null)
      || (rawSessionId ? bySessionId.get(rawSessionId) : null)
      || (rawSessionPath ? bySessionPath.get(normalizeDiffPathKey(rawSessionPath)) : null);
    const normalized = normalizeConversation(raw, merged.length);
    if (existing) {
      if (seen.has(existing)) continue;
      seen.add(existing);
      const oldId = existing.id;
      const liveTurns = existing.turns;
      const liveRunning = existing.running;
      const liveMetrics = existing.metrics;
      const liveClientConvId = existing.clientConvId || (oldId !== normalized.id ? oldId : "");
      Object.assign(existing, normalized);
      if (liveClientConvId) existing.clientConvId = liveClientConvId;
      if (oldId && existing.id && oldId !== existing.id) {
        rekeyConversation(oldId, existing.id);
      }
      if (liveRunning && Array.isArray(liveTurns) && liveTurns.length) {
        existing.turns = liveTurns;
        existing.metrics = liveMetrics;
        existing.running = true;
      } else if (liveTurns?.length && !normalized.turns.length) {
        existing.turns = liveTurns;
      }
      merged.push(existing);
    } else {
      merged.push(normalized);
    }
  }
  for (const conversation of state.conversations) {
    if (seen.has(conversation)) continue;
    const isLocalDraft = !conversation.sessionId && !conversation.sessionPath;
    const keepDraft = isLocalDraft && (conversation.id === state.activeConvId || (conversation.turns || []).length > 0);
    if (conversation.running || keepDraft || conversation.id === state.activeConvId) {
      merged.unshift(conversation);
    }
  }
  state.conversations = merged;
}

function normalizeModel(raw = {}, index = 0) {
  const provider = raw.provider || raw.providerName || "custom";
  const id = raw.id || raw.model || `model_${index + 1}`;
  const nativeThink = Boolean(raw.nativeThink ?? raw.reasoning ?? raw.supportsThinking ?? (Array.isArray(raw.efforts) && raw.efforts.length));
  // Prefer the levels the backend derived from the model's thinkingLevelMap so
  // the picker only ever shows levels pi will actually send; fall back to the
  // classic ladder for models without map data.
  const efforts = Array.isArray(raw.efforts) && raw.efforts.length
    ? raw.efforts
    : Array.isArray(raw.thinkingLevels) && raw.thinkingLevels.length
      ? raw.thinkingLevels
      : nativeThink ? ["off", "low", "medium", "high", "ultra"] : [];
  const defaultIdx = efforts.indexOf("medium");
  return {
    id: String(id),
    name: raw.name || raw.displayName || `${id} (${provider})`,
    provider,
    baseUrl: raw.baseUrl || raw.baseURL || "",
    api: raw.api || "openai",
    nativeThink,
    contextWindow: Number(raw.contextWindow ?? raw.context_window ?? 0) || 0,
    source: raw.source || raw.origin || "",
    efforts,
    effortIdx: Number.isInteger(raw.effortIdx) ? raw.effortIdx : Math.max(0, defaultIdx >= 0 ? defaultIdx : Math.floor((efforts.length - 1) / 2))
  };
}

function extractModels(root) {
  const out = [];
  const push = (item, provider) => {
    const merged = typeof item === "string" ? { id: item } : { ...item };
    if (provider && !merged.provider) merged.provider = provider;
    out.push(normalizeModel(merged, out.length));
  };
  if (Array.isArray(root)) {
    root.forEach((item) => push(item));
    return out;
  }
  if (!root || typeof root !== "object") return out;
  const list = root.models || root.modelList || root.data;
  if (Array.isArray(list)) {
    list.forEach((item) => push(item));
  }
  if (root.providers && typeof root.providers === "object") {
    for (const [provider, config] of Object.entries(root.providers)) {
      for (const model of config?.models || []) push(model, provider);
    }
  }
  return out;
}

function normalizeMcpServers(raw) {
  if (!raw) return [];
  const out = [];
  let source = [];
  if (Array.isArray(raw)) {
    source = raw;
  } else if (Array.isArray(raw.mcpServers)) {
    source = raw.mcpServers;
  } else if (raw.mcpServers && typeof raw.mcpServers === "object") {
    source = Object.entries(raw.mcpServers).map(([id, value]) => ({ id, ...(value || {}) }));
  } else if (Array.isArray(raw.servers)) {
    source = raw.servers;
  } else if (raw.servers && typeof raw.servers === "object") {
    source = Object.entries(raw.servers).map(([id, value]) => ({ id, ...(value || {}) }));
  } else if (typeof raw === "object") {
    source = Object.entries(raw)
      .filter(([id]) => !id.startsWith("$") && id !== "autoEnableCodemode")
      .map(([id, value]) => ({ id, ...(value || {}) }));
  }
  for (const item of source) {
    if (!item || typeof item !== "object") continue;
    const transport = item.transport || item.type || (item.url ? "http" : "stdio");
    out.push({
      id: String(item.id || item.name || `mcp_${out.length + 1}`),
      displayName: item.displayName || item.title || "",
      transport,
      command: item.command || "",
      args: Array.isArray(item.args) ? item.args.join(" ") : (item.args || ""),
      env: item.env && typeof item.env === "object" ? Object.entries(item.env).map(([key, value]) => `${key}=${value}`).join(", ") : (item.env || ""),
      tools: Number(item.tools ?? item.toolCount ?? 0),
      enabled: item.enabled !== false,
      status: item.status || "",
      testStatus: item.testStatus || "",
      testLatency: item.testLatency || null
    });
  }
  return out;
}

function normalizeExtensions(raw) {
  if (!raw) return [];
  let source = [];
  if (Array.isArray(raw)) source = raw;
  else if (Array.isArray(raw.extensions)) source = raw.extensions;
  else if (raw.extensions && typeof raw.extensions === "object") {
    source = Object.entries(raw.extensions).map(([id, value]) => ({ id, ...(typeof value === "object" ? value : { path: String(value) }) }));
  } else if (typeof raw === "object") {
    source = Object.entries(raw).map(([id, value]) => ({ id, ...(typeof value === "object" ? value : { path: String(value) }) }));
  }
  return source.map((item, index) => {
    if (typeof item === "string") return { id: item.split(/[\\/]/).pop().replace(/\.[^.]+$/, ""), path: item, enabled: true };
    return {
      id: String(item.id || item.name || `extension_${index + 1}`),
      path: item.path || item.file || "",
      enabled: item.enabled !== false
    };
  });
}

function normalizeSkills(raw) {
  if (!raw) return [];
  let source = [];
  if (Array.isArray(raw)) source = raw;
  else if (Array.isArray(raw.skills)) source = raw.skills;
  else if (raw.skills && typeof raw.skills === "object") {
    source = Object.entries(raw.skills).map(([id, value]) => ({ id, ...(typeof value === "object" ? value : { desc: String(value) }) }));
  } else if (typeof raw === "object") {
    source = Object.entries(raw).map(([id, value]) => ({ id, ...(typeof value === "object" ? value : { desc: String(value) }) }));
  }
  return source.map((item, index) => {
    if (typeof item === "string") {
      return { id: item, name: item, desc: "", path: "", dir: "", enabled: true };
    }
    const path = String(item.path || item.file || "");
    const dir = String(item.dir || item.directory || (path && !/\.md$/i.test(path) ? path : "") || "");
    return {
      id: String(item.id || item.name || `skill_${index + 1}`),
      name: String(item.name || item.id || ""),
      desc: item.desc || item.description || "",
      path,
      dir,
      scope: item.scope || "",
      enabled: item.enabled !== false
    };
  });
}

function loadSkillEnabledOverrides() {
  try {
    const raw = localStorage.getItem(SKILL_PREFS_KEY);
    const parsed = raw ? JSON.parse(raw) : null;
    return parsed && typeof parsed === "object" && !Array.isArray(parsed) ? parsed : {};
  } catch {
    return {};
  }
}

function skillOverrideKey(skill) {
  return String(skill?.path || skill?.dir || skill?.id || "");
}

function applySkillEnabledOverrides(skills) {
  const overrides = loadSkillEnabledOverrides();
  for (const skill of skills || []) {
    const override = overrides[skillOverrideKey(skill)];
    if (typeof override === "boolean") skill.enabled = override;
    else if (typeof skill.enabled !== "boolean") skill.enabled = true;
  }
  return skills;
}

function saveSkillEnabledOverride(skill, enabled) {
  const overrides = loadSkillEnabledOverrides();
  const key = skillOverrideKey(skill);
  if (key) overrides[key] = Boolean(enabled);
  try {
    localStorage.setItem(SKILL_PREFS_KEY, JSON.stringify(overrides));
  } catch {
    // Keep the in-memory skill.enabled state when localStorage is unavailable.
  }
}

function skillGroupName(skill) {
  const rawDir = String(skill?.dir || "").trim();
  const source = String(skill?.path || rawDir || "").replace(/\\/g, "/").trim();
  const fallbackLabel = state.language === "en" ? "Other" : "其他";
  if (!source) return fallbackLabel;
  const parts = source.split("/").filter(Boolean);
  const lower = parts.map((part) => part.toLowerCase());
  const magpieIndex = lower.lastIndexOf("magpie-skills");
  if (magpieIndex !== -1) return parts[magpieIndex];
  const knownRoots = [
    [".pi", "agent", "skills"],
    [".agents", "skills"],
    [".claude", "skills"],
    [".codex", "skills"]
  ];
  for (const sequence of knownRoots) {
    for (let i = 0; i <= lower.length - sequence.length; i++) {
      if (sequence.every((segment, offset) => lower[i + offset] === segment)) {
        return parts.slice(i, i + sequence.length).join("/");
      }
    }
  }
  const skillsIndex = lower.lastIndexOf("skills");
  if (skillsIndex !== -1) {
    let start = skillsIndex;
    while (start > 0 && parts[start - 1].startsWith(".")) start--;
    const tail = parts.slice(start, skillsIndex + 1);
    if (tail.length > 1) return tail.join("/");
    return parts.slice(Math.max(0, skillsIndex - 1), skillsIndex + 1).join("/");
  }
  const dirParts = String(rawDir || source)
    .replace(/\\/g, "/")
    .replace(/\/+$/, "")
    .split("/")
    .filter(Boolean);
  if (/\.md$/i.test(dirParts[dirParts.length - 1] || "")) dirParts.pop();
  return dirParts[dirParts.length - 2] || dirParts[dirParts.length - 1] || fallbackLabel;
}

function ensureState() {
  state.theme = state.theme === "dark" ? "dark" : "light";
  state.language = normalizeLanguage(state.language);
  state.sparkleEnabled = state.sparkleEnabled !== false;
  state.autoUpdate = state.autoUpdate !== false;
  state.privacyRedact = state.privacyRedact !== false;
  state.codemodeEnabled = state.codemodeEnabled !== false;
  state.memlogEnabled = state.memlogEnabled !== false;
  state.toolPreset = state.toolPreset || "default";
  state.mcpExposure = state.mcpExposure || "codemode";
  state.memlogDataDir = state.memlogDataDir || "~/.pi/agent/memlog";
  state.authModeIndex = Number.isInteger(state.authModeIndex) ? state.authModeIndex : 0;
  state.modelIndex = Number.isInteger(state.modelIndex) ? state.modelIndex : 0;
  state.windowMaximized = Boolean(state.windowMaximized);
  state.backendOnline = Boolean(state.backendOnline);
  state.settingsLoaded = Boolean(state.settingsLoaded);
  state.modelsLoadedFromApi = Boolean(state.modelsLoadedFromApi);
  state.heatmapCache = state.heatmapCache || {};
  state.heatmapRequests = state.heatmapRequests || {};
  state.queue = Array.isArray(state.queue) ? state.queue : [];
  state.extensionStatuses = state.extensionStatuses && typeof state.extensionStatuses === "object" ? state.extensionStatuses : {};
  state.extensionWidgets = state.extensionWidgets && typeof state.extensionWidgets === "object" ? state.extensionWidgets : {};
  state.attachments = [];
  state.reviewFiles = null;
  state.activeProjectId = state.activeProjectId || null;
  state.mcpFormOpen = Boolean(state.mcpFormOpen);
  state.extFormOpen = Boolean(state.extFormOpen);
  state.skillFormOpen = Boolean(state.skillFormOpen);
  state.newModel = state.newModel || { api: "openai", nativeThink: true };
  state.updateInfo = state.updateInfo && typeof state.updateInfo === "object" ? state.updateInfo : null;
  state.updateChecking = Boolean(state.updateChecking);
  state.updateDownloading = Boolean(state.updateDownloading);

  const legacyShortcuts = new Map((Array.isArray(state.shortcuts) ? state.shortcuts : []).map((item) => [item.id, item.keys]));
  const savedShortcuts = state._savedShortcutKeys || {};
  state.shortcuts = SHORTCUT_DEFS.map((def) => ({
    id: def.id,
    nameKey: def.nameKey,
    def: def.def,
    keys: savedShortcuts?.[def.id] ?? legacyShortcuts.get(def.id) ?? def.def
  }));

  state.projects = Array.isArray(state.projects) ? state.projects.map(normalizeProject) : [];
  state.conversations = Array.isArray(state.conversations) ? state.conversations : [];
  state.models = Array.isArray(state.models) ? state.models.map(normalizeModel) : [];
  state.modelIndex = state.models.length ? Math.min(state.modelIndex, state.models.length - 1) : 0;
  applySavedModelSelection();
  state.mcpServers = normalizeMcpServers(state.mcpServers || []);
  state.extensions = normalizeExtensions(state.extensions || []);
  state.allSkills = applySkillEnabledOverrides(normalizeSkills(state.allSkills || []));
  state.files = normalizeFiles(state.files || []);

  for (const conversation of state.conversations) {
    conversation.pinned = Boolean(conversation.pinned);
    conversation.unread = Boolean(conversation.unread);
    conversation.archived = Boolean(conversation.archived);
    conversation.running = Boolean(conversation.running);
    conversation.metrics = conversation.metrics || { ttft: "0.0s", tps: "0 token/s", totalTok: "0 tok", cache: "0%" };
    conversation.turns = (Array.isArray(conversation.turns) ? conversation.turns : []).map((turn, index) => {
      if (turn && turn.pending) return turn;
      const normalized = normalizeTurn(turn, index);
      Object.assign(turn, normalized);
      if (normalized.files.length) normalized.turnFilesResolved = true;
      return turn;
    });
    if (!conversation.files.length) {
      const fromTurns = conversation.turns.flatMap((turn) => turn.files);
      conversation.files = fromTurns;
    }
  }

  if (!state.conversations.length) {
    state.conversations.push(makeNewConversation());
  }
  if (!state.conversations.some((conversation) => conversation.id === state.activeConvId && !conversation.archived)) {
    const first = state.conversations.find((conversation) => !conversation.archived) || state.conversations[0];
    state.activeConvId = first.id;
  }
  const active = state.conversations.find((conversation) => conversation.id === state.activeConvId);
  if (active && !active.files.length) active.files = collectConvFiles(active);
}

function collectConvFiles(conversation) {
  const map = new Map();
  for (const file of conversation.files || []) {
    const normalized = normalizeFile(file);
    if (normalized) map.set(normalized.path, normalized);
  }
  for (const turn of conversation.turns || []) {
    for (const file of turn.files || []) {
      const normalized = normalizeFile(file);
      if (normalized) map.set(normalized.path, normalized);
    }
  }
  return Array.from(map.values());
}

function makeNewConversation() {
  const projectId = state.activeProjectId || state.projects?.[0]?.id || null;
  const project = state.projects?.find((item) => item.id === projectId);
  return {
    id: `c_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    sessionId: "",
    sessionPath: "",
    parentSessionPath: "",
    cwd: project?.path || "",
    lastEntryId: "",
    title: t("newChat"),
    projectId,
    pinned: false,
    unread: false,
    archived: false,
    running: false,
    contextPct: 0,
    contextBreakdown: [],
    cacheHit: 0,
    totalTokens: 0,
    contextTokens: 0,
    contextWindow: 0,
    model: "",
    provider: "",
    metrics: { ttft: "0.0s", tps: "0 token/s", totalTok: "0 tok", cache: "0%" },
    turns: [],
    files: []
  };
}

function activeConv() {
  return state.conversations.find((conversation) => conversation.id === state.activeConvId) || state.conversations[0];
}

function activeFiles() {
  const conversation = activeConv();
  if (state.rightTab === "review" && state.reviewFiles && state.reviewFiles.conversationId === conversation?.id) {
    return state.reviewFiles.files;
  }
  return conversation ? collectConvFiles(conversation) : [];
}

/* -------------------------------------------------------------------------- */
/* Local persistence                                                          */
/* -------------------------------------------------------------------------- */

function loadLocalPrefs() {
  try {
    const raw = localStorage.getItem(LS_KEY);
    if (!raw) return;
    const saved = JSON.parse(raw);
    for (const key of [
      "theme", "language", "sparkleEnabled", "autoUpdate", "codemodeEnabled",
      "memlogEnabled", "privacyRedact", "toolPreset", "mcpExposure", "memlogDataDir",
      "worktreeEnabled", "authModeIndex", "version"
    ]) {
      if (saved[key] !== undefined) state[key] = saved[key];
    }
    state._savedShortcutKeys = saved.shortcuts && typeof saved.shortcuts === "object" ? saved.shortcuts : {};
    state._savedModelKey = typeof saved.modelKey === "string" ? saved.modelKey : "";
    state._savedModelEfforts = saved.modelEfforts && typeof saved.modelEfforts === "object" ? saved.modelEfforts : {};
  } catch {
    // Ignore a corrupt local preview cache.
  }
}

function persistPrefs() {
  try {
    const shortcuts = Object.fromEntries(state.shortcuts.map((item) => [item.id, item.keys]));
    localStorage.setItem(LS_KEY, JSON.stringify({
      theme: state.theme,
      language: state.language,
      sparkleEnabled: state.sparkleEnabled,
      autoUpdate: state.autoUpdate,
      codemodeEnabled: state.codemodeEnabled,
      memlogEnabled: state.memlogEnabled,
      privacyRedact: state.privacyRedact,
      toolPreset: state.toolPreset,
      mcpExposure: state.mcpExposure,
      memlogDataDir: state.memlogDataDir,
      worktreeEnabled: state.worktreeEnabled,
      authModeIndex: state.authModeIndex,
      version: state.version,
      shortcuts,
      modelKey: chatModelRef(),
      modelEfforts: Object.fromEntries(state.models.map((model) => [modelRefOf(model), model.effortIdx]))
    }));
  } catch {
    // Local preview can still run with in-memory state.
  }
}

function collectSettings() {
  return {
    theme: state.theme,
    language: state.language,
    sparkleEnabled: state.sparkleEnabled,
    autoUpdate: state.autoUpdate,
    codemode: state.codemodeEnabled,
    mcpExposure: state.mcpExposure,
    memlogEnabled: state.memlogEnabled,
    memlogDataDir: state.memlogDataDir,
    privacyRedact: state.privacyRedact,
    toolPreset: state.toolPreset,
    worktreeEnabled: state.worktreeEnabled,
    authModeIndex: state.authModeIndex,
    shortcuts: Object.fromEntries(state.shortcuts.map((item) => [item.id, item.keys]))
  };
}

let settingsSaveTimer = null;

function scheduleSettingsSave() {
  persistPrefs();
  clearTimeout(settingsSaveTimer);
  settingsSaveTimer = setTimeout(() => {
    saveSettingsToServer().catch(() => {});
  }, 500);
}

async function saveSettingsToServer() {
  try {
    await API.request("/api/settings", { method: "PUT", body: collectSettings(), timeout: 2200 });
    return true;
  } catch {
    try {
      await API.request("/api/settings", { method: "POST", body: collectSettings(), timeout: 2200 });
      return true;
    } catch {
      return false;
    }
  }
}

function applySettings(raw) {
  const source = raw?.settings && typeof raw.settings === "object" ? raw.settings : raw;
  if (!source || typeof source !== "object") return;
  if (typeof source.theme === "string") state.theme = source.theme === "dark" ? "dark" : "light";
  if (typeof source.darkMode === "boolean") state.theme = source.darkMode ? "dark" : "light";
  if (source.language || source.lang) state.language = normalizeLanguage(source.language || source.lang);
  if (typeof source.sparkleEnabled === "boolean") state.sparkleEnabled = source.sparkleEnabled;
  if (typeof source.sparkle === "boolean") state.sparkleEnabled = source.sparkle;
  if (typeof source.autoUpdate === "boolean") state.autoUpdate = source.autoUpdate;
  if (typeof source.codemode === "boolean") state.codemodeEnabled = source.codemode;
  if (typeof source.codemodeEnabled === "boolean") state.codemodeEnabled = source.codemodeEnabled;
  if (typeof source.memlogEnabled === "boolean") state.memlogEnabled = source.memlogEnabled;
  if (typeof source.memlog === "boolean") state.memlogEnabled = source.memlog;
  if (typeof source.privacyRedact === "boolean") state.privacyRedact = source.privacyRedact;
  if (typeof source.privacyRedaction === "boolean") state.privacyRedact = source.privacyRedaction;
  if (typeof source.worktreeEnabled === "boolean") state.worktreeEnabled = source.worktreeEnabled;
  if (Number.isInteger(source.authModeIndex)) state.authModeIndex = Math.max(0, source.authModeIndex);
  if (typeof source.toolPreset === "string") state.toolPreset = source.toolPreset;
  if (typeof source.mcpExposure === "string") state.mcpExposure = source.mcpExposure;
  if (typeof source.memlogDataDir === "string" && source.memlogDataDir) state.memlogDataDir = source.memlogDataDir;
  if (source.shortcuts) {
    const map = Array.isArray(source.shortcuts)
      ? Object.fromEntries(source.shortcuts.map((item) => [item.id, item.keys]))
      : source.shortcuts;
    for (const shortcut of state.shortcuts) {
      if (typeof map[shortcut.id] === "string") shortcut.keys = map[shortcut.id];
    }
  }
}

async function loadSettingsFromServer() {
  if (state.settingsLoaded) return;
  try {
    const data = await API.request("/api/settings", { timeout: 1800 });
    applySettings(data);
    state.settingsLoaded = true;
    renderAll();
    renderSettingsPane();
  } catch {
    // Keep the local preview settings.
  }
}

/* -------------------------------------------------------------------------- */
/* Bootstrap & API data                                                       */
/* -------------------------------------------------------------------------- */

function applyBootstrap(raw) {
  const root = raw?.bootstrap && typeof raw.bootstrap === "object"
    ? raw.bootstrap
    : raw?.data?.bootstrap && typeof raw.data.bootstrap === "object"
      ? raw.data.bootstrap
      : raw?.data && typeof raw.data === "object" && !Array.isArray(raw.data)
        ? raw.data
        : raw;
  if (!root || typeof root !== "object") return;
  if (root.settings) {
    applySettings(root.settings);
    state.settingsLoaded = true;
  }
  if (Array.isArray(root.projects)) {
    state.projects = root.projects.map(normalizeProject);
  }
  if (Array.isArray(root.files)) {
    state.files = normalizeFiles(root.files);
  }
  const conversations = root.conversations || root.sessions;
  if (Array.isArray(conversations)) {
    mergeConversationList(conversations);
  }
  const models = extractModels(root.models || root.modelList || root.providers || (Array.isArray(root.models) ? root.models : null));
  if (Array.isArray(root.models) || Array.isArray(root.modelList) || Array.isArray(root.providers) || Array.isArray(models)) {
    state.models = models;
    state.modelIndex = 0;
    state.modelsLoadedFromApi = true;
  }
  const mcpRaw = root.mcpServers || root.mcp || root.mcpConfig;
  if (Array.isArray(mcpRaw)) state.mcpServers = normalizeMcpServers(mcpRaw);
  if (Array.isArray(root.extensions)) state.extensions = normalizeExtensions(root.extensions);
  if (Array.isArray(root.skills)) state.allSkills = applySkillEnabledOverrides(normalizeSkills(root.skills));
  if (Array.isArray(root.heatmap)) {
    state.heatmapCache.total = normalizeHeatmapDays(root.heatmap);
  } else if (root.heatmap?.days) {
    state.heatmapCache.total = normalizeHeatmapDays(root.heatmap.days);
  }
  if (root.activeConversationId || root.activeConvId) {
    state.activeConvId = root.activeConversationId || root.activeConvId;
  }
  if (root.version) state.version = root.version;
  if (root.window && typeof root.window.maximized === "boolean") state.windowMaximized = root.window.maximized;
}

async function bootstrap() {
  let lastError = null;
  for (let attempt = 0; attempt < 4; attempt += 1) {
    try {
      const data = await API.request("/api/bootstrap", { timeout: 8000 });
      state.backendOnline = true;
      applyBootstrap(data);
      ensureState();
      renderAll();
      updateWindowButton();
      connectChatStream();
      loadSettingsFromServer();
      loadModels().catch(() => {});
      void loadSessionsWhenReady();
      const activeHistory = activeConv();
      if (activeHistory?.sessionId) void loadSessionDetail(activeHistory);
      renderSettingsBadge();
      if (state.autoUpdate !== false) {
        setTimeout(() => {
          if (state.backendOnline) void checkForUpdates({ silent: true });
        }, 3000);
      }
      return;
    } catch (error) {
      lastError = error;
      if (attempt < 3) await delay(700 + attempt * 500);
    }
  }
  state.backendOnline = false;
  closeChatStream();
  showToast(t("backendUnavailable", { message: lastError?.message || String(lastError || "") }), "danger", 3200);
  renderSettingsBadge();
}

async function checkForUpdates(options = {}) {
  if (!state.backendOnline) {
    if (!options.silent) showToast(t("backendUnavailable", { message: "offline" }), "danger", 2600);
    return null;
  }
  if (state.updateChecking) return state.updateInfo;
  state.updateChecking = true;
  if (state.activeSettingTab === "updates") renderSettingsPane();
  try {
    const data = await API.request("/api/update/check", { timeout: 15000 });
    state.updateInfo = data && typeof data === "object" ? data : null;
    renderSettingsBadge();
    if (state.activeSettingTab === "updates") renderSettingsPane();
    if (!options.silent) {
      if (state.updateInfo?.updateAvailable) {
        showToast(t("updateAvailable", { version: state.updateInfo.latestVersion || "" }), "info", 2600);
      } else {
        showToast(t("latestVersion"), "success", 1800);
      }
    }
    return state.updateInfo;
  } catch (error) {
    if (!options.silent) {
      showToast(t("updateFailed", { message: error?.message || String(error) }), "danger", 3200);
    }
    return null;
  } finally {
    state.updateChecking = false;
    if (state.activeSettingTab === "updates") renderSettingsPane();
  }
}

async function downloadAndInstallUpdate() {
  if (!state.updateInfo?.updateAvailable || state.updateDownloading) return;
  state.updateDownloading = true;
  if (state.activeSettingTab === "updates") renderSettingsPane();
  try {
    const download = await API.request("/api/update/download", {
      method: "POST",
      timeout: 180000,
      body: {}
    });
    if (!download?.path) throw new Error("download response did not include a path");
    await API.request("/api/update/install", {
      method: "POST",
      timeout: 30000,
      body: { path: download.path }
    });
    showToast(t("updateRestarting"), "success", 4000);
    setTimeout(() => {
      API.request("/api/window/close", { method: "POST", body: {}, timeout: 2000 }).catch(() => {});
    }, 1500);
  } catch (error) {
    showToast(t("updateInstallFailed", { message: error?.message || String(error) }), "danger", 3600);
  } finally {
    state.updateDownloading = false;
    if (state.activeSettingTab === "updates") renderSettingsPane();
  }
}

async function loadSessionsWhenReady(maxAttempts = 40) {
  if (!state.backendOnline) return;
  for (let attempt = 0; attempt < maxAttempts; attempt += 1) {
    try {
      const data = await API.request("/api/sessions", { timeout: 6000 });
      const sessions = Array.isArray(data?.sessions) ? data.sessions : [];
      const projects = Array.isArray(data?.projects) ? data.projects : null;
      if (sessions.length || data?.lastScanAt) {
        if (sessions.length) {
          mergeConversationList(sessions);
          if (projects) state.projects = projects.map(normalizeProject);
          ensureState();
          renderAll();
          const activeHistory = activeConv();
          if (activeHistory?.sessionId) void loadSessionDetail(activeHistory);
        }
        return;
      }
    } catch {
      // The bridge is still starting; keep polling briefly.
    }
    await delay(1200);
  }
}

let sessionsRefreshTimer = null;

// The bridge publishes bridge_status(status=sessions_updated) when the session
// index changes (e.g. the initial background scan finishes after bootstrap).
// Refresh the sidebar then, otherwise the list stays stale until a reload.
function scheduleSessionsRefresh() {
  if (!state.backendOnline || sessionsRefreshTimer) return;
  sessionsRefreshTimer = setTimeout(() => {
    sessionsRefreshTimer = null;
    void refreshSessionsFromBackend();
  }, 600);
}

async function refreshSessionsFromBackend() {
  try {
    const data = await API.request("/api/sessions", { timeout: 6000 });
    const sessions = Array.isArray(data?.sessions) ? data.sessions : [];
    const projects = Array.isArray(data?.projects) ? data.projects : null;
    if (sessions.length) mergeConversationList(sessions);
    if (projects) state.projects = projects.map(normalizeProject);
    if (!state.conversations.length) {
      state.conversations.push(makeNewConversation());
    }
    if (!state.conversations.some((conversation) => conversation.id === state.activeConvId && !conversation.archived)) {
      const first = state.conversations.find((conversation) => !conversation.archived) || state.conversations[0];
      state.activeConvId = first.id;
    }
    renderAll();
  } catch {
    // Keep the current list when the refresh fails.
  }
}

async function loadProjects() {
  if (!state.backendOnline) return;
  try {
    const data = await API.request("/api/projects", { timeout: 4000 });
    const projects = Array.isArray(data?.projects) ? data.projects : null;
    if (projects) {
      state.projects = projects.map(normalizeProject);
      renderSidebar();
      renderTopbar();
    }
  } catch {
    // Keep the current list when the refresh fails.
  }
}

async function loadModels() {
  if (state.modelsLoading) return;
  state.modelsLoading = true;
  try {
    const data = await API.request("/api/models", { timeout: 1800 });
    const models = extractModels(data);
    if (models.length) {
      state.models = models;
      state.modelIndex = Math.min(state.modelIndex, models.length - 1);
      state.modelsLoadedFromApi = true;
      applySavedModelSelection();
      renderModelMenu();
      if (state.activeSettingTab === "models") renderSettingsPane();
    }
  } catch {
    // state.js models remain available.
  } finally {
    state.modelsLoading = false;
  }
}

function normalizeHeatmapDays(raw) {
  const source = Array.isArray(raw)
    ? raw
    : (raw?.days || raw?.data || raw?.heatmap?.days || raw?.heatmap?.data || []);
  return source.map((day) => {
    const tokens = Number(day.tokens ?? day.totalTokens ?? day.count ?? 0);
    let level = Number(day.level);
    if (!Number.isFinite(level)) {
      if (tokens <= 0) level = 0;
      else if (tokens < 200_000) level = 1;
      else if (tokens < 700_000) level = 2;
      else if (tokens < 1_800_000) level = 3;
      else level = 4;
    }
    return {
      date: day.date || day.day || "",
      tokens,
      level: Math.max(0, Math.min(4, level)),
      cacheRate: Number(day.cacheRate ?? day.cacheHitRate ?? 0)
    };
  }).filter((day) => day.date);
}

async function loadHeatmap(range = state.heatmapRange) {
  if (state.heatmapRequests[range]) return;
  state.heatmapRequests[range] = true;
  try {
    const data = await API.request(`/api/heatmap?range=${encodeURIComponent(range)}`, { timeout: 2200 });
    const days = normalizeHeatmapDays(data);
    if (days.length) state.heatmapCache[range] = days;
  } catch {
    const count = range === "total" ? LOCAL_HEATMAP.length : Number(range);
    state.heatmapCache[range] = LOCAL_HEATMAP.slice(-count);
  } finally {
    delete state.heatmapRequests[range];
  }
  if (!$("modalSettings").hidden && state.activeSettingTab === "usage") renderSettingsPane();
}

function heatmapDays(range) {
  if (state.heatmapCache[range]) return state.heatmapCache[range];
  const count = range === "total" ? LOCAL_HEATMAP.length : Number(range);
  return LOCAL_HEATMAP.slice(-count);
}

/* -------------------------------------------------------------------------- */
/* Rendering: shell                                                           */
/* -------------------------------------------------------------------------- */

function applyTheme() {
  document.documentElement.dataset.theme = state.theme;
  $("composerBox")?.classList.toggle("sparkle-enabled", state.sparkleEnabled);
}

function applyLanguage() {
  document.documentElement.lang = state.language;
  document.title = t("appTitle");
  $$("[data-i18n]").forEach((element) => {
    element.textContent = t(element.dataset.i18n);
  });
  const input = $("composerInput");
  if (input) input.placeholder = t("placeholder");
  const searchInput = $("searchInput");
  if (searchInput) searchInput.placeholder = t("searchPlaceholder");
  const hint = $("searchHint");
  if (hint) hint.textContent = t("searchHint");
  const projectName = $("inpProjName");
  if (projectName) projectName.placeholder = t("projectNamePlaceholder");
  const authLabel = $("authModeLabel");
  if (authLabel) authLabel.textContent = authModeLabels()[state.authModeIndex] || authModeLabels()[0];
  renderSettingsBadge();
}

function renderSettingsBadge() {
  const badge = $("settingsApiBadge");
  if (!badge) return;
  badge.textContent = state.backendOnline ? t("apiBadge") : t("localBadge");
  badge.title = state.backendOnline ? "Go API" : "state.js";
  const updatesTab = document.querySelector('[data-stab="updates"]');
  if (updatesTab) updatesTab.classList.toggle("update-available", Boolean(state.updateInfo?.updateAvailable));
  const settingsButton = $("btnOpenSettings");
  if (settingsButton) settingsButton.classList.toggle("update-available", Boolean(state.updateInfo?.updateAvailable));
}

function renderAll() {
  applyLanguage();
  applyTheme();
  renderSidebar();
  renderTopbar();
  renderMessages();
  renderQueue();
  renderSkills();
  renderAddMenu();
  renderAuthMenu();
  renderModelMenu();
  renderContextPopover();
  renderRightPanel();
  updateWindowButton();
  refreshTooltips();
}

function renderSidebar() {
  const pinned = $("pinnedList");
  const recent = $("recentList");
  const projects = $("projectList");
  if (!pinned || !recent || !projects) return;

  const renderConversation = (conversation) => {
    const row = document.createElement("div");
    row.className = `nav-item conv-row${conversation.id === state.activeConvId ? " active" : ""}`;
    row.style.cursor = "pointer";
    row.draggable = true;
    row.innerHTML = `
      <span style="display:flex;align-items:center;gap:7px;min-width:0;flex:1">
        ${conversation.running ? '<span class="run-dots-grid" aria-label="running"><i></i><i></i><i></i><i></i></span>' : (conversation.unread ? '<span class="unread-dot" aria-label="unread"></span>' : "")}
        <span class="nav-item-text">${escapeHtml(conversation.title)}</span>
      </span>
      <span class="row-actions">
        <button class="icon-btn" style="width:22px;height:22px" type="button" data-quick="archive" data-tt-key="archive">
          <svg class="icon" style="width:14px;height:14px" viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="4" rx="1"/><path d="M5 8v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8M10 12h4"/></svg>
        </button>
        <button class="icon-btn" style="width:22px;height:22px" type="button" data-quick="more" data-tt-key="more">
          <svg class="icon" style="width:14px;height:14px" viewBox="0 0 24 24"><circle cx="12" cy="5" r="1.5" fill="currentColor"/><circle cx="12" cy="12" r="1.5" fill="currentColor"/><circle cx="12" cy="19" r="1.5" fill="currentColor"/></svg>
        </button>
      </span>`;
    row.ondragstart = (event) => event.dataTransfer.setData("text/conv-id", conversation.id);
    row.onclick = (event) => {
      if (event.target.closest(".row-actions")) return;
      selectConversation(conversation.id);
    };
    row.querySelector('[data-quick="archive"]').onclick = (event) => {
      event.stopPropagation();
      archiveConversation(conversation);
    };
    row.querySelector('[data-quick="more"]').onclick = (event) => {
      event.stopPropagation();
      openConvMenu(conversation, event.currentTarget);
    };
    return row;
  };

  pinned.innerHTML = "";
  recent.innerHTML = "";
  for (const conversation of state.conversations.filter((item) => !item.archived)) {
    (conversation.pinned ? pinned : recent).appendChild(renderConversation(conversation));
  }

  projects.innerHTML = "";
  const list = state.projects.map((project, index) => ({ ...project, __index: index }));
  if (state.projectSortMode === "name") list.sort((a, b) => a.name.localeCompare(b.name));
  for (const project of list) {
    const projectSessions = state.conversations.filter((conversation) =>
      !conversation.archived && projectMatchesConversation(conversation, project)
    );
    const expanded = expandedProjectIds.has(project.id);
    const group = document.createElement("div");
    group.className = "project-group";
    const row = document.createElement("div");
    row.className = `nav-item conv-row project-header${state.activeProjectId === project.id ? " active" : ""}${expanded ? " expanded" : ""}`;
    row.style.cursor = "pointer";
    row.draggable = true;
    row.setAttribute("role", "button");
    row.setAttribute("aria-expanded", String(expanded));
    row.tabIndex = 0;
    row.innerHTML = `<span class="proj-row"><svg class="icon proj-caret${expanded ? " open" : ""}" viewBox="0 0 24 24" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>${project.pinned ? '<span style="color:var(--accent);font-size:11px">★</span>' : ""}<span class="proj-name">${escapeHtml(project.name)}</span><span class="proj-path" title="${escapeAttr(project.path)}">${escapeHtml(project.path)}</span><span class="proj-count" title="${escapeAttr(t("projectSessionCount", { count: projectSessions.length }))}">${projectSessions.length}</span></span><span class="row-actions"><button class="icon-btn" style="width:22px;height:22px" data-proj-new data-tt-key="newChat" aria-label="${escapeAttr(t("newChat"))}" type="button"><svg class="icon" style="width:13px;height:13px" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg></button><button class="icon-btn" style="width:22px;height:22px" data-proj-more data-tt-key="more" aria-label="${escapeAttr(t("more"))}" type="button"><svg class="icon" style="width:14px;height:14px" viewBox="0 0 24 24"><circle cx="12" cy="5" r="1.5" fill="currentColor"/><circle cx="12" cy="12" r="1.5" fill="currentColor"/><circle cx="12" cy="19" r="1.5" fill="currentColor"/></svg></button></span>`;
    row.querySelector("[data-proj-new]").onclick = (ev) => {
      ev.stopPropagation();
      state.activeProjectId = project.id;
      expandedProjectIds.add(project.id);
      newChat(project.id);
    };
    row.querySelector("[data-proj-more]").onclick = (ev) => {
      ev.stopPropagation();
      openProjectMenu(project, ev.currentTarget);
    };
    row.ondragstart = (event) => event.dataTransfer.setData("text/proj-idx", String(project.__index));
    row.ondragover = (event) => {
      event.preventDefault();
      row.classList.add("drag-over");
    };
    row.ondragleave = (event) => {
      if (!event.relatedTarget || !row.contains(event.relatedTarget)) row.classList.remove("drag-over");
    };
    row.ondrop = (event) => {
      event.preventDefault();
      row.classList.remove("drag-over");
      const conversationId = event.dataTransfer.getData("text/conv-id");
      if (conversationId) {
        const conversation = state.conversations.find((item) => item.id === conversationId);
        if (conversation) {
          conversation.projectId = project.id;
          conversation.cwd = project.path || conversation.cwd || "";
          expandedProjectIds.add(project.id);
          renderTopbar();
          renderSidebar();
          API.request("/api/sessions/action", {
            method: "POST",
            timeout: 5000,
            body: {
              action: "assign_project",
              sessionId: String(conversation.sessionId || conversation.id),
              projectPath: project.path || ""
            }
          }).catch(() => {});
        }
        return;
      }
      const fromIndex = Number(event.dataTransfer.getData("text/proj-idx"));
      if (Number.isInteger(fromIndex) && fromIndex !== project.__index) {
        state.projectSortMode = "manual";
        const [moved] = state.projects.splice(fromIndex, 1);
        state.projects.splice(project.__index, 0, moved);
        renderSidebar();
        if (state.backendOnline) {
          API.request("/api/projects", {
            method: "POST",
            timeout: 5000,
            body: { action: "reorder", paths: state.projects.map((item) => item.path).filter(Boolean) }
          }).catch(() => {});
        }
      }
    };
    row.onclick = () => {
      // Clicking a project makes it the active target so the main "New
      // Conversation" button creates inside it (not a stuck default project).
      state.activeProjectId = project.id;
      if (expandedProjectIds.has(project.id)) expandedProjectIds.delete(project.id);
      else expandedProjectIds.add(project.id);
      renderSidebar();
    };
    row.onkeydown = (event) => {
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        row.click();
      }
    };
    group.appendChild(row);
    if (expanded) {
      const sessionList = document.createElement("div");
      sessionList.className = "project-sessions";
      if (projectSessions.length) {
        for (const conversation of projectSessions) {
          sessionList.appendChild(renderConversation(conversation));
        }
      } else {
        const empty = document.createElement("div");
        empty.className = "project-empty";
        empty.textContent = t("projectEmpty");
        sessionList.appendChild(empty);
      }
      group.appendChild(sessionList);
    }
    projects.appendChild(group);
  }
  refreshTooltips(pinned);
  refreshTooltips(recent);
  refreshTooltips(projects);
  // Show which project the main "New Conversation" button creates in.
  const newChatProject = $("newChatProject");
  if (newChatProject) {
    const targetId = state.activeProjectId || state.projects?.[0]?.id || null;
    const targetProject = (state.projects || []).find((item) => item.id === targetId);
    newChatProject.textContent = targetProject ? targetProject.name : "";
  }
}

function renderTopbar() {
  const conversation = activeConv();
  if (!conversation) return;
  const project = state.projects.find((item) => item.id === conversation.projectId);
  $("convTitle").textContent = conversation.title || t("newChat");
  $("convProjectPill").textContent = project ? project.name : t("noProject");
  const metrics = conversation.metrics || {};
  const hasTtft = metrics.ttft && metrics.ttft !== "0.0s" && metrics.ttft !== "—";
  const hasTps = metrics.tps && metrics.tps !== "0 token/s" && metrics.tps !== "— token/s";
  $("metricSpeed").textContent = hasTtft || hasTps
    ? `TTFT ${hasTtft ? metrics.ttft : "—"} · ${hasTps ? metrics.tps : "— token/s"}`
    : "TTFT — · — token/s";
  const totalTokens = Number(conversation.totalTokens) || 0;
  $("metricCache").textContent = `${totalTokens > 0 ? fmtTok(totalTokens) : "—"} · ${t("cacheHit")} ${Number(conversation.cacheHit) > 0 ? formatPercent(conversation.cacheHit) : "—"}`;
}

/* -------------------------------------------------------------------------- */
/* Rendering: messages                                                        */
/* -------------------------------------------------------------------------- */

function renderInlineMarkdown(text) {
  return escapeHtml(text)
    .replace(/`([^`]+)`/g, "<code>$1</code>")
    .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
    .replace(/(^|[^*])\*([^*]+)\*/g, "$1<em>$2</em>")
    .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>');
}

function parseTableCells(line) {
  return line.replace(/^\|/, "").replace(/\|$/, "").split("|").map((c) => c.trim());
}

function isTableSeparator(line) {
  const cleaned = line.replace(/^\|/, "").replace(/\|$/, "").trim();
  if (!cleaned) return false;
  return cleaned.split("|").every((cell) => /^:?-{2,}:?$/.test(cell.trim()));
}

function renderMarkdown(markdown) {
  const source = String(markdown ?? "").replace(/\r\n/g, "\n");
  const blocks = source.split(/```([^\n`]*)\n([\s\S]*?)```/g);
  let html = "";
  for (let i = 0; i < blocks.length; i += 3) {
    const text = blocks[i] || "";
    const lines = text.split("\n");
    let listTag = "";
    const closeList = () => {
      if (listTag) { html += `</${listTag}>`; listTag = ""; }
    };
    for (let idx = 0; idx < lines.length; idx++) {
      const line = lines[idx].trim();
      if (!line) {
        closeList();
        continue;
      }
      // GFM Table
      if (line.includes("|") && idx + 1 < lines.length && isTableSeparator(lines[idx + 1].trim())) {
        closeList();
        const headers = parseTableCells(line);
        idx += 2;
        const rows = [];
        while (idx < lines.length && lines[idx].trim().includes("|") && lines[idx].trim() !== "") {
          rows.push(parseTableCells(lines[idx].trim()));
          idx++;
        }
        idx--;
        html += `<div class="md-table-wrap"><table class="md-table"><thead><tr>${headers.map((h) => `<th>${renderInlineMarkdown(h)}</th>`).join("")}</tr></thead><tbody>${rows.map((r) => `<tr>${headers.map((_, ci) => `<td>${renderInlineMarkdown(r[ci] || "")}</td>`).join("")}</tr>`).join("")}</tbody></table></div>`;
        continue;
      }
      if (/^---+$/.test(line) || /^\*\*\*+$/.test(line)) {
        closeList();
        html += "<hr class=\"md-hr\" />";
        continue;
      }
      const hMatch = line.match(/^(#{1,4})\s+(.+)$/);
      if (hMatch) {
        closeList();
        const lvl = hMatch[1].length;
        html += `<h${lvl} class="md-h${lvl}">${renderInlineMarkdown(hMatch[2])}</h${lvl}>`;
        continue;
      }
      if (line.startsWith("> ")) {
        closeList();
        html += `<blockquote class="md-quote">${renderInlineMarkdown(line.slice(2))}</blockquote>`;
        continue;
      }
      const ulMatch = line.match(/^[-*]\s+(.+)$/);
      if (ulMatch) {
        if (listTag !== "ul") { closeList(); html += "<ul>"; listTag = "ul"; }
        html += `<li>${renderInlineMarkdown(ulMatch[1])}</li>`;
        continue;
      }
      const olMatch = line.match(/^\d+\.\s+(.+)$/);
      if (olMatch) {
        if (listTag !== "ol") { closeList(); html += "<ol>"; listTag = "ol"; }
        html += `<li>${renderInlineMarkdown(olMatch[1])}</li>`;
        continue;
      }
      closeList();
      html += `<p>${renderInlineMarkdown(line)}</p>`;
    }
    closeList();
    if (i + 2 < blocks.length) {
      const lang = escapeHtml((blocks[i + 1] || "code").trim() || "code");
      const code = escapeHtml(blocks[i + 2].replace(/\s+$/, ""));
      html += `
        <div class="code-box">
          <div class="code-head"><span>${lang}</span><button class="code-copy" type="button" data-tt-key="copyCode">${t("copy")}</button></div>
          <pre class="code-body"><code>${code}</code></pre>
        </div>`;
    }
  }
  return html;
}

function attachmentIconSvg(kind) {
  if (kind === "folder") {
    return `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`;
  }
  return `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/></svg>`;
}

function messageAttachments(turn) {
  const attachments = normalizeAttachments(turn?.attachments, turn?.images);
  const parsed = extractPathMentions(turn?.user || "");
  for (const attachment of parsed.attachments) {
    if (!attachments.some((item) => item.kind !== "image" && item.path.toLowerCase() === attachment.path.toLowerCase())) {
      attachments.push(attachment);
    }
  }
  return attachments.filter((attachment) => attachment.kind === "image" || attachment.path);
}

function renderUserContent(turn) {
  const skills = Array.isArray(turn.skills)
    ? turn.skills.map((skill) => String(skill || "").trim()).filter(Boolean)
    : [];
  const attachments = messageAttachments(turn);
  const images = attachments.filter((attachment) => attachment.kind === "image");
  const files = attachments.filter((attachment) => attachment.kind === "file" || attachment.kind === "folder");
  const rawText = extractPathMentions(turn.user || "").text;
  const text = attachments.length
    ? (isAttachmentPlaceholder(rawText) || rawText === attachments[0]?.name ? "" : rawText)
    : rawText;
  let html = skills.length
    ? `<div class="msg-skills">${skills.map((skill) => `<span class="msg-skill-chip">✦ ${escapeHtml(skill)}</span>`).join("")}</div>`
    : "";
  if (images.length) {
    html += `<div class="msg-images">${images.map((image, index) => {
      const url = attachmentDataUrl(image);
      if (!url) return "";
      return `<button class="msg-image-btn" type="button" data-image-index="${index}" data-full-src="${escapeAttr(url)}" aria-label="${escapeAttr(image.name || t("imageMessage"))}"><img src="${escapeAttr(url)}" alt="${escapeAttr(image.name || "")}" loading="lazy" /></button>`;
    }).join("")}</div>`;
  }
  if (files.length) {
    html += `<div class="msg-attachments">${files.map((attachment) => {
      const path = String(attachment.path || "");
      return `<button class="msg-attachment-chip ${attachment.kind === "folder" ? "is-folder" : "is-file"}" type="button" data-path="${escapeAttr(path)}" title="${escapeAttr(path || attachment.name)}">${attachmentIconSvg(attachment.kind)}<span class="msg-attachment-name">${escapeHtml(attachment.name || attachmentNameFromPath(path))}</span></button>`;
    }).join("")}</div>`;
  }
  if (text.trim()) {
    html += `<div class="msg-user-text">${escapeHtml(text).replace(/\n/g, "<br>")}</div>`;
  } else if (!attachments.length && isAttachmentPlaceholder(rawText)) {
    html += `<div class="msg-user-text msg-user-placeholder">${escapeHtml(rawText)}</div>`;
  }
  return html;
}

function openImageLightbox(url) {
  if (!url) return;
  let overlay = document.getElementById("imageLightbox");
  if (!overlay) {
    overlay = document.createElement("div");
    overlay.id = "imageLightbox";
    overlay.className = "image-lightbox";
    overlay.hidden = true;
    overlay.addEventListener("click", () => {
      overlay.hidden = true;
      document.body.classList.remove("image-lightbox-open");
    });
    document.body.appendChild(overlay);
  }
  overlay.innerHTML = `<img src="${escapeAttr(url)}" alt="" />`;
  overlay.hidden = false;
  document.body.classList.add("image-lightbox-open");
}

function bindUserAttachmentActions(section) {
  section.querySelectorAll(".msg-image-btn").forEach((button) => {
    button.onclick = (event) => {
      event.stopPropagation();
      openImageLightbox(button.dataset.fullSrc || button.querySelector("img")?.src || "");
    };
  });
  section.querySelectorAll(".msg-attachment-chip[data-path]").forEach((button) => {
    button.onclick = (event) => {
      event.stopPropagation();
      const path = button.dataset.path || "";
      if (path) void runFileLocationAction("reveal", path);
    };
  });
}

function filesSummaryHtml(files, turnId = "") {
  if (!files.length) return "";
  const additions = files.reduce((sum, file) => sum + (Number(file.additions) || 0), 0);
  const deletions = files.reduce((sum, file) => sum + (Number(file.deletions) || 0), 0);
  const turnAttr = turnId ? ` data-turn-id="${escapeAttr(turnId)}"` : "";
  return `
    <div class="files-changed-card"${turnAttr}>
      <div class="files-changed-head" role="button" tabindex="0" data-action="toggle-files"${turnAttr}>
        <span class="files-changed-label">
          <span class="files-count">${t("filesChanged", { count: files.length })}</span>
          <span class="files-add">+${additions}</span>
          <span class="files-del">-${deletions}</span>
          <span class="files-chevron">›</span>
        </span>
        <button class="review-link" type="button" data-action="review" data-turn-id="${escapeAttr(turnId)}" data-tt-key="reviewChanges">${t("review")}</button>
      </div>
      <div class="files-changed-list" hidden>
        ${files.map((file) => `
          <button class="files-changed-row" type="button" data-action="review-file" data-file="${escapeAttr(file.path)}" data-turn-id="${escapeAttr(turnId)}">
            <span style="min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${escapeHtml(file.path)}</span>
            <span class="file-stats"><span class="files-add">+${Number(file.additions) || 0}</span><span class="files-del">-${Number(file.deletions) || 0}</span></span>
          </button>`).join("")}
      </div>
    </div>`;
}

function isAbsoluteLocalPath(value) {
  const path = String(value || "").trim();
  return /^[A-Za-z]:[\\/]/.test(path) || /^\\\\/.test(path) || path.startsWith("/");
}

function projectForConversation(conversation) {
  if (!conversation) return null;
  return state.projects.find((project) => projectMatchesConversation(conversation, project)) || null;
}

function absoluteFilePath(filePath, conversation = activeConv(), rootDir = "") {
  const rawPath = String(filePath || "").trim();
  if (!rawPath || isAbsoluteLocalPath(rawPath)) return rawPath;
  const project = projectForConversation(conversation);
  const root = String(rootDir || conversation?.repoRoot || project?.path || conversation?.cwd || conversation?.projectPath || "").trim();
  if (!root) return rawPath;
  const separator = root.includes("\\") || /^[A-Za-z]:/.test(root) ? "\\" : "/";
  const normalizedRoot = separator === "\\" ? root.replace(/\//g, "\\") : root.replace(/\\/g, "/");
  const relative = rawPath.replace(/^[\\/]+/, "").replace(/[\\/]+/g, separator);
  return `${normalizedRoot.replace(/[\\/]+$/, "")}${separator}${relative}`;
}

function extractSelectedDirectory(payload) {
  if (typeof payload === "string") return payload.trim();
  if (!payload || typeof payload !== "object") return "";
  const candidates = [
    payload.path,
    payload.folder,
    payload.directory,
    payload.selectedPath,
    payload.selected_path,
    payload.selected,
    payload.folderPath,
    payload.directoryPath,
    payload.value,
    payload.data?.path,
    payload.data?.folder,
    payload.data?.directory,
    payload.result?.path,
    payload.result?.folder
  ];
  return String(candidates.find((value) => typeof value === "string" && value.trim()) || "").trim();
}

async function browseProjectDirectory() {
  const input = $("inpProjPath");
  if (!input) return;
  const current = input.value.trim();
  try {
    const payload = await API.request("/api/dialog/folder", {
      method: "POST",
      timeout: 120000,
      body: {
        path: current,
        initialPath: current,
        defaultPath: current,
        title: t("chooseDirectory")
      }
    });
    if (payload?.cancelled || payload?.canceled) return;
    const picked = extractSelectedDirectory(payload);
    if (!picked) return;
    input.value = picked;
    input.dispatchEvent(new Event("input", { bubbles: true }));
    showToast(t("pathSelected"), "success", 1400);
  } catch (error) {
    showToast(t("directoryPickFailed", { message: error?.message || String(error) }), "danger", 2400);
  }
}

async function runFileLocationAction(action, absolutePath) {
  if (!absolutePath) return;
  try {
    await API.request(`/api/files/${action}`, {
      method: "POST",
      timeout: 5000,
      body: {
        path: absolutePath,
        filePath: absolutePath,
        absolutePath
      }
    });
  } catch (error) {
    showToast(t("fileActionFailed", { message: error?.message || String(error) }), "danger", 2200);
  }
}

function openFileContextMenu(filePath, clientX, clientY, conversation = activeConv(), explicitAbsPath = "") {
  const menu = $("fileCtxMenu");
  if (!menu) return;
  const absolutePath = explicitAbsPath && isAbsoluteLocalPath(explicitAbsPath)
    ? explicitAbsPath
    : (isAbsoluteLocalPath(filePath) ? String(filePath) : absoluteFilePath(filePath, conversation));
  const convMenu = $("convCtxMenu");
  if (convMenu) convMenu.hidden = true;
  closePopovers();
  menu.innerHTML = `
    <button class="ctx-menu-item" type="button" role="menuitem" data-file-act="reveal" title="${escapeAttr(absolutePath)}"><span>${t("revealFile")}</span></button>`;
  menu.hidden = false;
  const rect = menu.getBoundingClientRect();
  menu.style.left = `${Math.max(8, Math.min(clientX, window.innerWidth - rect.width - 8))}px`;
  menu.style.top = `${Math.max(8, Math.min(clientY, window.innerHeight - rect.height - 8))}px`;
  const revealBtn = menu.querySelector('[data-file-act="reveal"]');
  if (revealBtn) {
    revealBtn.onclick = async (event) => {
      event.stopPropagation();
      menu.hidden = true;
      await API.request("/api/files/reveal", {
        method: "POST",
        timeout: 5000,
        body: {
          path: absolutePath,
          filePath: absolutePath,
          absolutePath
        }
      }).catch((error) => {
        showToast(t("fileActionFailed", { message: error?.message || String(error) }), "danger", 2200);
      });
    };
  }
  revealBtn?.focus({ preventScroll: true });
}

function cleanFilePathCandidate(value) {
  let text = String(value || "").trim();
  text = text.replace(/^[\s"'“”‘’`*([{<]+/, "").replace(/[\s"'“”‘’`*)}\]>,.;:!?，。、：；！？]+$/, "");
  text = text.replace(/:\d+(?::\d+)?$/, "");
  return text;
}

function looksLikeFilePath(value) {
  const text = cleanFilePathCandidate(value);
  if (!text || text.length > 320 || /\s/.test(text)) return false;
  if (/^(https?:|mailto:|tel:|data:|javascript:|file:\/\/)/i.test(text)) return false;
  if (isAbsoluteLocalPath(text)) return text.length > 3 && !/[\\/]$/.test(text);
  if (/[\\/]/.test(text)) {
    if (/^[a-z0-9-]+(?:\.[a-z0-9-]+)+\//i.test(text) && !/\.(js|ts|tsx|jsx|go|py|rs|css|json|md|vue|html?)$/i.test(text)) return false;
    return !/[\\/]$/.test(text) && text.split(/[\\/]/).pop().length > 0;
  }
  const extMatch = text.match(/\.([A-Za-z0-9]{1,10})$/);
  if (!extMatch || !/^[\w@.+~-]+$/.test(text.slice(0, -extMatch[0].length))) return false;
  return !/^(com|cn|net|org|io|dev|ai|app|co|me|us|cc|top|xyz|info)$/i.test(extMatch[1]);
}

function extractPathAtPoint(clientX, clientY, scopeEl) {
  let node = null;
  let offset = 0;
  if (typeof document.caretRangeFromPoint === "function") {
    const range = document.caretRangeFromPoint(clientX, clientY);
    if (range) { node = range.startContainer; offset = range.startOffset; }
  } else if (typeof document.caretPositionFromPoint === "function") {
    const position = document.caretPositionFromPoint(clientX, clientY);
    if (position) { node = position.offsetNode; offset = position.offset; }
  }
  const readAround = (target, pos) => {
    if (!target || target.nodeType !== 3) return "";
    const text = target.textContent || "";
    const clamped = Math.max(0, Math.min(text.length, pos));
    const isBoundary = (ch) => !ch || /[\s"'“”‘’`*<>|\[\](){}，。、：；！？,;!?]/.test(ch);
    let start = clamped;
    let end = clamped;
    while (start > 0 && !isBoundary(text[start - 1])) start--;
    while (end < text.length && !isBoundary(text[end])) end++;
    return text.slice(start, end);
  };
  const fromCaret = cleanFilePathCandidate(readAround(node, offset));
  if (looksLikeFilePath(fromCaret)) return fromCaret;
  const codeEl = scopeEl?.closest?.("code, a");
  if (codeEl) {
    const raw = String(codeEl.textContent || "").split(/\r?\n/).map((line) => line.trim()).filter(Boolean);
    const matches = raw.flatMap((line) => line.match(/(?:[A-Za-z]:[\\/]|\.{0,2}[\\/])?[\w@.+-]+(?:[\\/][\w@.+-]+)+(?::\d+)?/g) || []);
    const candidate = matches.find((item) => looksLikeFilePath(item)) || cleanFilePathCandidate(codeEl.textContent);
    if (looksLikeFilePath(candidate)) return candidate;
  }
  const container = scopeEl?.closest?.("p, li, pre, blockquote, div") || scopeEl;
  const tokens = (container?.textContent || "").match(/(?:[A-Za-z]:[\\/]|\.{0,2}[\\/]|[\w@.-]+[\\/])[^\s"'“”‘’`<>()[\]{}，。、：；！？]+/g) || [];
  const candidates = tokens.map(cleanFilePathCandidate).filter(looksLikeFilePath);
  return candidates[0] || "";
}

function canShowTurnActions(conversation, turn) {
  if (!conversation || !turn) return false;
  if (conversation.running || conversation.pending) return false;
  if (turn.pending || turn.diffSettledPending) return false;
  if (activeRuns.get(conversation.id)) return false;
  if ((turn.tools || []).some((tool) => tool.running)) return false;
  return true;
}

function renderMessages() {
  const inner = $("messagesInner");
  const dots = $("nodeDots");
  const conversation = activeConv();
  if (!inner || !dots || !conversation) return;
  const lastRenderConvId = state.__lastRenderedMessagesConvId;
  const lastRenderTurnCount = state.__lastRenderedTurnCount || 0;
  const animateNewTurn = lastRenderConvId === conversation.id && conversation.turns.length > lastRenderTurnCount;
  state.__lastRenderedMessagesConvId = conversation.id;
  state.__lastRenderedTurnCount = conversation.turns.length;
  inner.innerHTML = "";
  dots.innerHTML = "";

  if (!conversation.turns.length) {
    inner.innerHTML = `
      <div class="chat-empty">
        <div>${t("emptyConversation")}</div>
      </div>`;
    return;
  }

  let dotPreview = $("nodeDotPreview");
  if (!dotPreview) {
    dotPreview = document.createElement("div");
    dotPreview.id = "nodeDotPreview";
    dotPreview.className = "node-dot-preview";
    dotPreview.hidden = true;
    document.body.appendChild(dotPreview);
  }
  const totalTurns = conversation.turns.length;
  if (conversation.detailHasMore && conversation.detailNextBefore) {
    const earlier = document.createElement("button");
    earlier.type = "button";
    earlier.className = "load-earlier-btn";
    earlier.textContent = t("loadEarlier");
    earlier.onclick = () => {
      earlier.disabled = true;
      void loadEarlierTurns(conversation);
    };
    inner.appendChild(earlier);
  }

  conversation.turns.forEach((turn, index) => {
    const dot = document.createElement("span");
    dot.className = `node-dot${index === totalTurns - 1 ? " active" : ""}`;
    dot.onmouseenter = () => {
      const rect = dot.getBoundingClientRect();
      const attachmentSummary = messageAttachments(turn).map((attachment) => attachment.name).filter(Boolean).join(" · ");
      const userText = String(turn.user || attachmentSummary || turn.anchor || "").replace(/\s+/g, " ").trim();
      const replyPlain = String(turn.reply || "").replace(/[#*`>_~[\]()]/g, " ").replace(/\s+/g, " ").trim();
      const counter = state.language === "en" ? `${index + 1} of ${totalTurns}` : `${index + 1} / ${totalTurns}`;
      const timeText = turn.time || turn.timestampLabel || turn.duration || "";
      dotPreview.innerHTML = `
        <div class="node-preview-user">${escapeHtml(userText || (state.language === "en" ? "(Empty message)" : "（空消息）"))}</div>
        ${replyPlain ? `<div class="node-preview-reply">${escapeHtml(replyPlain)}</div>` : ""}
        <div class="node-preview-foot">
          <span>${escapeHtml(counter)}</span>
          <span>${escapeHtml(timeText)}</span>
        </div>`;
      dotPreview.hidden = false;
      const cardH = dotPreview.offsetHeight || 96;
      const top = Math.max(12, Math.min(window.innerHeight - cardH - 12, rect.top + rect.height / 2 - cardH / 2));
      dotPreview.style.left = `${rect.right + 12}px`;
      dotPreview.style.top = `${top}px`;
    };
    dot.onmouseleave = () => {
      dotPreview.hidden = true;
    };
    dot.onclick = () => {
      dotPreview.hidden = true;
      dots.querySelectorAll(".node-dot").forEach((el, i) => el.classList.toggle("active", i === index));
      document.getElementById(`turn-${turn.id}`)?.scrollIntoView({ behavior: "smooth", block: "center" });
    };
    dots.appendChild(dot);

    const section = document.createElement("section");
    section.id = `turn-${turn.id}`;
    section.className = "turn-block";
    if (animateNewTurn && index === conversation.turns.length - 1) section.classList.add("turn-enter");
    if (turn.queuedMessage && turn.pending) section.classList.add("turn-queued-message");
    const files = normalizeFiles(turn.files || []);
    const thinking = turn.thinking || "";
    const tools = normalizeTools(turn.tools || []);
    const runningTool = [...tools].reverse().find((tool) => tool.running) || null;
    const thinkingTitle = runningTool
      ? t("runningTool", { tool: toolActivityLabel(runningTool) })
      : `${t("thought")} · ${turn.duration || ""}`;
    const toolLines = tools.map((tool) => {
      const suffix = tool.running ? ` · ${t("running")}` : tool.time ? ` (${tool.time})` : "";
      return `· ${tool.cmd}${suffix}`;
    }).join("\n");
    const thinkingBodyText = [thinking, toolLines].filter(Boolean).join("\n");
    const reply = turn.pending && !turn.reply ? `<p style="color:var(--muted)">${t("running")}</p>` : renderMarkdown(turn.reply || "");
    section.innerHTML = `
      <div class="turn-anchor">
        <span class="turn-anchor-title">${escapeHtml(turn.anchor || t("taskAnchor", { title: String(turn.user || messageAttachments(turn)[0]?.name || t("imageMessage")).slice(0, 36) }))}</span>
        <span class="turn-duration">${escapeHtml(turn.duration || "")}</span>
      </div>
      <div class="msg-user">${renderUserContent(turn)}</div>
      <div class="msg-assistant">
        ${thinking || tools.length ? `
          <div class="thinking-card${runningTool ? " running" : ""}">
            <button class="thinking-head" type="button">
              <svg class="icon" style="width:14px;height:14px" viewBox="0 0 24 24"><path d="M12 3a7 7 0 0 0-4 12.7V19h8v-3.3A7 7 0 0 0 12 3z"/><path d="M9 22h6"/></svg>
              <span class="thinking-head-title" title="${escapeAttr(thinkingTitle)}"${runningTool ? ' aria-live="polite"' : ""}>${escapeHtml(thinkingTitle)}</span>
              <span class="thinking-chevron" aria-hidden="true">›</span>
            </button>
            <div class="thinking-body" hidden>${escapeHtml(thinkingBodyText)}</div>
          </div>` : ""}
        <div class="msg-text">${reply}</div>
        ${filesSummaryHtml(files, turn.id)}
        <div class="msg-actions" style="margin-top:4px"${canShowTurnActions(conversation, turn) ? "" : " hidden"}>
          <button class="msg-act-btn" type="button" data-mact="copy" data-tt-key="copyReply">
            <svg class="icon" style="width:14px;height:14px" viewBox="0 0 24 24"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
          </button>
          <button class="msg-act-btn" type="button" data-mact="quote" data-tt-key="quoteReply">
            <svg class="icon" style="width:14px;height:14px" viewBox="0 0 24 24"><path d="M9 14 4 9l5-5"/><path d="M20 20v-7a4 4 0 0 0-4-4H4"/></svg>
          </button>
          <button class="msg-act-btn" type="button" data-mact="fork" data-tt-key="forkReply">
            <svg class="icon" style="width:14px;height:14px" viewBox="0 0 24 24"><circle cx="6" cy="5" r="2.5"/><circle cx="18" cy="5" r="2.5"/><circle cx="12" cy="19" r="2.5"/><path d="M6 7.5v2c0 2 1.5 3.5 3.5 3.5H12M18 7.5v2c0 2-1.5 3.5-3.5 3.5H12V16"/></svg>
          </button>
        </div>
      </div>`;

    const thinkingHead = section.querySelector(".thinking-head");
    const thinkingBody = section.querySelector(".thinking-body");
    if (thinkingHead && thinkingBody) {
      thinkingHead.onclick = () => {
        thinkingBody.hidden = !thinkingBody.hidden;
        thinkingHead.closest(".thinking-card")?.classList.toggle("open", !thinkingBody.hidden);
      };
    }
    section.querySelectorAll(".tool-card").forEach((button) => {
      const output = button.parentElement.querySelector(".tool-output");
      if (output) button.onclick = () => { output.hidden = !output.hidden; };
    });
    section.querySelectorAll(".code-copy").forEach((button) => {
      button.onclick = async () => {
        const code = button.closest(".code-box")?.querySelector("code")?.textContent || "";
        await copyText(code);
        showToast(t("copied"), "success", 1200);
        const previous = button.textContent;
        button.textContent = t("copied");
        setTimeout(() => { button.textContent = previous || t("copy"); }, 1200);
      };
    });
    bindFilesChangedCard(section, turn, conversation);
    bindUserAttachmentActions(section);
    section.addEventListener("contextmenu", (event) => {
      if (event.target.closest(".files-changed-card, a[href^='http://'], a[href^='https://']")) return;
      const filePath = extractPathAtPoint(event.clientX, event.clientY, event.target);
      if (!filePath) return;
      event.preventDefault();
      event.stopPropagation();
      openFileContextMenu(filePath, event.clientX, event.clientY, conversation);
    });
    section.querySelector('[data-mact="copy"]')?.addEventListener("click", async () => {
      await copyText(turn.reply || "");
      showToast(t("copied"), "success", 1400);
    });
    section.querySelector('[data-mact="quote"]')?.addEventListener("click", () => {
      const input = $("composerInput");
      const firstLine = String(turn.reply || "").split("\n").find(Boolean) || "";
      input.value = `> ${firstLine.replace(/^#+\s*/, "")}\n\n${input.value}`;
      input.focus();
      showToast(t("quoted"), "info", 1400);
    });
    section.querySelector('[data-mact="fork"]')?.addEventListener("click", () => forkConversation(conversation, index));
    inner.appendChild(section);
  });
  refreshTooltips(inner);
}

function toggleFilesChangedCard(card) {
  const list = card.querySelector(".files-changed-list");
  card.classList.toggle("open");
  const isOpen = card.classList.contains("open");
  if (list) list.hidden = !isOpen;
  card.querySelector(".files-changed-head")?.setAttribute("aria-expanded", String(isOpen));
}

function bindFilesChangedCard(section, turn, conversation) {
  const card = section.querySelector(".files-changed-card");
  if (!card || !turn) return;
  const files = normalizeFiles(turn.files || []);
  card.dataset.filesBound = "1";
  card.dataset.turnId = turn.id;
  const list = card.querySelector(".files-changed-list");
  const head = card.querySelector(".files-changed-head");
  const reviewBtn = card.querySelector('[data-action="review"], .review-link');
  if (head && list) {
    head.setAttribute("aria-expanded", String(!list.hidden && card.classList.contains("open")));
    head.onclick = (event) => {
      if (event.target.closest('[data-action="review"], .review-link')) return;
      event.stopPropagation();
      toggleFilesChangedCard(card);
    };
    head.onkeydown = (event) => {
      if (event.target !== head) return;
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        toggleFilesChangedCard(card);
      }
    };
  }
  if (reviewBtn) {
    reviewBtn.onclick = (event) => {
      event.preventDefault();
      event.stopPropagation();
      openReview(conversation, files, undefined, turn.id, turn.user);
    };
  }
  section.querySelectorAll(".files-changed-row").forEach((row) => {
    row.onclick = (event) => {
      event.preventDefault();
      event.stopPropagation();
      const rel = row.dataset.file || "";
      const match = files.find((file) => file.path === rel || file.absPath === rel);
      openReview(conversation, files, match?.path || rel, turn.id, turn.user);
    };
    row.oncontextmenu = (event) => {
      event.preventDefault();
      event.stopPropagation();
      const match = files.find((file) => file.path === row.dataset.file);
      openFileContextMenu(
        row.dataset.file,
        event.clientX,
        event.clientY,
        conversation,
        match?.absPath || absoluteFilePath(row.dataset.file, conversation)
      );
    };
  });
  card.oncontextmenu = (event) => {
    const rowFile = event.target.closest(".files-changed-row")?.dataset.file;
    const match = files.find((file) => file.path === rowFile);
    const targetPath = match?.absPath || absoluteFilePath(rowFile || files[0]?.path, conversation, files[0]?.absPath ? "" : "");
    if (!targetPath) return;
    event.preventDefault();
    event.stopPropagation();
    openFileContextMenu(targetPath, event.clientX, event.clientY, conversation, targetPath);
  };
}

function turnSummaryText(turn) {
  const raw = String(turn?.user || turn?.anchor || "").trim();
  const withoutCommands = raw
    .replace(/^\/skill:\S+[ \t]*/gm, "")
    .replace(/```[\s\S]*?```/g, " ")
    .replace(/\s+/g, " ")
    .trim();
  const text = withoutCommands || raw.replace(/\s+/g, " ").trim() || t("task");
  return text.length > 80 ? `${text.slice(0, 80)}…` : text;
}

function openReview(conversation, files, path, turnId = null, turnUser = "") {
  if (!conversation) return;
  const normalized = normalizeFiles(files || []);
  let sourceTurn = turnId
    ? (conversation.turns || []).find((turn) => String(turn.id) === String(turnId))
    : null;
  if (!sourceTurn) {
    sourceTurn = (conversation.turns || []).find((turn) =>
      Array.isArray(turn.files) && turn.files.length > 0 && turn.files.length === (files || []).length
        && turn.files.every((file, index) => (file.path || file) === (files || [])[index]?.path)
    ) || null;
  }
  state.rightTab = "review";
  state.reviewFiles = {
    conversationId: conversation.id,
    turnId: sourceTurn?.id || turnId || null,
    user: sourceTurn?.user || turnUser || "",
    files: normalized,
    collapsed: {},
    expandedGaps: {}
  };
  state.activeFilePath = path || normalized[0]?.path || null;
  $("app")?.classList.remove("right-collapsed");
  renderRightPanel();
}

/* -------------------------------------------------------------------------- */
/* Rendering: queue, composer popovers                                        */
/* -------------------------------------------------------------------------- */

function queueItemLabel(item) {
  const text = String(item?.text || "").trim();
  if (text) return text;
  const attachments = Array.isArray(item?.attachments) ? item.attachments : [];
  const fileNames = attachments
    .filter((attachment) => attachment?.kind === "file" || attachment?.kind === "folder")
    .map((attachment) => String(attachment?.name || "").trim())
    .filter(Boolean);
  if (fileNames.length) return fileNames.join(" · ");
  const imageCount = attachments.filter((attachment) => isImageAttachment(attachment)).length;
  if (imageCount > 1) return `${t("imageMessage")} ×${imageCount}`;
  return t("imageMessage");
}

function renderQueue() {
  const bar = $("queueBar");
  const conversation = activeConv();
  if (!bar || !conversation) return;
  const items = state.queue
    .map((item, index) => ({ item, index }))
    .filter(({ item }) => item.conversationId === conversation.id && (item.kind || "followUp") !== "steer");
  bar.hidden = items.length === 0;
  bar.innerHTML = "";
  items.forEach(({ item, index }, displayIndex) => {
    const row = document.createElement("div");
    row.className = "queue-item";
    const badge = t("queuedBadge", { number: displayIndex + 1 });
    row.innerHTML = `
      <span class="queue-badge">${badge}</span>
      <span class="queue-text">${(item.skills || []).length ? `<span style="color:var(--accent)">${(item.skills || []).map((s) => `✦ ${escapeHtml(s)}`).join(" ")}</span> ` : ""}${escapeHtml(queueItemLabel(item))}</span>
      <span class="queue-actions">
        <button class="queue-btn steer" type="button" data-qact="steer" data-tt-key="queueSteer">${t("queueSteer")}</button>
        <button class="queue-btn" type="button" data-qact="edit" data-tt-key="queueEdit">${t("queueEdit")}</button>
        <span class="queue-updown">
          <button class="queue-btn icon-only" type="button" data-qact="up" data-tt-key="queueUp">↑</button>
          <button class="queue-btn icon-only" type="button" data-qact="down" data-tt-key="queueDown">↓</button>
        </span>
        <button class="queue-btn" type="button" data-qact="delete" data-tt-key="queueDelete">${t("queueDelete")}</button>
      </span>`;
    row.querySelector('[data-qact="steer"]')?.addEventListener("click", () => void steerQueueItem(item.id));
    row.querySelector('[data-qact="edit"]').onclick = () => void editQueueItem(item.id);
    row.querySelector('[data-qact="up"]').onclick = () => void moveQueueItem(item.id, -1);
    row.querySelector('[data-qact="down"]').onclick = () => void moveQueueItem(item.id, 1);
    row.querySelector('[data-qact="delete"]').onclick = () => void deleteQueueItem(item.id);
    bar.appendChild(row);
  });
  refreshTooltips(bar);
}

function queuedItemsFor(conversation) {
  if (!conversation) return [];
  return state.queue.filter((item) => item.conversationId === conversation.id);
}

function replaceConversationQueue(conversation, items) {
  state.queue = state.queue.filter((item) => item.conversationId !== conversation.id).concat(items);
  renderQueue();
}

async function clearBackendQueue(conversation) {
  if (!state.backendOnline || !conversation) return { steering: [], followUp: [] };
  return API.request("/api/chat/queue/clear", {
    method: "POST",
    timeout: 15000,
    body: {
      sessionId: conversation.sessionId || "",
      sessionPath: conversation.sessionPath || ""
    }
  });
}

async function submitQueuedItem(conversation, item, behavior) {
  const skills = Array.isArray(item.skills) ? item.skills : [];
  const payloadText = item.payloadText || withSkillCommands(item.text, skills);
  const submissionId = item.submissionId || `sub_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;
  rememberChatSubmission(conversation, {
    submissionId,
    kind: behavior,
    text: payloadText,
    attachments: item.attachments || [],
    skills
  });
  const response = await API.request("/api/chat/send", {
    method: "POST",
    timeout: 30000,
    body: buildChatPayload(conversation, payloadText, item.attachments || [], {
      streamingBehavior: behavior,
      submissionId,
      skills: [...skills]
    })
  });
  syncConversationSession(conversation, response);
  return response;
}

async function rewriteBackendQueue(conversation, nextItems, preferred = null) {
  if (!state.backendOnline || !conversation) return;
  conversation.queueRewriteDepth = (conversation.queueRewriteDepth || 0) + 1;
  try {
    const cleared = await clearBackendQueue(conversation);
    const baseline = {
      steering: Array.isArray(cleared?.steering) ? [...cleared.steering] : [],
      followUp: Array.isArray(cleared?.followUp) ? [...cleared.followUp] : []
    };
    const remainingSteering = baseline.steering.slice();
    const remainingFollowUp = baseline.followUp.slice();
    const takeMatch = (pool, item) => {
      const index = pool.findIndex((text) => queueTextMatches(item, text));
      if (index >= 0) return pool.splice(index, 1)[0];
      return item.payloadText || item.text;
    };
    for (const queued of nextItems) {
      if (preferred && queued.id === preferred.id) continue;
      const behavior = queued.kind === "steer" ? "steer" : "followUp";
      if (!preferred) {
        const matchedText = takeMatch(behavior === "steer" ? remainingSteering : remainingFollowUp, queued);
        queued.piText = matchedText;
      }
      await submitQueuedItem(conversation, queued, behavior);
    }
    if (preferred) await submitQueuedItem(conversation, preferred, "steer");
  } finally {
    conversation.queueRewriteDepth = Math.max(0, (conversation.queueRewriteDepth || 1) - 1);
    renderQueue();
  }
}

async function deleteQueueItem(itemId) {
  const item = state.queue.find((entry) => entry.id === itemId);
  if (!item) return;
  const conversation = state.conversations.find((entry) => entry.id === item.conversationId);
  if (!conversation) return;
  const next = queuedItemsFor(conversation).filter((entry) => entry.id !== itemId);
  replaceConversationQueue(conversation, next);
  if (!state.backendOnline || !conversation.running) return;
  try {
    await rewriteBackendQueue(conversation, next);
  } catch (error) {
    showToast(t("sendFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
}

async function editQueueItem(itemId) {
  const item = state.queue.find((entry) => entry.id === itemId);
  if (!item) return;
  const conversation = state.conversations.find((entry) => entry.id === item.conversationId);
  if (!conversation) return;
  const next = queuedItemsFor(conversation).filter((entry) => entry.id !== itemId);
  replaceConversationQueue(conversation, next);
  $("composerInput").value = item.text;
  state.attachments = Array.isArray(item.attachments) ? [...item.attachments] : [];
  state.selectedSkills = Array.isArray(item.skills) ? [...item.skills] : [];
  renderAttachments();
  renderSkills();
  $("composerInput").focus();
  if (!state.backendOnline || !conversation.running) return;
  try {
    await rewriteBackendQueue(conversation, next);
  } catch (error) {
    showToast(t("sendFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
}

async function moveQueueItem(itemId, delta) {
  const item = state.queue.find((entry) => entry.id === itemId);
  if (!item) return;
  const conversation = state.conversations.find((entry) => entry.id === item.conversationId);
  if (!conversation) return;
  const items = queuedItemsFor(conversation);
  const position = items.findIndex((entry) => entry.id === itemId);
  const target = items[position + delta];
  if (position < 0 || !target) return;
  items[position] = target;
  items[position + delta] = item;
  replaceConversationQueue(conversation, items);
  if (!state.backendOnline || !conversation.running) return;
  try {
    await rewriteBackendQueue(conversation, items);
  } catch (error) {
    showToast(t("sendFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
}

async function steerQueueItem(itemId) {
  const item = state.queue.find((entry) => entry.id === itemId);
  if (!item) return;
  const conversation = state.conversations.find((entry) => entry.id === item.conversationId);
  if (!conversation) return;
  const others = queuedItemsFor(conversation).filter((entry) => entry.id !== itemId);
  if (!state.backendOnline) {
    replaceConversationQueue(conversation, others);
    if (conversation.running) {
      conversation.runToken = (conversation.runToken || 0) + 1;
      conversation.running = false;
      const last = conversation.turns[conversation.turns.length - 1];
      if (last?.pending) {
        last.pending = false;
        if (!last.reply) last.reply = t("interrupted");
      }
    }
    dispatchTurn(conversation, item.text, item.attachments || [], item.skills || []);
    renderAll();
    showToast(t("steered"), "success", 1400);
    return;
  }
  if (!conversation.running) {
    replaceConversationQueue(conversation, others);
    dispatchTurn(conversation, item.text, item.attachments || [], item.skills || []);
    showToast(t("steered"), "success", 1400);
    return;
  }
  replaceConversationQueue(conversation, others);
  rememberSteeredMessage(conversation, item.text);
  try {
    await rewriteBackendQueue(conversation, others, item);
    showToast(t("steered"), "success", 1400);
  } catch (error) {
    forgetSteeredMessage(conversation, item.text);
    replaceConversationQueue(conversation, queuedItemsFor(conversation).concat(item));
    showToast(t("sendFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
}

function rememberSteeredMessage(conversation, text) {
  if (!conversation || !text) return;
  if (!Array.isArray(conversation.recentSteers)) conversation.recentSteers = [];
  conversation.recentSteers = conversation.recentSteers.filter((entry) => entry.text !== text);
  conversation.recentSteers.push({ text, at: Date.now() });
  if (conversation.recentSteers.length > 20) conversation.recentSteers.shift();
}

function forgetSteeredMessage(conversation, text) {
  if (!conversation || !Array.isArray(conversation.recentSteers)) return;
  conversation.recentSteers = conversation.recentSteers.filter((entry) => entry.text !== text);
}

function consumeSteeredEcho(conversation, text) {
  if (!conversation || !Array.isArray(conversation.recentSteers)) return false;
  const now = Date.now();
  conversation.recentSteers = conversation.recentSteers.filter((entry) => now - entry.at < 60000);
  const index = conversation.recentSteers.findIndex((entry) => entry.text === text);
  if (index === -1) return false;
  conversation.recentSteers.splice(index, 1);
  return true;
}

function renderSkills() {
  const chips = $("skillsChips");
  const wand = $("btnSkillsWand");
  const badge = $("wandBadge");
  if (!chips || !wand || !badge) return;
  const count = state.selectedSkills.length;
  wand.classList.toggle("has-skills", count > 0);
  badge.hidden = count === 0;
  badge.textContent = String(count);
  $("btnWorktreeToggle").classList.toggle("active", Boolean(state.worktreeEnabled));

  chips.hidden = count === 0 && !state.worktreeEnabled;
  chips.innerHTML = "";
  if (state.worktreeEnabled) {
    const chip = document.createElement("span");
    chip.className = "skill-chip";
    chip.style.background = "var(--sunken)";
    chip.style.color = "var(--ink)";
    chip.innerHTML = `<span>⎇ ${t("gitWorktree")}</span><button type="button" data-tt-key="remove" aria-label="${escapeAttr(t("remove"))}">×</button>`;
    chip.querySelector("button").onclick = () => {
      state.worktreeEnabled = false;
      scheduleSettingsSave();
      renderSkills();
      renderAddMenu();
    };
    chips.appendChild(chip);
  }
  for (const skillId of state.selectedSkills) {
    const chip = document.createElement("span");
    chip.className = "skill-chip";
    chip.innerHTML = `<span>${escapeHtml(skillId)}</span><button type="button" data-tt-key="remove" aria-label="${escapeAttr(t("removeSkill"))}">×</button>`;
    chip.querySelector("button").onclick = () => {
      state.selectedSkills = state.selectedSkills.filter((item) => item !== skillId);
      renderSkills();
    };
    chips.appendChild(chip);
  }

  const popover = $("skillsPopover");
  if (!popover) return;
  const query = (state.skillsSearchQuery || "").trim().toLowerCase();
  const filtered = state.allSkills.filter((skill) => {
    if (skill.enabled === false) return false;
    if (!query) return true;
    return `${skill.id || ""} ${skill.desc || ""}`.toLowerCase().includes(query);
  });
  popover.innerHTML = `
    <div class="skills-pop-head">
      <span class="skills-pop-title">Skills${count > 0 ? ` · ${count}` : ""}</span>
      ${count > 0 ? `<button type="button" class="skills-pop-clear" id="btnClearSkills">${escapeHtml(t("clear"))}</button>` : ""}
    </div>
    <div class="skills-pop-search-wrap">
      <input id="skillsSearchInput" class="skills-pop-search" type="text" placeholder="${escapeAttr(t("skillsSearch"))}" value="${escapeAttr(state.skillsSearchQuery || "")}" autocomplete="off" />
    </div>
    <div class="skills-pop-list" id="skillsPopList"></div>`;
  const clearBtn = popover.querySelector("#btnClearSkills");
  if (clearBtn) {
    clearBtn.onclick = (event) => {
      event.stopPropagation();
      state.selectedSkills = [];
      renderSkills();
    };
  }
  const searchInput = popover.querySelector("#skillsSearchInput");
  if (searchInput) {
    searchInput.onclick = (event) => event.stopPropagation();
    searchInput.oninput = (event) => {
      state.skillsSearchQuery = event.target.value;
      const pos = event.target.selectionStart || 0;
      renderSkills();
      const nextInput = $("skillsSearchInput");
      if (nextInput) {
        nextInput.focus();
        nextInput.setSelectionRange(pos, pos);
      }
    };
  }
  const list = popover.querySelector("#skillsPopList");
  if (!filtered.length) {
    list.innerHTML = `<div class="skills-pop-empty">${t("noSkills")}</div>`;
  } else {
    for (const skill of filtered) {
      const selected = state.selectedSkills.includes(skill.id);
      const row = document.createElement("button");
      row.type = "button";
      row.className = `skills-pop-item${selected ? " selected" : ""}`;
      row.innerHTML = `
        <span class="skills-pop-meta">
          <span class="skills-pop-name">${escapeHtml(skill.id)}</span>
          ${skill.desc ? `<span class="skills-pop-desc">${escapeHtml(skill.desc)}</span>` : ""}
        </span>
        <span class="skills-pop-check">${selected ? "✓" : ""}</span>`;
      row.onclick = (event) => {
        event.stopPropagation();
        if (skill.enabled === false) return;
        if (selected) {
          state.selectedSkills = state.selectedSkills.filter((item) => item !== skill.id);
        } else {
          state.selectedSkills.push(skill.id);
        }
        renderSkills();
      };
      list.appendChild(row);
    }
  }
}

function updateContextRing(conversation) {
  if (!conversation) return;
  const rings = $$("#btnCtxRing svg circle");
  const ring = rings[rings.length - 1];
  if (!ring) return;
  const radius = Number(ring.getAttribute("r")) || 9;
  const circumference = 2 * Math.PI * radius;
  const pct = clampPercent(conversation.contextPct);
  const dash = circumference.toFixed(2);
  const dashOffset = (circumference * (1 - pct / 100)).toFixed(2);
  ring.setAttribute("stroke-dasharray", dash);
  ring.setAttribute("stroke-dashoffset", dashOffset);
  ring.style.strokeDasharray = dash;
  ring.style.strokeDashoffset = dashOffset;
  const trigger = $("btnCtxRing");
  if (trigger) {
    trigger.setAttribute(
      "aria-label",
      `${t("ctxWindow")} ${formatPercent(pct)} · ${t("ctxCache")} ${formatPercent(conversation.cacheHit)}`
    );
  }
}

function estimateContextParts(conversation) {
  const used = Math.max(0, Number(conversation.contextTokens) || 0);
  let messageChars = 0;
  let toolChars = 0;
  for (const turn of conversation.turns || []) {
    messageChars += String(turn.user || "").length + String(turn.reply || "").length + String(turn.thinking || "").length;
    for (const tool of turn.tools || []) {
      const args = tool.args && typeof tool.args === "object" ? JSON.stringify(tool.args) : String(tool.cmd || "");
      toolChars += args.length + String(tool.output || "").length;
    }
  }
  const messageTokens = Math.ceil(messageChars / 3.4);
  const toolTokens = Math.ceil(toolChars / 3.4);
  const total = used || messageTokens + toolTokens;
  const otherTokens = Math.max(0, total - messageTokens - toolTokens);
  return {
    used: total,
    parts: [
      { key: "messages", label: t("ctxMessages"), tokens: messageTokens, color: "#1084fe" },
      { key: "tools", label: t("ctxTools"), tokens: toolTokens, color: "#009957" },
      { key: "other", label: t("ctxOther"), tokens: otherTokens, color: "#9ca3af" }
    ]
  };
}

function renderContextPopover() {
  const popover = $("ctxPopover");
  const hoverTip = $("ctxHoverTip");
  const conversation = activeConv();
  if (!conversation) return;
  const ctxPct = clampPercent(conversation.contextPct);
  const cacheHit = clampPercent(conversation.cacheHit);
  const contextWindow = Math.max(0, Number(conversation.contextWindow) || 0);
  const estimate = estimateContextParts(conversation);
  const usedTokens = estimate.used;
  const remaining = contextWindow > 0 ? Math.max(0, contextWindow - usedTokens) : 0;
  const sessionModel = String(conversation.model || "").trim();
  const sessionProvider = String(conversation.provider || "").trim().toLowerCase();
  const sessionModelEntry = sessionModel
    ? state.models.find((entry) => {
        const id = String(entry.id || "");
        const ref = modelRefOf(entry);
        const matchesModel = id === sessionModel || ref === sessionModel || `${entry.provider || ""}/${id}` === sessionModel;
        return matchesModel && (!sessionProvider || String(entry.provider || "").toLowerCase() === sessionProvider);
      })
    : null;
  const selectedModel = state.models[state.modelIndex] || state.models[0];
  const model = sessionModelEntry || (sessionModel ? null : selectedModel);
  const modelLabel = sessionModelEntry
    ? (modelRefOf(sessionModelEntry) || modelDisplayName(sessionModelEntry))
    : (sessionModel || (selectedModel ? modelDisplayName(selectedModel) : ""));
  updateContextRing(conversation);

  if (hoverTip) {
    hoverTip.innerHTML = `
      <div class="ctx-tip-title">${t("ctxWindow")} · ${formatPercent(ctxPct)}</div>
      <div class="ctx-tip-row"><span>${t("ctxUsed")}</span><span class="ctx-tip-val">${fmtTok(usedTokens)}${contextWindow ? ` / ${fmtTok(contextWindow)}` : ""}</span></div>
      <div class="ctx-tip-row"><span>${t("ctxRemaining")}</span><span class="ctx-tip-val">${contextWindow ? fmtTok(remaining) : "—"}</span></div>
      <div class="ctx-tip-row"><span>${t("ctxCache")}</span><span class="ctx-tip-val">${formatPercent(cacheHit)}</span></div>
      ${modelLabel ? `<div class="ctx-tip-row"><span>${t("model")}</span><span class="ctx-tip-val">${escapeHtml(modelLabel)}</span></div>` : ""}`;
  }
  if (!popover) return;

  let breakdown = Array.isArray(conversation.contextBreakdown) ? conversation.contextBreakdown : [];
  const labelMap = {
    "消息": "ctxMessages",
    "工具": "ctxTools",
    "系统提示词": "ctxSystem",
    "技能": "ctxSkills",
    "记忆 (memlog)": "ctxMemory",
    "其他": "ctxOther"
  };
  if (!breakdown.length) {
    breakdown = estimate.parts.map((part) => ({
      label: part.label,
      pct: usedTokens > 0 ? (part.tokens / usedTokens) * 100 : 0,
      color: part.color,
      tokens: part.tokens
    }));
  }
  const barHtml = breakdown.map((part) => `<div style="width:${clampPercent(part.pct)}%;background:${escapeAttr(part.color || "var(--accent)")}"></div>`).join("");
  popover.innerHTML = `
    <div class="ctx-popover-head">
      <div>
        <div class="ctx-popover-title">${t("ctxWindow")}</div>
        <div class="ctx-popover-sub">${contextWindow ? `${fmtTok(usedTokens)} / ${fmtTok(contextWindow)}` : fmtTok(usedTokens)}</div>
      </div>
      <div class="ctx-popover-pct">${formatPercent(ctxPct)}</div>
    </div>
    <div class="ctx-bar">${barHtml}</div>
    <div class="ctx-breakdown-title">${t("ctxBreakdownEstimated")}</div>
    ${breakdown.map((part) => `
      <div class="ctx-row">
        <span><i class="ctx-dot" style="background:${escapeAttr(part.color || "var(--accent)")}"></i>${escapeHtml(labelMap[part.label] ? t(labelMap[part.label]) : part.label)}</span>
        <span style="font-family:var(--mono)">${part.tokens != null ? fmtTok(part.tokens) : formatPercent(part.pct)}</span>
      </div>`).join("")}
    <div class="ctx-divider"></div>
    <div class="ctx-row"><span>${t("ctxRemaining")}</span><span style="font-family:var(--mono)">${contextWindow ? fmtTok(remaining) : "—"}</span></div>
    <div class="ctx-row"><span>${t("ctxTotal")}</span><span style="font-family:var(--mono)">${fmtTok(Math.max(0, Number(conversation.totalTokens) || 0))}</span></div>
    <div class="ctx-row ctx-row-strong"><span>${t("ctxCache")}</span><span style="font-family:var(--mono)">${formatPercent(cacheHit)}</span></div>
    ${modelLabel ? `<div class="ctx-row"><span>${t("model")}</span><span style="font-family:var(--mono)">${escapeHtml(modelLabel)}</span></div>` : ""}`;
}

function renderRightPanel() {
  const body = $("rightBody");
  if (!body) return;
  const conversation = activeConv();
  if (state.rightTab !== "review") state.rightTab = "files";
  renderRightTabs(conversation);
  $("app")?.classList.toggle("right-review-open", state.rightTab === "review");
  if (state.rightTab === "review") {
    renderReviewPanel(body, conversation);
    return;
  }
  renderWorkspaceFilesPanel(body, conversation);
}

function renderRightTabs(conversation) {
  const tabs = document.querySelector(".sidebar-right .right-tabs");
  if (!tabs) return;
  const hasReview = Boolean(
    state.reviewFiles
    && state.reviewFiles.conversationId === conversation?.id
    && state.reviewFiles.files?.length
  );
  if (state.rightTab === "review" && !hasReview) state.rightTab = "files";
  const activeTab = state.rightTab;
  const filesBtn = tabs.querySelector('[data-rtab="files"]');
  const reviewBtn = tabs.querySelector('[data-rtab="review"]');
  if (filesBtn && reviewBtn && tabs.dataset.bound === "1") {
    filesBtn.classList.toggle("active", activeTab === "files");
    reviewBtn.classList.toggle("active", activeTab === "review");
    reviewBtn.hidden = !hasReview;
    return;
  }
  tabs.innerHTML = `
    <button class="tab-btn right-tab-btn${activeTab === "files" ? " active" : ""}" type="button" data-rtab="files">${t("filesDiff")}</button>
    <button class="tab-btn right-tab-btn${activeTab === "review" ? " active" : ""}" type="button" data-rtab="review"${hasReview ? "" : " hidden"}>${t("review")}</button>`;
  tabs.dataset.bound = "1";
  tabs.querySelector('[data-rtab="files"]')?.addEventListener("click", () => {
    state.rightTab = "files";
    renderRightPanel();
  });
  tabs.querySelector('[data-rtab="review"]')?.addEventListener("click", () => {
    state.rightTab = "review";
    renderRightPanel();
  });
}

function renderWorkspaceFilesPanel(body, conversation) {
  const files = collectConvFiles(conversation || {});
  const activeFile = files.find((file) => file.path === state.activeFilePath) || files[0];
  body.innerHTML = `<div style="font-size:11.5px;color:var(--muted);margin-bottom:6px">${t("changedFiles")}</div>`;
  if (!files.length) {
    body.innerHTML += `<div class="right-empty">${t("noFiles")}</div>`;
    return;
  }
  for (const file of files) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `nav-item${file.path === activeFile?.path ? " active" : ""}`;
    button.style.fontFamily = "var(--mono)";
    button.style.fontSize = "12px";
    button.innerHTML = `<span style="min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${escapeHtml(file.path)}</span><span class="file-stats"><span class="files-add">+${Number(file.additions) || 0}</span><span class="files-del">-${Number(file.deletions) || 0}</span></span>`;
    button.onclick = () => {
      state.activeFilePath = file.path;
      renderRightPanel();
    };
    button.oncontextmenu = (event) => {
      event.preventDefault();
      event.stopPropagation();
      openFileContextMenu(file.path, event.clientX, event.clientY, conversation, file.absPath || "");
    };
    body.appendChild(button);
  }
  const diffEl = document.createElement("div");
  diffEl.className = "diff-block";
  if (!activeFile?.diff) {
    diffEl.style.color = "var(--muted-dim)";
    diffEl.textContent = t("noDiff");
  } else {
    diffEl.innerHTML = String(activeFile.diff).split("\n").map((line) => {
      const safe = escapeHtml(line);
      if (line.startsWith("+") && !line.startsWith("+++")) return `<span class="diff-add">${safe}</span>`;
      if (line.startsWith("-") && !line.startsWith("---")) return `<span class="diff-del">${safe}</span>`;
      return safe;
    }).join("\n");
  }
  body.appendChild(diffEl);
}

function parseUnifiedDiff(diff) {
  const lines = String(diff || "").replace(/\r\n/g, "\n").replace(/\n$/, "").split("\n");
  const rows = [];
  let oldNo = 1;
  let newNo = 1;
  let sawHunk = false;
  for (const rawLine of lines) {
    if (!rawLine && lines.length === 1) continue;
    const hunk = rawLine.match(/^@@\s+-(\d+)(?:,\d+)?\s+\+(\d+)(?:,\d+)?\s*@@(.*)$/);
    if (hunk) {
      sawHunk = true;
      oldNo = Number(hunk[1]);
      newNo = Number(hunk[2]);
      rows.push({ type: "hunk", text: rawLine, oldNo: null, newNo: null });
      continue;
    }
    if (!sawHunk) {
      rows.push({ type: "meta", text: rawLine, oldNo: null, newNo: null });
      continue;
    }
    if (rawLine.startsWith("+") && !rawLine.startsWith("+++")) {
      rows.push({ type: "add", text: rawLine, oldNo: null, newNo: newNo++ });
    } else if (rawLine.startsWith("-") && !rawLine.startsWith("---")) {
      rows.push({ type: "del", text: rawLine, oldNo: oldNo++, newNo: null });
    } else if (rawLine.startsWith(" ")) {
      rows.push({ type: "ctx", text: rawLine, oldNo: oldNo++, newNo: newNo++ });
    } else if (rawLine === "") {
      rows.push({ type: "ctx", text: "", oldNo: oldNo++, newNo: newNo++ });
    } else if (rawLine.startsWith("\\")) {
      rows.push({ type: "meta", text: rawLine, oldNo: null, newNo: null });
    } else {
      rows.push({ type: "meta", text: rawLine, oldNo: null, newNo: null });
    }
  }
  return compactDiffRows(rows);
}

function compactDiffRows(rows) {
  if (!rows.length) return [];
  const firstChange = rows.findIndex((row) => row.type === "add" || row.type === "del");
  if (firstChange === -1) {
    return rows.slice(0, 1).concat(rows.length > 1 ? [{ type: "more", count: rows.length - 1, rows: rows.slice(1) }] : []);
  }
  const out = [];
  let pendingCtx = [];
  for (let i = 0; i < rows.length; i++) {
    const row = rows[i];
    if (row.type === "ctx" || row.type === "meta") {
      pendingCtx.push(row);
      continue;
    }
    const keepHead = i === firstChange ? Math.min(pendingCtx.length, 4) : Math.min(pendingCtx.length, 3);
    const hidden = pendingCtx.slice(0, Math.max(0, pendingCtx.length - keepHead));
    const kept = pendingCtx.slice(pendingCtx.length - keepHead);
    if (hidden.length) out.push({ type: "more", count: hidden.length, rows: hidden });
    out.push(...kept, row);
    pendingCtx = [];
  }
  if (pendingCtx.length) {
    const keepTail = Math.min(pendingCtx.length, 3);
    const hidden = pendingCtx.slice(0, pendingCtx.length - keepTail);
    if (hidden.length) out.push({ type: "more", count: hidden.length, rows: hidden });
    out.push(...pendingCtx.slice(pendingCtx.length - keepTail));
  }
  return out;
}

function renderDiffRowHtml(row) {
  if (row.type === "hunk") {
    return `<div class="review-diff-row hunk"><span class="review-line-no"></span><span class="review-line-code">${escapeHtml(row.text || "")}</span></div>`;
  }
  const cls = row.type === "add" ? "add" : row.type === "del" ? "del" : row.type === "meta" ? "meta" : "";
  const lineNo = row.newNo ?? row.oldNo;
  return `<div class="review-diff-row ${cls}"><span class="review-line-no">${lineNo != null ? lineNo : ""}</span><span class="review-line-code">${escapeHtml(row.text || " ") || " "}</span></div>`;
}

function renderReviewDiffHtml(diff, fileKey, expandedGaps) {
  const rows = parseUnifiedDiff(diff);
  if (!rows.length) return `<div class="review-diff"><div style="padding:10px 12px;color:var(--muted-dim);font-family:var(--sans,sans-serif)">${t("noDiff")}</div></div>`;
  let html = '<div class="review-diff">';
  rows.forEach((row, index) => {
    if (row.type === "more") {
      const gapKey = `${fileKey}:${index}`;
      if (expandedGaps && expandedGaps[gapKey]) {
        html += row.rows.map(renderDiffRowHtml).join("");
        html += `<button class="review-more-lines" type="button" data-gap-key="${escapeAttr(gapKey)}">${t("showFewerLines")}</button>`;
      } else {
        html += `<button class="review-more-lines" type="button" data-gap-key="${escapeAttr(gapKey)}">${t("moreLines", { count: row.count })}</button>`;
      }
      return;
    }
    html += renderDiffRowHtml(row);
  });
  html += "</div>";
  return html;
}

function renderReviewPanel(body, conversation) {
  const review = state.reviewFiles;
  if (!review || review.conversationId !== conversation?.id || !review.files?.length) {
    state.rightTab = "files";
    body.innerHTML = `<div class="right-empty">${t("noFiles")}</div>`;
    return;
  }
  const liveTurn = review.turnId
    ? (conversation.turns || []).find((turn) => String(turn.id) === String(review.turnId))
    : null;
  const files = liveTurn && Array.isArray(liveTurn.files) && liveTurn.files.length
    ? normalizeFiles(liveTurn.files)
    : normalizeFiles(review.files);
  review.files = files;
  review.collapsed = review.collapsed || {};
  review.expandedGaps = review.expandedGaps || {};
  const labelText = turnSummaryText(liveTurn || { user: review.user });

  body.innerHTML = `
    <div class="review-panel">
      <div class="review-turn-label">
        <span class="review-turn-badge" title="${escapeAttr(labelText)}"><span class="review-turn-prefix">${t("forTurn")}</span><span class="review-turn-text">${escapeHtml(labelText)}</span></span>
      </div>
      ${files.map((file, index) => {
        const normalizedPath = String(file.path || "").replace(/\\/g, "/");
        const parts = normalizedPath.split("/").filter(Boolean);
        const baseName = parts.pop() || normalizedPath;
        const dirName = parts.join("/");
        const key = file.path || `file_${index}`;
        const isOpen = review.collapsed[key] !== true;
        const stats = file.diff ? parseDiffStats(file.diff) : null;
        const additions = Number.isFinite(Number(file.additions)) && (file.additions > 0 || !stats?.additions) ? Number(file.additions) : (stats?.additions ?? 0);
        const deletions = Number.isFinite(Number(file.deletions)) && (file.deletions > 0 || !stats?.deletions) ? Number(file.deletions) : (stats?.deletions ?? 0);
        return `
          <div class="review-file-group${isOpen ? " open" : ""}" data-file-key="${escapeAttr(key)}">
            <button class="review-file-head" type="button" data-review-file="${escapeAttr(key)}" aria-expanded="${isOpen}" title="${escapeAttr(file.path)}">
              <span class="review-file-titles">
                <span class="review-file-name">${escapeHtml(baseName)}</span>
                ${dirName ? `<span class="review-file-dir">${escapeHtml(dirName)}</span>` : ""}
              </span>
              <span class="review-file-meta">
                <span class="files-add">+${additions}</span>
                <span class="files-del">-${deletions}</span>
                <span class="review-file-chevron">›</span>
              </span>
            </button>
            <div class="review-file-body"${isOpen ? "" : " hidden"}>
              ${renderReviewDiffHtml(file.diff, key, review.expandedGaps)}
            </div>
          </div>`;
      }).join("")}
    </div>`;

  body.querySelectorAll("[data-review-file]").forEach((headBtn) => {
    headBtn.onclick = (event) => {
      event.stopPropagation();
      const key = headBtn.dataset.reviewFile;
      review.collapsed[key] = review.collapsed[key] !== true;
      const group = headBtn.closest(".review-file-group");
      const fileBody = group?.querySelector(".review-file-body");
      const open = !review.collapsed[key];
      group?.classList.toggle("open", open);
      headBtn.setAttribute("aria-expanded", String(open));
      if (fileBody) fileBody.hidden = !open;
    };
  });
  const bindGapButtons = (fileBody, file) => {
    fileBody.querySelectorAll("[data-gap-key]").forEach((gapBtn) => {
      gapBtn.onclick = (event) => {
        event.stopPropagation();
        const gapKey = gapBtn.dataset.gapKey;
        review.expandedGaps[gapKey] = !review.expandedGaps[gapKey];
        fileBody.innerHTML = renderReviewDiffHtml(file.diff, file.path, review.expandedGaps);
        bindGapButtons(fileBody, file);
      };
    });
  };
  body.querySelectorAll(".review-file-group").forEach((group) => {
    const fileBody = group.querySelector(".review-file-body");
    const key = group.dataset.fileKey || "";
    const file = files.find((item) => (item.path || "") === key) || files[0];
    if (fileBody && file) bindGapButtons(fileBody, file);
  });
}

/* -------------------------------------------------------------------------- */
/* Rendering: composer menus                                                  */
/* -------------------------------------------------------------------------- */

function renderAddMenu() {
  const popover = $("addPopover");
  if (!popover) return;
  popover.innerHTML = `
    <button class="nav-item" id="actAttachImage" type="button"><span>${t("addImage")}</span></button>
    <div class="nav-item" style="cursor:default">
      <span>${t("worktreeOn")}</span>
      <span id="worktreeSwitchSlot"></span>
    </div>`;
  $("actAttachImage").onclick = () => {
    popover.hidden = true;
    $("imageFileInput").click();
  };
  $("worktreeSwitchSlot").appendChild(createSwitch(state.worktreeEnabled, (value) => {
    state.worktreeEnabled = value;
    scheduleSettingsSave();
    renderSkills();
  }));
}

function renderAuthMenu() {
  const popover = $("authPopover");
  if (!popover) return;
  const labels = authModeLabels();
  const descriptions = [t("authAlwaysDesc"), t("authAskDesc"), t("authPlanDesc")];
  popover.innerHTML = `<div style="font-size:11.5px;font-weight:600;color:var(--muted);padding:2px 6px 6px">${t("authModeTitle")}</div>`;
  labels.forEach((label, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "nav-item";
    button.innerHTML = `
      <span>
        <div style="font-weight:500;font-size:13px">${escapeHtml(label)}</div>
        <div style="font-size:11px;color:var(--muted)">${escapeHtml(descriptions[index] || "")}</div>
      </span>
      <span style="color:var(--accent);font-weight:600">${index === state.authModeIndex ? "✓" : ""}</span>`;
    button.onclick = () => {
      state.authModeIndex = index;
      $("authModeLabel").textContent = label;
      scheduleSettingsSave();
      popover.hidden = true;
      renderAuthMenu();
    };
    popover.appendChild(button);
  });
}

function effortLabel(value) {
  const map = {
    "off": t("thinkingOff"),
    "minimal": t("thinkingMinimal"),
    "low": t("thinkingLow"),
    "medium": t("thinkingMedium"),
    "high": t("thinkingHigh"),
    "xhigh": t("thinkingXhigh"),
    "max": t("thinkingMax"),
    "ultra": t("thinkingUltra"),
    "低": t("thinkingLow"),
    "中": t("thinkingMedium"),
    "高": t("thinkingHigh"),
    "极高": t("thinkingUltra")
  };
  return map[value] || value;
}

function modelRefOf(entry) {
  if (!entry) return "";
  const id = String(entry.id || "");
  if (id.includes("/") || !entry.provider) return id;
  return `${entry.provider}/${id}`;
}

function modelDisplayName(entry) {
  return String(entry?.name || entry?.id || "");
}

function modelContextLabel(entry) {
  const window = Number(entry?.contextWindow) || 0;
  return window > 0 ? `${fmtTok(window)} ctx` : "";
}

function applySavedModelSelection() {
  if (!state.models.length) {
    state.modelIndex = 0;
    return;
  }
  const savedKey = String(state._savedModelKey || "");
  if (savedKey) {
    const index = state.models.findIndex((entry) => modelRefOf(entry) === savedKey || String(entry.id) === savedKey);
    if (index >= 0) state.modelIndex = index;
  }
  state.modelIndex = Math.max(0, Math.min(state.modelIndex, state.models.length - 1));
  const savedEfforts = state._savedModelEfforts && typeof state._savedModelEfforts === "object"
    ? state._savedModelEfforts
    : {};
  for (const entry of state.models) {
    const index = Number(savedEfforts[modelRefOf(entry)]);
    if (Number.isInteger(index) && Array.isArray(entry.efforts) && entry.efforts.length) {
      entry.effortIdx = Math.max(0, Math.min(index, entry.efforts.length - 1));
    }
  }
}

let modelPickerDraft = null;

function clampEffortIdx(model, idx) {
  const efforts = Array.isArray(model?.efforts) ? model.efforts : [];
  if (!efforts.length) return 0;
  const value = Number.isInteger(idx) ? idx : (Number.isInteger(model?.effortIdx) ? model.effortIdx : 0);
  return Math.max(0, Math.min(value, efforts.length - 1));
}

function activeDraftModelIndex() {
  if (modelPickerDraft && modelPickerDraft.ref) {
    const index = state.models.findIndex((entry) => modelRefOf(entry) === modelPickerDraft.ref);
    if (index >= 0) return index;
  }
  return Math.max(0, Math.min(state.modelIndex, Math.max(0, state.models.length - 1)));
}

function startModelPickerDraft() {
  const model = state.models[state.modelIndex] || state.models[0];
  modelPickerDraft = model ? { ref: modelRefOf(model), effortIdx: clampEffortIdx(model, model.effortIdx) } : null;
}

function commitModelPickerDraft() {
  const index = modelPickerDraft ? state.models.findIndex((entry) => modelRefOf(entry) === modelPickerDraft.ref) : -1;
  if (index < 0) {
    modelPickerDraft = null;
    if ($("modelPopover")) $("modelPopover").hidden = true;
    return;
  }
  const model = state.models[index];
  state.modelIndex = index;
  if (Array.isArray(model.efforts) && model.efforts.length) {
    model.effortIdx = clampEffortIdx(model, modelPickerDraft.effortIdx);
  }
  modelPickerDraft = null;
  updateModelTriggerLabel();
  persistPrefs();
  if ($("modelPopover")) $("modelPopover").hidden = true;
}

function renderModelList(query = "") {
  const list = $("modelList");
  if (!list) return;
  const prevScrollTop = list.scrollTop;
  const selectedIndex = activeDraftModelIndex();
  const needle = String(query || "").trim().toLowerCase();
  const groups = new Map();
  state.models.forEach((entry, index) => {
    const provider = String(entry.provider || "custom");
    const haystack = `${modelDisplayName(entry)} ${entry.id || ""} ${provider}`.toLowerCase();
    if (needle && !haystack.includes(needle)) return;
    if (!groups.has(provider)) groups.set(provider, []);
    groups.get(provider).push({ entry, index });
  });
  if (!groups.size) {
    list.innerHTML = `<div class="model-empty">${t("noModels")}</div>`;
    return;
  }
  let html = "";
  for (const [provider, items] of groups) {
    html += `<div class="model-group-title"><span>${escapeHtml(provider)}</span><span>${items.length}</span></div>`;
    html += items.map(({ entry, index }) => {
      const selected = index === selectedIndex;
      const ctx = modelContextLabel(entry);
      return `<button type="button" class="model-row${selected ? " selected" : ""}" data-model-index="${index}">
        <span class="model-row-main">
          <span class="model-row-name">${escapeHtml(modelDisplayName(entry))}${entry.nativeThink ? `<span class="inline-badge">${t("nativeThinking")}</span>` : ""}</span>
          <span class="model-row-sub">${escapeHtml(modelRefOf(entry) || entry.id || "")}${ctx ? ` · ${escapeHtml(ctx)}` : ""}</span>
        </span>
        <span class="model-row-check">${selected ? "✓" : ""}</span>
      </button>`;
    }).join("");
  }
  list.innerHTML = html;
  list.scrollTop = prevScrollTop;
  list.querySelectorAll("[data-model-index]").forEach((button) => {
    button.onclick = (event) => {
      event.stopPropagation();
      const index = Number(button.dataset.modelIndex);
      if (!Number.isInteger(index) || !state.models[index]) return;
      const nextModel = state.models[index];
      modelPickerDraft = {
        ref: modelRefOf(nextModel),
        effortIdx: clampEffortIdx(nextModel, nextModel.effortIdx)
      };
      // Update row selection in-place so the clicked button stays attached to
      // the DOM and the list scroll position never jumps.
      list.querySelectorAll("[data-model-index]").forEach((row) => {
        const isSelected = Number(row.dataset.modelIndex) === index;
        row.classList.toggle("selected", isSelected);
        const check = row.querySelector(".model-row-check");
        if (check) check.textContent = isSelected ? "✓" : "";
      });
      renderModelEffortFooter(nextModel);
    };
  });
}

function renderModelEffortFooter(model) {
  const footer = $("modelEffortFooter");
  if (!footer || !model) return;
  const efforts = Array.isArray(model.efforts) ? model.efforts : [];
  const current = clampEffortIdx(model, modelPickerDraft ? modelPickerDraft.effortIdx : model.effortIdx);
  if (modelPickerDraft && efforts.length) modelPickerDraft.effortIdx = current;
  const activeLevelText = () => {
    if (!efforts.length) return "";
    const idx = modelPickerDraft ? modelPickerDraft.effortIdx : current;
    return effortLabel(efforts[idx]);
  };
  const summaryText = () => {
    const level = activeLevelText();
    return level ? `${modelDisplayName(model)} · ${level}` : modelDisplayName(model);
  };
  const body = efforts.length
    ? `<div class="effort-segments">
      ${efforts.map((effort, index) => `<button type="button" class="effort-segment${index === current ? " active" : ""}" data-effort-index="${index}">${escapeHtml(effortLabel(effort))}</button>`).join("")}
    </div>`
    : `<div class="model-effort-empty">${t("noThinking")}</div>`;
  footer.innerHTML = `
    <div class="model-effort-head">
      <span>${t("thinkingLevel")}</span>
      ${efforts.length ? `<span class="model-effort-badge" data-effort-badge>${escapeHtml(activeLevelText())}</span>` : ""}
    </div>
    ${body}
    <div class="model-actions">
      <span class="model-actions-summary" data-model-summary title="${escapeAttr(summaryText())}">${escapeHtml(summaryText())}</span>
      <button type="button" class="model-cancel-btn" data-model-cancel>${escapeHtml(t("cancel"))}</button>
      <button type="button" class="model-done-btn" data-model-done>${escapeHtml(t("modelDone"))}</button>
    </div>`;
  const refreshSummary = () => {
    const summary = summaryText();
    const el = footer.querySelector("[data-model-summary]");
    if (el) {
      el.textContent = summary;
      el.title = summary;
    }
    const badge = footer.querySelector("[data-effort-badge]");
    if (badge) badge.textContent = activeLevelText();
  };
  footer.querySelector("[data-model-done]")?.addEventListener("click", (event) => {
    event.stopPropagation();
    commitModelPickerDraft();
  });
  footer.querySelector("[data-model-cancel]")?.addEventListener("click", (event) => {
    event.stopPropagation();
    modelPickerDraft = null;
    $("modelPopover").hidden = true;
  });
  footer.querySelectorAll("[data-effort-index]").forEach((button) => {
    button.onclick = (event) => {
      event.stopPropagation();
      const index = Number(button.dataset.effortIndex);
      if (!Number.isInteger(index)) return;
      const clamped = clampEffortIdx(model, index);
      if (!modelPickerDraft) {
        modelPickerDraft = { ref: modelRefOf(state.models[activeDraftModelIndex()]), effortIdx: clamped };
      } else {
        modelPickerDraft.effortIdx = clamped;
      }
      footer.querySelectorAll(".effort-segment").forEach((item, itemIndex) => item.classList.toggle("active", itemIndex === clamped));
      refreshSummary();
    };
  });
}

function updateModelTriggerLabel() {
  const label = $("modelLabel");
  if (!label) return;
  const model = state.models[state.modelIndex] || state.models[0];
  label.textContent = model
    ? `${model.id}${Array.isArray(model.efforts) && model.efforts.length ? ` · ${effortLabel(model.efforts[model.effortIdx] || model.efforts[0])}` : ""}`
    : t("noModels");
}

function renderModelMenu() {
  const popover = $("modelPopover");
  if (!popover) return;
  const model = state.models[state.modelIndex] || state.models[0];
  updateModelTriggerLabel();
  if (!model) {
    modelPickerDraft = null;
    popover.innerHTML = `<div class="model-empty">${t("noModels")}</div>`;
    return;
  }
  // Render lazily: while closed only the trigger label matters; while open,
  // refresh list and footer in place so the draft, search text and focus survive
  // unrelated renderAll() calls.
  if (popover.hidden) return;
  if (!modelPickerDraft) startModelPickerDraft();
  const existingSearch = $("modelSearchInput");
  if (existingSearch && popover.contains(existingSearch)) {
    renderModelList(existingSearch.value);
    renderModelEffortFooter(state.models[activeDraftModelIndex()]);
    return;
  }
  popover.innerHTML = `
    <div class="model-menu-head">
      <span>${t("chooseModel")}</span>
      <span class="model-menu-count">${state.models.length}</span>
    </div>
    <label class="model-search">
      <svg class="icon" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.2-3.2"/></svg>
      <input id="modelSearchInput" type="text" autocomplete="off" spellcheck="false" placeholder="${t("searchModels")}" />
    </label>
    <div id="modelList" class="model-list"></div>
    <div id="modelEffortFooter" class="model-effort-footer"></div>`;
  const search = $("modelSearchInput");
  if (search) {
    search.oninput = () => renderModelList(search.value);
    search.onkeydown = (event) => {
      if (event.isComposing || event.keyCode === 229) return;
      if (event.key === "Escape") {
        modelPickerDraft = null;
        popover.hidden = true;
      } else if (event.key === "Enter") {
        event.preventDefault();
        const first = popover.querySelector("[data-model-index]");
        if (first && Number(first.dataset.modelIndex) !== activeDraftModelIndex()) {
          first.click();
        } else {
          commitModelPickerDraft();
        }
      }
    };
    if (!popover.hidden) setTimeout(() => search.focus(), 0);
  }
  renderModelList(search?.value || "");
  renderModelEffortFooter(state.models[activeDraftModelIndex()]);
}

/* -------------------------------------------------------------------------- */
/* Settings                                                                   */
/* -------------------------------------------------------------------------- */

function createCustomSelect(options, currentValue, onChange) {
  const wrap = document.createElement("div");
  wrap.className = "ui-select";
  const current = options.find((option) => option.value === currentValue) || options[0];
  wrap.innerHTML = `
    <button type="button" class="ui-select-trigger">
      <span>${escapeHtml(current?.label || "")}</span>
      <svg class="icon" style="width:14px;height:14px;color:var(--muted)" viewBox="0 0 24 24"><path d="m6 9 6 6 6-6"/></svg>
    </button>
    <div class="ui-select-menu" hidden></div>`;
  const trigger = wrap.querySelector(".ui-select-trigger");
  const menu = wrap.querySelector(".ui-select-menu");
  options.forEach((option) => {
    const item = document.createElement("button");
    item.type = "button";
    item.className = `ui-select-opt${option.value === currentValue ? " selected" : ""}`;
    item.innerHTML = `<span>${escapeHtml(option.label)}</span><span>${option.value === currentValue ? "✓" : ""}</span>`;
    item.onclick = (event) => {
      event.stopPropagation();
      menu.hidden = true;
      onChange(option.value);
    };
    menu.appendChild(item);
  });
  trigger.onclick = (event) => {
    event.stopPropagation();
    $$(".ui-select-menu").forEach((other) => { if (other !== menu) other.hidden = true; });
    menu.hidden = !menu.hidden;
  };
  return wrap;
}

function createSwitch(checked, onChange) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = `ui-switch${checked ? " on" : ""}`;
  button.setAttribute("role", "switch");
  button.setAttribute("aria-checked", String(Boolean(checked)));
  button.onclick = () => {
    const next = !button.classList.contains("on");
    button.classList.toggle("on", next);
    button.setAttribute("aria-checked", String(next));
    onChange(next);
  };
  return button;
}

function renderSettingsBadgeLine() {
  const badge = $("settingsApiBadge");
  if (!badge) return;
  badge.textContent = state.backendOnline ? t("apiBadge") : t("localBadge");
}

function renderSettingsPane() {
  const pane = $("settingsPane");
  if (!pane) return;
  $$("[data-stab]").forEach((button) => button.classList.toggle("active", button.dataset.stab === state.activeSettingTab));
  renderSettingsBadgeLine();

  if (state.activeSettingTab === "models") {
    pane.innerHTML = `
      <div class="settings-section-title">${t("addModel")}</div>
      <div class="form-panel">
        <div class="form-grid">
          <label class="form-field"><span>${t("provider")}</span><input id="mProvider" class="text-input" placeholder="openai" /></label>
          <label class="form-field"><span>${t("modelId")}</span><input id="mId" class="text-input" style="font-family:var(--mono)" placeholder="gpt-5.4" /></label>
          <label class="form-field"><span>${t("displayName")}</span><input id="mName" class="text-input" placeholder="GPT-5.4" /></label>
          <label class="form-field"><span>${t("baseUrl")}</span><input id="mBaseUrl" class="text-input" style="font-family:var(--mono)" placeholder="https://api.openai.com/v1" /></label>
          <label class="form-field"><span>${t("apiKey")}</span><input id="mApiKey" class="text-input" type="password" placeholder="sk-…" /></label>
          <div class="form-field"><span>${t("apiType")}</span><div id="mApiSlot"></div></div>
          <div class="form-field full">
            <div class="switch-line">
              <span style="font-size:12.5px;color:var(--ink);font-weight:500">${t("nativeThinking")}</span>
              <span id="mThinkSlot"></span>
              <span class="setting-desc" style="margin:0">${t("nativeThinkingHint")}</span>
            </div>
          </div>
        </div>
        <div class="form-actions"><button id="btnSaveModel" class="primary-btn" type="button">${t("save")}</button></div>
      </div>
      <div class="settings-section-title with-gap">${t("savedModels", { count: state.models.length })}</div>
      ${state.models.length ? state.models.map((model, index) => `
        <div class="setting-row">
          <div style="min-width:0">
            <div style="display:flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12.5px;font-weight:600">
              <span>${escapeHtml(model.id)}</span>
              <span style="font-weight:400;color:var(--muted)">· ${escapeHtml(model.provider)}</span>
              ${model.nativeThink ? `<span class="inline-badge">${t("nativeThinking")}</span>` : ""}
            </div>
            <div class="setting-desc mono">${escapeHtml(model.baseUrl || "")}</div>
            ${model.source ? `<div class="model-source">${escapeHtml(model.source)}</div>` : ""}
          </div>
          <button class="queue-btn" style="color:var(--danger)" type="button" data-del-model="${index}">${t("delete")}</button>
        </div>`).join("") : `<div class="empty-state">${t("noModels")}</div>`}`;
    $("mApiSlot").appendChild(createCustomSelect([
      { value: "openai", label: "OpenAI 兼容 / OpenAI compatible" },
      { value: "anthropic", label: "Anthropic 兼容 / Anthropic compatible" }
    ], state.newModel.api, (value) => { state.newModel.api = value; }));
    $("mThinkSlot").appendChild(createSwitch(state.newModel.nativeThink, (value) => { state.newModel.nativeThink = value; }));
    $("btnSaveModel").onclick = () => {
      const provider = $("mProvider").value.trim() || "custom";
      const id = $("mId").value.trim();
      if (!id) { $("mId").focus(); return; }
      const model = normalizeModel({
        id,
        name: $("mName").value.trim() || `${id} (${provider})`,
        provider,
        baseUrl: $("mBaseUrl").value.trim(),
        apiKey: $("mApiKey").value,
        api: state.newModel.api,
        nativeThink: state.newModel.nativeThink,
        efforts: state.newModel.nativeThink ? ["off", "minimal", "low", "medium", "high"] : [],
        effortIdx: state.newModel.nativeThink ? 3 : 0,
        source: "manual"
      }, state.models.length);
      state.models.push(model);
      renderModelMenu();
      renderSettingsPane();
      saveModelToServer(model);
      showToast(t("modelSaved"), "success", 1400);
    };
    pane.querySelectorAll("[data-del-model]").forEach((button) => {
      button.onclick = () => deleteModel(Number(button.dataset.delModel));
    });
  } else if (state.activeSettingTab === "extensions") {
    const sub = state.extSubTab;
    pane.innerHTML = `
      <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:12px;gap:10px">
        <div class="range-tabs">
          <button class="range-btn${sub === "mcp" ? " active" : ""}" data-esub="mcp" type="button">${t("mcpTab", { count: state.mcpServers.length })}</button>
          <button class="range-btn${sub === "extensions" ? " active" : ""}" data-esub="extensions" type="button">${t("extensionsTab", { count: state.extensions.length })}</button>
          <button class="range-btn${sub === "skills" ? " active" : ""}" data-esub="skills" type="button">${t("skillsTab", { count: state.allSkills.length })}</button>
        </div>
        <button id="btnAddExtItem" class="primary-btn" style="padding:6px 12px;font-size:12px" type="button">+ ${t("add")}</button>
      </div>
      <div id="extListBody"></div>`;
    pane.querySelectorAll("[data-esub]").forEach((button) => {
      button.onclick = () => { state.extSubTab = button.dataset.esub; renderSettingsPane(); };
    });
    const listBody = $("extListBody");
    if (sub === "mcp") {
      if (state.mcpFormOpen) {
        const form = document.createElement("div");
        form.id = "mcpAddForm";
        form.className = "form-panel";
        form.innerHTML = `
          <div class="form-grid">
            <label class="form-field"><span>${t("serverId")}</span><input id="mcpId" class="text-input" style="font-family:var(--mono)" placeholder="memlog" /></label>
            <label class="form-field"><span>${t("displayName")}</span><input id="mcpName" class="text-input" placeholder="${escapeAttr(t("displayNamePlaceholder"))}" /></label>
            <div class="form-field"><span>${t("transport")}</span><div id="mcpTransportSlot"></div></div>
            <label class="form-field"><span>${t("command")}</span><input id="mcpCommand" class="text-input" style="font-family:var(--mono)" placeholder="memlog" /></label>
            <label class="form-field full"><span>${t("args")}</span><input id="mcpArgs" class="text-input" style="font-family:var(--mono)" placeholder="${escapeAttr(t("argsPlaceholder"))}" /></label>
            <label class="form-field full"><span>${t("env")}</span><input id="mcpEnv" class="text-input" style="font-family:var(--mono)" placeholder="${escapeAttr(t("envPlaceholder"))}" /></label>
          </div>
          <div class="form-actions">
            <button class="secondary-btn" id="btnCancelMcp" type="button">${t("cancel")}</button>
            <button class="primary-btn" id="btnSaveMcp" type="button">${t("save")}</button>
          </div>`;
        listBody.appendChild(form);
        let transport = "stdio";
        $("mcpTransportSlot").appendChild(createCustomSelect([
          { value: "stdio", label: "stdio" },
          { value: "http", label: "http" }
        ], transport, (value) => { transport = value; }));
        $("btnCancelMcp").onclick = () => { state.mcpFormOpen = false; renderSettingsPane(); };
        $("btnSaveMcp").onclick = () => {
          const id = $("mcpId").value.trim();
          if (!id) { $("mcpId").focus(); return; }
          state.mcpServers.push({
            id,
            displayName: $("mcpName").value.trim(),
            transport,
            command: $("mcpCommand").value.trim(),
            args: $("mcpArgs").value.trim(),
            env: $("mcpEnv").value.trim(),
            tools: 0,
            enabled: true,
            testStatus: ""
          });
          state.mcpFormOpen = false;
          scheduleSettingsSave();
          renderSettingsPane();
        };
      }
      if (!state.mcpServers.length && !state.mcpFormOpen) {
        listBody.insertAdjacentHTML("beforeend", `<div class="empty-state">${t("noMcp")}</div>`);
      }
      state.mcpServers.forEach((server, index) => {
        const row = document.createElement("div");
        row.className = "setting-row";
        const status = server.testStatus === "testing"
          ? `<span class="mcp-status"><span class="spinner"></span>${t("testing")}</span>`
          : server.testStatus === "ok"
            ? `<span class="mcp-status ok">✓ ${escapeHtml(String(server.testLatency || ""))}${server.testLatency ? "ms" : ""}</span>`
            : server.testStatus === "fail"
              ? `<span class="mcp-status fail">✕ ${t("testFail")}</span>`
              : "";
        row.innerHTML = `
          <div style="min-width:0;flex:1">
            <div style="display:flex;align-items:center;gap:8px">
              <span style="font-family:var(--mono);font-size:13px;font-weight:600">${escapeHtml(server.id)}</span>
              ${server.displayName ? `<span style="font-size:11.5px;color:var(--muted)">${escapeHtml(server.displayName)}</span>` : ""}
            </div>
            <div class="setting-desc" style="font-family:var(--mono)">${t("mcpTools", { count: server.tools || 0, transport: server.transport || "stdio", exposure: state.mcpExposure })}</div>
          </div>
          <div class="mcp-row-actions">
            ${status}
            <button class="test-btn" type="button" data-test-mcp="${index}" data-tt-key="mcpTest">${t("testConnection")}</button>
            <span data-toggle="${index}"></span>
            <button class="queue-btn" type="button" data-del-mcp="${index}">${t("remove")}</button>
          </div>`;
        row.querySelector("[data-toggle]").appendChild(createSwitch(server.enabled, (value) => {
          server.enabled = value;
          scheduleSettingsSave();
        }));
        row.querySelector("[data-test-mcp]").onclick = () => testMcpConnection(index);
        row.querySelector("[data-del-mcp]").onclick = () => {
          state.mcpServers.splice(index, 1);
          scheduleSettingsSave();
          renderSettingsPane();
        };
        listBody.appendChild(row);
      });
    } else if (sub === "extensions") {
      if (state.extFormOpen) {
        const form = document.createElement("div");
        form.id = "extAddForm";
        form.className = "form-panel";
        form.innerHTML = `
          <div class="form-grid">
            <label class="form-field"><span>${t("displayName")}</span><input id="extName" class="text-input" placeholder="my-extension" /></label>
            <label class="form-field full"><span>${t("extensionPath")}</span>
              <div class="path-picker">
                <input id="extPath" class="text-input" style="font-family:var(--mono)" placeholder="C:\\Users\\…\\extensions\\my-extension.ts" />
                <button class="browse-btn" type="button" data-browse-file="extPath">${t("chooseFile")}</button>
              </div>
            </label>
          </div>
          <div class="form-actions">
            <button class="secondary-btn" id="btnCancelExt" type="button">${t("cancel")}</button>
            <button class="primary-btn" id="btnSaveExt" type="button">${t("save")}</button>
          </div>`;
        listBody.appendChild(form);
        $("btnCancelExt").onclick = () => { state.extFormOpen = false; renderSettingsPane(); };
        form.querySelector("[data-browse-file]").onclick = () => choosePath("extPath", false);
        $("btnSaveExt").onclick = () => {
          const path = $("extPath").value.trim();
          if (!path) { $("extPath").focus(); return; }
          const id = $("extName").value.trim() || path.split(/[\\/]/).pop().replace(/\.[^.]+$/, "");
          state.extensions.push({ id, path, enabled: true });
          state.extFormOpen = false;
          scheduleSettingsSave();
          renderSettingsPane();
        };
      }
      if (!state.extensions.length && !state.extFormOpen) {
        listBody.insertAdjacentHTML("beforeend", `<div class="empty-state">${t("noExtensions")}</div>`);
      }
      state.extensions.forEach((extension, index) => {
        const row = document.createElement("div");
        row.className = "setting-row";
        row.innerHTML = `
          <div style="min-width:0;flex:1">
            <div style="font-family:var(--mono);font-size:13px;font-weight:600">${escapeHtml(extension.id)}</div>
            <div class="setting-desc" style="font-family:var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis">${escapeHtml(extension.path)}</div>
          </div>
          <div style="display:flex;align-items:center;gap:10px">
            <span data-toggle></span>
            <button class="queue-btn" type="button" data-del-ext="${index}">${t("remove")}</button>
          </div>`;
        row.querySelector("[data-toggle]").appendChild(createSwitch(extension.enabled, (value) => {
          extension.enabled = value;
          scheduleSettingsSave();
        }));
        row.querySelector("[data-del-ext]").onclick = () => {
          state.extensions.splice(index, 1);
          scheduleSettingsSave();
          renderSettingsPane();
        };
        listBody.appendChild(row);
      });
    } else {
      if (state.skillFormOpen) {
        const form = document.createElement("div");
        form.id = "skillAddForm";
        form.className = "form-panel";
        form.innerHTML = `
          <div class="form-grid">
            <label class="form-field"><span>${t("displayName")}</span><input id="skillName" class="text-input" placeholder="my-skill" /></label>
            <label class="form-field full"><span>${t("skillPath")}</span>
              <div class="path-picker">
                <input id="skillPath" class="text-input" style="font-family:var(--mono)" placeholder="C:\\Users\\…\\skills\\my-skill" />
                <button class="browse-btn" type="button" data-browse-dir="skillPath">${t("chooseDirectory")}</button>
              </div>
            </label>
          </div>
          <div class="form-actions">
            <button class="secondary-btn" id="btnCancelSkill" type="button">${t("cancel")}</button>
            <button class="primary-btn" id="btnSaveSkill" type="button">${t("save")}</button>
          </div>`;
        listBody.appendChild(form);
        $("btnCancelSkill").onclick = () => { state.skillFormOpen = false; renderSettingsPane(); };
        form.querySelector("[data-browse-dir]").onclick = () => choosePath("skillPath", true);
        $("btnSaveSkill").onclick = () => {
          const path = $("skillPath").value.trim();
          if (!path) { $("skillPath").focus(); return; }
          const id = $("skillName").value.trim() || path.split(/[\\/]/).filter(Boolean).pop();
          state.allSkills.push({ id, name: id, desc: path, path, dir: path, enabled: true });
          state.skillFormOpen = false;
          scheduleSettingsSave();
          renderSettingsPane();
        };
      }
      if (!state.allSkills.length && !state.skillFormOpen) {
        listBody.insertAdjacentHTML("beforeend", `<div class="empty-state">${t("noSkills")}</div>`);
      }
      const skillGroups = new Map();
      for (const skill of state.allSkills) {
        const group = skillGroupName(skill);
        if (!skillGroups.has(group)) skillGroups.set(group, []);
        skillGroups.get(group).push(skill);
      }
      let groupIndex = 0;
      for (const [group, skills] of skillGroups) {
        const header = document.createElement("div");
        header.className = `settings-section-title${groupIndex++ > 0 || state.skillFormOpen ? " with-gap" : ""}`;
        header.dataset.skillGroupHeader = group;
        header.textContent = `${group} (${skills.length})`;
        listBody.appendChild(header);
        for (const skill of skills) {
          const row = document.createElement("div");
          row.className = "setting-row";
          row.dataset.skillGroup = group;
          row.innerHTML = `
            <div style="min-width:0;flex:1">
              <div style="font-family:var(--mono);font-size:13px;font-weight:600">${escapeHtml(skill.id)}</div>
              <div class="setting-desc" title="${escapeAttr(skill.path || skill.dir || "")}">${escapeHtml(skill.desc || skill.path || "")}</div>
            </div>
            <span data-toggle></span>`;
          row.querySelector("[data-toggle]").appendChild(createSwitch(skill.enabled !== false, (value) => {
            skill.enabled = Boolean(value);
            saveSkillEnabledOverride(skill, skill.enabled);
            renderSkills();
          }));
          listBody.appendChild(row);
        }
      }
    }
    $("btnAddExtItem").onclick = () => {
      if (sub === "mcp") state.mcpFormOpen = !state.mcpFormOpen;
      else if (sub === "extensions") state.extFormOpen = !state.extFormOpen;
      else state.skillFormOpen = !state.skillFormOpen;
      renderSettingsPane();
    };
  } else if (state.activeSettingTab === "advanced") {
    pane.innerHTML = `
      <div class="settings-section-title">${t("defaultOptimal")}</div>
      <div class="setting-row">
        <div><div style="font-weight:500">${t("privacyRedact")}</div><div class="setting-desc">${t("privacyRedactDesc")}</div></div>
        <span id="slotPrivacy"></span>
      </div>
      <div class="setting-row">
        <div><div style="font-weight:500">${t("codemode")}</div><div class="setting-desc">${t("codemodeDesc")}</div></div>
        <span id="slotCodemode"></span>
      </div>
      <div class="setting-row">
        <div><div style="font-weight:500">${t("memlog")}</div><div class="setting-desc">${t("memlogDesc")}</div></div>
        <span id="slotMemlog"></span>
      </div>
      <div class="setting-row">
        <div><div style="font-weight:500">${t("memlogDataDir")}</div><div class="setting-desc">${t("memlogDataDirDesc")}</div></div>
        <div class="path-picker" style="width:320px">
          <input id="memlogDir" class="text-input" style="font-family:var(--mono);font-size:11.5px" value="${escapeAttr(state.memlogDataDir)}" />
          <button class="browse-btn" type="button" id="btnBrowseMemlog">${t("browse")}</button>
        </div>
      </div>
      <div class="setting-row">
        <div><div style="font-weight:500">${t("toolPreset")}</div><div class="setting-desc">${t("toolPresetDesc")}</div></div>
        <span id="slotToolPreset"></span>
      </div>
      <div class="setting-row">
        <div><div style="font-weight:500">${t("mcpExposure")}</div><div class="setting-desc">${t("mcpExposureDesc")}</div></div>
        <span id="slotMcpExposure"></span>
      </div>`;
    $("slotPrivacy").appendChild(createSwitch(state.privacyRedact, (value) => { state.privacyRedact = value; scheduleSettingsSave(); }));
    $("slotCodemode").appendChild(createSwitch(state.codemodeEnabled, (value) => { state.codemodeEnabled = value; scheduleSettingsSave(); }));
    $("slotMemlog").appendChild(createSwitch(state.memlogEnabled, (value) => { state.memlogEnabled = value; scheduleSettingsSave(); }));
    $("memlogDir").oninput = (event) => { state.memlogDataDir = event.target.value; scheduleSettingsSave(); };
    $("btnBrowseMemlog").onclick = () => choosePath("memlogDir", true);
    $("slotToolPreset").appendChild(createCustomSelect([
      { value: "none", label: t("toolPresetNone") },
      { value: "default", label: t("toolPresetDefault") },
      { value: "full", label: t("toolPresetFull") }
    ], state.toolPreset, (value) => { state.toolPreset = value; scheduleSettingsSave(); renderSettingsPane(); }));
    $("slotMcpExposure").appendChild(createCustomSelect([
      { value: "codemode", label: "codemode" },
      { value: "deferred", label: "deferred" },
      { value: "direct", label: "direct" },
      { value: "hidden", label: "hidden" }
    ], state.mcpExposure, (value) => { state.mcpExposure = value; scheduleSettingsSave(); renderSettingsPane(); }));
  } else if (state.activeSettingTab === "usage") {
    if (!state.heatmapCache.total && !state.heatmapRequests.total) {
      loadHeatmap("total");
    }
    const rawDays = heatmapDays("total");
    const byDate = new Map(rawDays.map((d) => [d.date, d]));
    const now = new Date();
    const currentYear = now.getFullYear();
    if (!state.heatmapYear) state.heatmapYear = currentYear;
    const year = state.heatmapYear;

    const startOfYear = new Date(year, 0, 1);
    const endOfYear = new Date(year, 11, 31);
    const startPad = startOfYear.getDay();
    const days = [];
    for (let p = 0; p < startPad; p++) {
      days.push(null);
    }
    for (let dt = new Date(startOfYear); dt <= endOfYear; dt.setDate(dt.getDate() + 1)) {
      const y = dt.getFullYear();
      const m = String(dt.getMonth() + 1).padStart(2, "0");
      const dd = String(dt.getDate()).padStart(2, "0");
      const iso = `${y}-${m}-${dd}`;
      days.push(byDate.get(iso) || { date: iso, tokens: 0, level: 0, cacheRate: 0 });
    }

    const monthLabels = state.language === "en"
      ? ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"]
      : ["1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"];

    const sumRecent = (n) => {
      let acc = 0;
      for (let i = 0; i < n; i++) {
        const dt = new Date(now);
        dt.setDate(now.getDate() - i);
        const iso = `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, "0")}-${String(dt.getDate()).padStart(2, "0")}`;
        acc += Number(byDate.get(iso)?.tokens) || 0;
      }
      return acc;
    };
    const sum7 = sumRecent(7);
    const sum30 = sumRecent(30);
    const sum90 = sumRecent(90);
    const sumAll = rawDays.reduce((sum, day) => sum + (Number(day.tokens) || 0), 0);
    const hitDays = rawDays.filter((day) => Number(day.tokens) > 0);
    const cacheRate = hitDays.length
      ? Math.round(hitDays.reduce((sum, day) => sum + (Number(day.cacheRate) || 0), 0) / hitDays.length)
      : 0;
    const isEn = state.language === "en";

    const todayIso = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}-${String(now.getDate()).padStart(2, "0")}`;
    const filterFrom = state.heatmapFilterFrom || "";
    const filterTo = state.heatmapFilterTo || "";
    const filteredDays = (filterFrom || filterTo)
      ? rawDays.filter((d) => (!filterFrom || d.date >= filterFrom) && (!filterTo || d.date <= filterTo))
      : [];
    const filteredTokens = filteredDays.reduce((sum, d) => sum + (Number(d.tokens) || 0), 0);
    const filteredActive = filteredDays.filter((d) => Number(d.tokens) > 0);
    const filteredCache = filteredActive.length
      ? Math.round(filteredActive.reduce((sum, d) => sum + (Number(d.cacheRate) || 0), 0) / filteredActive.length)
      : 0;

    pane.innerHTML = `
      <div class="heatmap-head">
        <div>
          <div style="font-weight:600;font-size:15px">${t("tokenActivity")}</div>
          <div style="font-family:var(--mono);font-size:12px;color:var(--muted);margin-top:2px">${t("cacheHit")} ${cacheRate}%</div>
        </div>
        <div class="year-pager">
          <button id="btnHeatPrevYear" class="year-btn" type="button" aria-label="Previous year">‹</button>
          <span class="year-label">${year}</span>
          <button id="btnHeatNextYear" class="year-btn" type="button" aria-label="Next year"${year >= currentYear ? " disabled" : ""}>›</button>
        </div>
      </div>
      <div id="heatGrid" class="heatmap-year-grid"></div>
      <div class="heatmap-months">${monthLabels.map((m) => `<span>${m}</span>`).join("")}</div>
      <div class="heatmap-stats">
        <div class="heat-stat">
          <div class="heat-stat-label">${isEn ? "Last 7 days" : "最近 7 天"}</div>
          <div class="heat-stat-value">${fmtTok(sum7)}</div>
        </div>
        <div class="heat-stat">
          <div class="heat-stat-label">${isEn ? "Last 30 days" : "最近 30 天"}</div>
          <div class="heat-stat-value">${fmtTok(sum30)}</div>
        </div>
        <div class="heat-stat">
          <div class="heat-stat-label">${isEn ? "Last 90 days" : "最近 90 天"}</div>
          <div class="heat-stat-value">${fmtTok(sum90)}</div>
        </div>
        <div class="heat-stat">
          <div class="heat-stat-label">${isEn ? "Total" : "累计总量"}</div>
          <div class="heat-stat-value">${fmtTok(sumAll)}</div>
        </div>
      </div>
      <div class="heatmap-filter-bar">
        <div class="heatmap-filter-inputs">
          <span class="heat-stat-label" style="margin:0">${isEn ? "Date range" : "日期筛选"}</span>
          <input id="heatFrom" class="heat-date-input" type="date" max="${todayIso}" value="${escapeAttr(filterFrom)}" />
          <span style="color:var(--muted-dim)">—</span>
          <input id="heatTo" class="heat-date-input" type="date" max="${todayIso}" value="${escapeAttr(filterTo)}" />
          ${(filterFrom || filterTo) ? `<button id="btnHeatClearFilter" class="skills-pop-clear" type="button">${isEn ? "Reset" : "重置"}</button>` : ""}
        </div>
        ${(filterFrom || filterTo) ? `<div class="heatmap-filter-result">${fmtTok(filteredTokens)} · ${filteredActive.length}${isEn ? " active days" : " 天活跃"} · ${t("cacheHit")} ${filteredCache}%</div>` : ""}
      </div>
      <div style="font-size:11.5px;color:var(--muted-dim);margin-top:10px">${t("heatmapHint")}</div>`;

    $("btnHeatPrevYear").onclick = () => {
      state.heatmapYear = year - 1;
      renderSettingsPane();
    };
    $("btnHeatNextYear").onclick = () => {
      if (year < currentYear) {
        state.heatmapYear = year + 1;
        renderSettingsPane();
      }
    };
    $("heatFrom").onchange = (event) => {
      state.heatmapFilterFrom = event.target.value;
      renderSettingsPane();
    };
    $("heatTo").onchange = (event) => {
      state.heatmapFilterTo = event.target.value;
      renderSettingsPane();
    };
    const clearFilterBtn = $("btnHeatClearFilter");
    if (clearFilterBtn) {
      clearFilterBtn.onclick = () => {
        state.heatmapFilterFrom = "";
        state.heatmapFilterTo = "";
        renderSettingsPane();
      };
    }

    const grid = $("heatGrid");
    const tip = $("heatTooltip");
    for (const day of days) {
      const cell = document.createElement("div");
      if (!day) {
        cell.className = "heat-cell heat-cell-pad";
        grid.appendChild(cell);
        continue;
      }
      cell.className = "heat-cell";
      cell.dataset.level = String(day.level || 0);
      cell.onmouseenter = (event) => {
        tip.hidden = false;
        tip.textContent = `${day.date} · ${fmtTok(day.tokens)}${day.tokens > 0 ? ` · ${t("cacheHit")} ${day.cacheRate}%` : ""}`;
        tip.style.left = `${event.clientX + 12}px`;
        tip.style.top = `${event.clientY - 32}px`;
      };
      cell.onmousemove = (event) => {
        tip.style.left = `${event.clientX + 12}px`;
        tip.style.top = `${event.clientY - 32}px`;
      };
      cell.onmouseleave = () => { tip.hidden = true; };
      grid.appendChild(cell);
    }
  } else if (state.activeSettingTab === "archived") {
    const archived = state.conversations.filter((conversation) => conversation.archived);
    const isEn = state.language === "en";
    pane.innerHTML = `
      <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:10px">
        <div class="settings-section-title" style="margin:0">${t("archivedTitle")}${archived.length ? ` (${archived.length})` : ""}</div>
        ${archived.length ? `
          <div style="display:flex;align-items:center;gap:8px">
            <button id="btnRestoreAllArchived" class="secondary-btn" type="button">${isEn ? "Restore all" : "全部恢复"}</button>
            <button id="btnDeleteAllArchived" class="queue-btn" style="color:var(--danger)" type="button">${isEn ? "Delete all" : "全部删除"}</button>
          </div>` : ""}
      </div>
      ${archived.length ? archived.map((conversation) => {
        const project = state.projects.find((item) => item.id === conversation.projectId);
        return `
          <div class="setting-row">
            <div style="min-width:0">
              <div style="font-size:13px;font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">${escapeHtml(conversation.title)}</div>
              <div class="setting-desc">${escapeHtml(project?.name || t("noProject"))} · ${conversation.turns.length} turns</div>
            </div>
            <div class="archived-row-actions">
              <button class="secondary-btn" type="button" data-restore="${escapeAttr(conversation.id)}">${t("restore")}</button>
              <button class="queue-btn" style="color:var(--danger)" type="button" data-archived-delete="${escapeAttr(conversation.id)}">${t("delete")}</button>
            </div>
          </div>`;
      }).join("") : `<div class="empty-state">${t("noArchived")}</div>`}`;
    const restoreAllBtn = $("btnRestoreAllArchived");
    if (restoreAllBtn) {
      restoreAllBtn.onclick = () => {
        const ids = state.conversations.filter((c) => c.archived).map((c) => c.id);
        for (const id of ids) restoreConversation(id);
      };
    }
    const deleteAllBtn = $("btnDeleteAllArchived");
    if (deleteAllBtn) {
      deleteAllBtn.onclick = async () => {
        const ids = state.conversations.filter((c) => c.archived).map((c) => c.id);
        if (!ids.length) return;
        // One confirm for the whole batch; previously this fired one dialog
        // per conversation and the stacked overlays blacked out the window.
        const confirmed = await openDialog({
          title: t("delete"),
          message: t("deleteAllArchivedConfirm", { count: ids.length })
        });
        if (!confirmed) return;
        for (const id of ids) removeConversation(id);
        renderAll();
        renderSettingsPane();
        showToast(t("deletedToast"), "info", 1500);
      };
    }
    pane.querySelectorAll("[data-restore]").forEach((button) => {
      button.onclick = () => restoreConversation(button.dataset.restore);
    });
    pane.querySelectorAll("[data-archived-delete]").forEach((button) => {
      button.onclick = () => deleteConversationById(button.dataset.archivedDelete);
    });
  } else if (state.activeSettingTab === "shortcuts") {
    pane.innerHTML = `
      <div class="settings-section-title">${t("shortcutsTitle")}</div>
      <div class="setting-desc" style="margin:-2px 0 12px">${t("shortcutsHint")}</div>
      ${state.shortcuts.map((shortcut, index) => `
        <div class="setting-row">
          <div>${escapeHtml(t(shortcut.nameKey))}</div>
          <button class="pill-btn" style="font-family:var(--mono);border:1px solid var(--hairline-strong);min-width:120px;justify-content:center" type="button" data-sc-idx="${index}">
            ${escapeHtml(shortcut.keys || "—")}
          </button>
        </div>`).join("")}
      <div style="display:flex;justify-content:flex-end;margin-top:14px">
        <button id="btnResetShortcuts" class="secondary-btn" type="button">${t("resetShortcuts")}</button>
      </div>`;
    pane.querySelectorAll("[data-sc-idx]").forEach((button) => {
      button.onclick = () => startShortcutRecording(Number(button.dataset.scIdx));
    });
    $("btnResetShortcuts").onclick = () => {
      state.shortcuts = SHORTCUT_DEFS.map((def) => ({ ...def, keys: def.def }));
      scheduleSettingsSave();
      refreshTooltips();
      renderSettingsPane();
      showToast(t("shortcutSaved"), "success", 1400);
    };
  } else if (state.activeSettingTab === "appearance") {
    pane.innerHTML = `
      <div class="setting-row">
        <div><div style="font-weight:500">${t("theme")}</div><div class="setting-desc">${t("themeDesc")}</div></div>
        <span id="slotTheme"></span>
      </div>
      <div class="setting-row">
        <div><div style="font-weight:500">${t("language")}</div><div class="setting-desc">${t("languageDesc")}</div></div>
        <span id="slotLang"></span>
      </div>`;
    $("slotTheme").appendChild(createCustomSelect([
      { value: "light", label: t("light") },
      { value: "dark", label: t("dark") }
    ], state.theme, (value) => {
      state.theme = value;
      applyTheme();
      scheduleSettingsSave();
      renderSettingsPane();
    }));
    $("slotLang").appendChild(createCustomSelect([
      { value: "zh-CN", label: "简体中文" },
      { value: "en", label: "English" }
    ], state.language, (value) => {
      state.language = value;
      scheduleSettingsSave();
      renderAll();
      renderSettingsPane();
    }));
  } else if (state.activeSettingTab === "updates") {
    const info = state.updateInfo;
    const available = Boolean(info?.updateAvailable);
    const notes = String(info?.body || "").trim();
    const shortNotes = notes.length > 400 ? `${notes.slice(0, 400)}…` : notes;
    const published = info?.publishedAt
      ? new Date(info.publishedAt).toLocaleDateString(state.language === "en" ? "en-US" : "zh-CN")
      : "";
    pane.innerHTML = `
      <div class="setting-row">
        <div><div style="font-weight:500">${t("currentVersion")}</div><div class="setting-desc" style="font-family:var(--mono)">Pi Desktop v${escapeHtml(state.version || "0.1.0")}</div></div>
        <button id="btnCheckUpdates" class="primary-btn" type="button"${state.updateChecking ? " disabled" : ""}>${escapeHtml(state.updateChecking ? t("checkingForUpdates") : t("checkUpdates"))}</button>
      </div>
      ${available ? `
        <div class="update-card">
          <div class="update-card-head">
            <div>
              <div class="update-card-title">${escapeHtml(t("updateAvailable", { version: info.latestVersion || "" }))}</div>
              ${published ? `<div class="setting-desc">${escapeHtml(t("publishedAt"))} · ${escapeHtml(published)}</div>` : ""}
            </div>
            <button id="btnInstallUpdate" class="primary-btn" type="button"${state.updateDownloading ? " disabled" : ""}>${escapeHtml(state.updateDownloading ? t("downloadingUpdate") : t("downloadUpdate"))}</button>
          </div>
          ${shortNotes ? `<div class="update-notes"><div class="setting-desc" style="margin-bottom:4px">${escapeHtml(t("releaseNotes"))}</div><pre>${escapeHtml(shortNotes)}</pre></div>` : ""}
        </div>` : ""}
      <div class="setting-row">
        <div><div style="font-weight:500">${t("autoUpdate")}</div><div class="setting-desc">${t("autoUpdateDesc")}</div></div>
        <span id="slotAutoUpdate"></span>
      </div>`;
    $("btnCheckUpdates").onclick = () => { if (!state.updateChecking) void checkForUpdates(); };
    $("btnInstallUpdate")?.addEventListener("click", () => { void downloadAndInstallUpdate(); });
    $("slotAutoUpdate").appendChild(createSwitch(state.autoUpdate, (value) => {
      state.autoUpdate = value;
      scheduleSettingsSave();
    }));
  }
  refreshTooltips(pane);
}

function choosePath(inputId, directory) {
  const input = $(inputId);
  if (!input) return;
  if (window.piDesktop?.pickPath) {
    Promise.resolve(window.piDesktop.pickPath({ directory })).then((picked) => {
      const value = Array.isArray(picked) ? picked[0] : picked;
      if (typeof value === "string" && value) input.value = value;
    }).catch(() => {});
    return;
  }
  const picker = document.createElement("input");
  picker.type = "file";
  if (directory) picker.webkitdirectory = true;
  picker.onchange = () => {
    const files = Array.from(picker.files || []);
    if (!files.length) return;
    let value = "";
    if (files[0].path) value = files[0].path;
    else if (directory && files[0].webkitRelativePath) value = files[0].webkitRelativePath.split("/")[0];
    else if (!directory && files[0].webkitRelativePath) value = files[0].webkitRelativePath;
    else value = files[0].name;
    input.value = value;
    input.dispatchEvent(new Event("input", { bubbles: true }));
    showToast(t("pathSelected"), "info", 1200);
  };
  picker.click();
}

let recordingShortcutId = null;

function startShortcutRecording(index) {
  const shortcut = state.shortcuts[index];
  if (!shortcut) return;
  recordingShortcutId = shortcut.id;
  renderSettingsPane();
  const button = document.querySelector(`[data-sc-idx="${index}"]`);
  if (button) button.textContent = t("recording");
}

function finishShortcutRecording(event) {
  if (!recordingShortcutId) return false;
  const shortcut = state.shortcuts.find((item) => item.id === recordingShortcutId);
  if (!shortcut) { recordingShortcutId = null; return false; }
  if (event.key === "Escape") {
    recordingShortcutId = null;
    renderSettingsPane();
    event.preventDefault();
    return true;
  }
  if (event.key === "Backspace" || event.key === "Delete") {
    shortcut.keys = "";
    recordingShortcutId = null;
    scheduleSettingsSave();
    refreshTooltips();
    renderSettingsPane();
    event.preventDefault();
    return true;
  }
  if (["Control", "Alt", "Shift", "Meta"].includes(event.key)) return true;
  const parts = [];
  if (event.ctrlKey) parts.push("Ctrl");
  if (event.altKey) parts.push("Alt");
  if (event.shiftKey) parts.push("Shift");
  if (event.metaKey) parts.push("Meta");
  let key = event.key.length === 1 ? event.key.toUpperCase() : event.key;
  if (event.key === " ") key = "Space";
  parts.push(key);
  const keys = parts.join("+");
  const conflict = state.shortcuts.find((item) => item.id !== shortcut.id && item.keys && item.keys.toLowerCase() === keys.toLowerCase());
  shortcut.keys = keys;
  recordingShortcutId = null;
  scheduleSettingsSave();
  refreshTooltips();
  renderSettingsPane();
  showToast(conflict ? t("shortcutConflict", { name: t(conflict.nameKey) }) : t("shortcutSaved"), conflict ? "danger" : "success", 1600);
  event.preventDefault();
  event.stopPropagation();
  return true;
}

async function saveModelToServer(model) {
  try {
    await API.request("/api/models", { method: "POST", body: model, timeout: 2200 });
  } catch {
    // Local state already contains the model.
  }
}

async function deleteModel(index) {
  const model = state.models[index];
  if (!model) return;
  const confirmed = await openDialog({
    title: t("delete"),
    message: t("deleteModelConfirm", { name: model.name || model.id })
  });
  if (!confirmed) return;
  state.models.splice(index, 1);
  if (state.modelIndex >= state.models.length) state.modelIndex = Math.max(0, state.models.length - 1);
  renderModelMenu();
  renderSettingsPane();
  try {
    await API.request(`/api/models?provider=${encodeURIComponent(model.provider || "custom")}&id=${encodeURIComponent(model.id)}`, { method: "DELETE", timeout: 1800 });
  } catch {
    // Local deletion remains.
  }
  showToast(t("modelDeleted"), "info", 1400);
}

async function testMcpConnection(index) {
  const server = state.mcpServers[index];
  if (!server) return;
  server.testStatus = "testing";
  server.testLatency = null;
  renderSettingsPane();
  const started = performance.now();
  let result = null;
  let fromApi = false;
  try {
    const data = await API.request("/api/mcp/test", {
      method: "POST",
      body: {
        ...server,
        id: server.id,
        serverId: server.id,
        name: server.id,
        transport: server.transport
      },
      timeout: 4200
    });
    result = data?.data && typeof data.data === "object" ? data.data : data;
    fromApi = true;
  } catch {
    // Preview mode still exercises the local state transition.
  }
  if (!fromApi) {
    await delay(650);
    result = { ok: true, tools: server.tools || 0, latencyMs: Math.round(performance.now() - started), simulated: true };
  }
  const ok = result?.ok ?? result?.success ?? result?.connected ?? true;
  server.testStatus = ok ? "ok" : "fail";
  server.testLatency = Number(result?.latencyMs ?? result?.latency ?? Math.round(performance.now() - started));
  if (typeof result?.tools === "number") server.tools = result.tools;
  renderSettingsPane();
  showToast(ok ? t("testOk") : t("testFail"), ok ? "success" : "danger", 1600);
}

/* -------------------------------------------------------------------------- */
/* Conversation actions                                                       */
/* -------------------------------------------------------------------------- */

async function loadSessionDetail(conversation) {
  if (!conversation || !conversation.sessionId || !state.backendOnline) return;
  if (sessionDetailRequests.get(conversation.id) === conversation) return;
  sessionDetailRequests.set(conversation.id, conversation);
  try {
    const detail = await API.request(`/api/sessions/detail?id=${encodeURIComponent(conversation.sessionId)}`, { timeout: 8000 });
    if (!detail || typeof detail !== "object") return;
    if (detail.cwd || detail.projectPath) conversation.cwd = String(detail.cwd || detail.projectPath);
    if (detail.repoRoot) conversation.repoRoot = String(detail.repoRoot);
    if (detail.model) conversation.model = String(detail.model);
    if (detail.provider) conversation.provider = String(detail.provider);
    conversation.detailHasMore = Boolean(detail.hasMore);
    conversation.detailNextBefore = String(detail.nextBefore || "");
    conversation.detailTotalTurns = Number(detail.totalTurnCount) || 0;
    applyContextMetrics(conversation, detail);
    if (!Array.isArray(detail.contextBreakdown)) conversation.contextBreakdown = [];
    if (Array.isArray(detail.turns) && !conversation.running) {
      conversation.turns = detail.turns.map((turn, index) => normalizeTurn({ ...turn, id: turn.id || `turn_${index + 1}` }, index));
    }
    if (Array.isArray(detail.files)) {
      conversation.files = normalizeFiles(detail.files);
      if (!conversation.files.length) conversation.files = collectConvFiles(conversation);
    } else if (!conversation.files.length) {
      conversation.files = collectConvFiles(conversation);
    }
    if (conversation.id === state.activeConvId) {
      renderMessages();
      renderRightPanel();
      renderSidebar();
      renderTopbar();
      renderContextPopover();
    }
  } catch (error) {
    if (!conversation.turns.length) {
      showToast(t("sessionDetailFailed", { message: error?.message || String(error) }), "danger", 3000);
    }
  } finally {
    if (sessionDetailRequests.get(conversation.id) === conversation) {
      sessionDetailRequests.delete(conversation.id);
    }
  }
}

async function loadEarlierTurns(conversation) {
  if (!conversation || !conversation.sessionId || !conversation.detailNextBefore || !state.backendOnline) return;
  try {
    const detail = await API.request(
      `/api/sessions/detail?id=${encodeURIComponent(conversation.sessionId)}&limit=20&before=${encodeURIComponent(conversation.detailNextBefore)}`,
      { timeout: 15000 }
    );
    const older = Array.isArray(detail?.turns) ? detail.turns.map((turn, index) => normalizeTurn({ ...turn, id: turn.id || `older_${index + 1}` }, index)) : [];
    conversation.turns = [...older, ...conversation.turns];
    conversation.detailHasMore = Boolean(detail?.hasMore);
    conversation.detailNextBefore = String(detail?.nextBefore || "");
    if (conversation.id === state.activeConvId) {
      renderMessages();
      renderTopbar();
    }
  } catch (error) {
    showToast(t("sessionDetailFailed", { message: error?.message || String(error) }), "danger", 3000);
  }
}

function selectConversation(id) {
  const conversation = state.conversations.find((item) => item.id === id);
  if (!conversation) return;
  state.activeConvId = id;
  // Keep the active project in sync with the conversation being viewed so the
  // main "New Conversation" button targets the project you are working in.
  if (conversation.projectId) state.activeProjectId = conversation.projectId;
  conversation.unread = false;
  state.reviewFiles = null;
  state.rightTab = "files";
  const files = collectConvFiles(conversation);
  if (!files.some((file) => file.path === state.activeFilePath)) state.activeFilePath = files[0]?.path || null;
  renderAll();
  if (conversation.running || activeRuns.get(conversation.id)) setRunningUI(true);
  else setRunningUI(false);
  void loadSessionDetail(conversation);
}

function openProject(project) {
  state.activeProjectId = project.id;
  expandedProjectIds.add(project.id);
  const first = state.conversations.find((conversation) =>
    !conversation.archived && projectMatchesConversation(conversation, project)
  );
  if (first) {
    selectConversation(first.id);
    showToast(t("projectLocated"), "info", 1200);
  } else {
    newChat(project.id);
  }
  renderSidebar();
}

function newChat(projectId = null) {
  const composer = $("composerInput");
  if (composer) {
    composer.value = "";
    composer.style.height = "";
  }
  state.attachments = [];
  state.selectedSkills = [];
  renderAttachments();
  renderSkills();
  const targetProjectId = projectId || state.activeProjectId || state.projects?.[0]?.id || null;
  const project = state.projects.find((item) => item.id === targetProjectId) || null;
  if (project) state.activeProjectId = project.id;
  const conversation = makeNewConversation();
  if (project) {
    conversation.projectId = project.id;
    conversation.cwd = project.path || conversation.cwd;
  } else if (projectId) {
    conversation.projectId = projectId;
  }
  state.conversations.unshift(conversation);
  state.activeConvId = conversation.id;
  state.reviewFiles = null;
  state.rightTab = "files";
  state.activeFilePath = null;
  renderAll();
  setRunningUI(false);
  $("composerInput").focus();
}

function archiveConversation(conversation) {
  if (!conversation || conversation.archived) return;
  conversation.archived = true;
  sessionAction("archive", { sessionId: conversation.sessionId || conversation.id });
  if (state.activeConvId === conversation.id) {
    const next = state.conversations.find((item) => !item.archived);
    if (next) {
      state.activeConvId = next.id;
      next.unread = false;
    } else {
      const fresh = makeNewConversation();
      state.conversations.unshift(fresh);
      state.activeConvId = fresh.id;
    }
    // Keep the "New Conversation" target in sync with the conversation shown.
    const successor = activeConv();
    if (successor?.projectId) state.activeProjectId = successor.projectId;
  }
  renderAll();
  showToast(t("archivedToast"), "info", 1500);
}

function restoreConversation(id) {
  const conversation = state.conversations.find((item) => item.id === id);
  if (!conversation) return;
  conversation.archived = false;
  sessionAction("unarchive", { sessionId: conversation.sessionId || id });
  renderAll();
  renderSettingsPane();
  showToast(t("restoredToast"), "success", 1500);
}

// Removes one conversation from state and asks the backend to delete it.
// Callers own rendering/toasts so batch flows can confirm once and render once.
function removeConversation(id) {
  const index = state.conversations.findIndex((item) => item.id === id);
  if (index < 0) return null;
  const [conversation] = state.conversations.splice(index, 1);
  if (state.activeConvId === id) {
    const next = state.conversations.find((item) => !item.archived);
    if (next) state.activeConvId = next.id;
    else {
      const fresh = makeNewConversation();
      state.conversations.unshift(fresh);
      state.activeConvId = fresh.id;
    }
    // Keep the "New Conversation" target in sync with the conversation shown.
    const successor = activeConv();
    if (successor?.projectId) state.activeProjectId = successor.projectId;
  }
  sessionAction("delete", { sessionId: conversation.sessionId || id });
  return conversation;
}

async function deleteConversationById(id) {
  const conversation = state.conversations.find((item) => item.id === id);
  if (!conversation) return;
  const confirmed = await openDialog({
    title: t("delete"),
    message: `${t("delete")} “${conversation.title}”?`
  });
  if (!confirmed) return;
  removeConversation(id);
  renderAll();
  renderSettingsPane();
  showToast(t("deletedToast"), "info", 1500);
}

function mergeBackendSessions(sessions = []) {
  const byId = new Map(state.conversations.map((conversation) => [conversation.id, conversation]));
  for (const raw of sessions) {
    const normalized = normalizeConversation(raw, byId.size);
    const previous = byId.get(normalized.id);
    if (previous) {
      byId.set(normalized.id, {
        ...previous,
        ...normalized,
        turns: previous.turns?.length ? previous.turns : normalized.turns,
        files: previous.files?.length ? previous.files : normalized.files,
        running: previous.running || normalized.running
      });
    } else {
      byId.set(normalized.id, normalized);
    }
  }
  state.conversations = Array.from(byId.values());
}

async function forkConversation(conversation, turnIndex = null) {
  if (!conversation) return;
  if (!state.backendOnline) {
    const copy = structuredClone(conversation);
    copy.id = `c_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`;
    copy.sessionId = "";
    copy.sessionPath = "";
    copy.title = `${conversation.title} (Fork)`;
    copy.pinned = false;
    copy.archived = false;
    copy.unread = false;
    copy.running = false;
    if (Number.isInteger(turnIndex)) copy.turns = copy.turns.slice(0, turnIndex + 1);
    state.conversations.unshift(copy);
    state.activeConvId = copy.id;
    renderAll();
    showToast(t("forked"), "success", 1600);
    return;
  }

  const targetTurn = Number.isInteger(turnIndex)
    ? conversation.turns[turnIndex]
    : conversation.turns[conversation.turns.length - 1];
  const entryId = targetTurn?.entryId
    || (activeRuns.get(conversation.id)?.entryId || "")
    || conversation.lastEntryId;
  if (!entryId) {
    showToast(t("forkEntryMissing"), "danger", 2600);
    return;
  }
  const project = projectForConversation(conversation);
  const projectPath = String(project?.path || conversation.projectPath || conversation.cwd || "");
  const beforeIds = new Set(state.conversations.map((item) => item.id));
  const sourceSessionId = String(conversation.sessionId || "");
  const sourceSessionPath = String(conversation.sessionPath || "");
  try {
    const response = await API.request("/api/chat/fork", {
      method: "POST",
      timeout: 30000,
      body: {
        entryId,
        sessionId: conversation.sessionId || "",
        sessionPath: conversation.sessionPath || "",
        projectPath,
        cwd: conversation.cwd || projectPath
      }
    });
    if (response?.cancelled) return;
    const responseSessionId = String(response?.sessionId || "");
    const responseSessionPath = String(response?.sessionPath || "");
    const responseHasNewSession = Boolean(
      (responseSessionId && responseSessionId !== sourceSessionId)
      || (responseSessionPath && responseSessionPath !== sourceSessionPath)
    );
    const samePath = (left, right) => {
      const normalize = (value) => String(value || "").trim().replace(/[\\/]+$/, "").toLowerCase();
      return Boolean(normalize(left)) && normalize(left) === normalize(right);
    };
    const findForkedConversation = () => {
      if (responseSessionId && responseSessionId !== sourceSessionId) {
        const exact = state.conversations.find((item) =>
          item.id === responseSessionId || item.sessionId === responseSessionId
        );
        if (exact) return exact;
      }
      if (responseSessionPath && responseSessionPath !== sourceSessionPath) {
        const exact = state.conversations.find((item) => samePath(item.sessionPath, responseSessionPath));
        if (exact) return exact;
      }
      const parentMatch = state.conversations.find((item) =>
        item.id !== conversation.id && samePath(item.parentSessionPath, sourceSessionPath)
      );
      if (parentMatch) return parentMatch;
      return state.conversations.find((item) => !beforeIds.has(item.id) && item.id !== conversation.id) || null;
    };
    let selected = null;
    const attempts = responseHasNewSession ? 1 : 18;
    for (let attempt = 0; attempt < attempts; attempt += 1) {
      try {
        const snapshot = await API.request("/api/sessions", { timeout: 5000 });
        if (Array.isArray(snapshot.sessions)) {
          mergeBackendSessions(snapshot.sessions);
          selected = findForkedConversation();
        }
      } catch {
        // The fork itself succeeded; keep polling for the background session scan.
      }
      if (selected || attempt + 1 >= attempts) break;
      await delay(250);
    }
    if (!selected && responseHasNewSession) {
      selected = normalizeConversation({
        id: responseSessionId || responseSessionPath,
        sessionId: responseSessionId,
        sessionPath: responseSessionPath,
        parentSessionPath: conversation.sessionPath,
        title: `${conversation.title} (Fork)`,
        projectPath,
        cwd: conversation.cwd || projectPath,
        turns: Number.isInteger(turnIndex) ? structuredClone(conversation.turns.slice(0, turnIndex + 1)) : structuredClone(conversation.turns),
        files: structuredClone(conversation.files || [])
      }, state.conversations.length);
      state.conversations.unshift(selected);
    }
    if (selected) {
      if (!selected.turns?.length && conversation.turns?.length) {
        selected.turns = structuredClone(
          Number.isInteger(turnIndex) ? conversation.turns.slice(0, turnIndex + 1) : conversation.turns
        );
      }
      if (!selected.files?.length && conversation.files?.length) {
        selected.files = structuredClone(conversation.files);
      }
      state.activeConvId = selected.id;
    }
    renderAll();
    showToast(t("forked"), "success", 1600);
  } catch (error) {
    showToast(t("forkFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
}

async function openProjectMenu(project, anchorEl) {
  const menu = $("convCtxMenu");
  if ($("fileCtxMenu")) $("fileCtxMenu").hidden = true;
  const rect = anchorEl.getBoundingClientRect();
  menu.hidden = false;
  menu.style.left = `${Math.min(rect.right + 6, window.innerWidth - 210)}px`;
  menu.style.top = `${Math.min(rect.top, window.innerHeight - 190)}px`;
  menu.innerHTML = `
    <button class="ctx-menu-item" data-pact="edit"><span>${escapeHtml(t("projectMenuEdit"))}</span></button>
    <button class="ctx-menu-item" data-pact="open"><span>${escapeHtml(t("projectMenuOpen"))}</span></button>
    <div class="ctx-menu-sep"></div>
    <button class="ctx-menu-item danger" data-pact="remove"><span>${escapeHtml(t("projectMenuRemove"))}</span></button>
  `;
  menu.querySelectorAll("[data-pact]").forEach((btn) => {
    btn.onclick = async () => {
      const act = btn.dataset.pact;
      menu.hidden = true;
      if (act === "edit") {
        openEditProjectModal(project);
      } else if (act === "open") {
        runFileLocationAction("open", project.path);
      } else if (act === "remove") {
        const confirmed = await openDialog({
          title: t("projectMenuRemove"),
          message: t("projectRemoveQuestion", { name: project.name })
        });
        if (!confirmed) return;
        if (state.backendOnline) {
          try {
            await API.request(`/api/projects?path=${encodeURIComponent(project.path)}`, { method: "DELETE", timeout: 8000 });
          } catch (error) {
            showToast(t("projectActionFailed", { message: error?.message || String(error) }), "danger", 2600);
            return;
          }
        }
        state.projects = state.projects.filter((p) => p.id !== project.id);
        if (state.activeProjectId === project.id) state.activeProjectId = null;
        renderSidebar();
        renderTopbar();
        showToast(t("projectRemoved"), "info", 1600);
      }
    };
  });
}

function openEditProjectModal(project) {
  const modal = $("modalProject");
  modal.dataset.editId = project ? project.id : "";
  modal.dataset.editPath = project ? project.path : "";
  const titleEl = modal.querySelector(".modal-head span");
  if (titleEl) titleEl.textContent = project ? t("editProject") : t("projectModalTitle");
  $("inpProjName").value = project ? project.name : "";
  $("inpProjPath").value = project ? project.path : "";
  const saveBtn = $("btnCreateProject");
  if (saveBtn) saveBtn.textContent = project ? t("save") : t("createProject");
  modal.hidden = false;
  $("inpProjName").focus();
}

function openConvMenu(conversation, anchorEl) {
  const menu = $("convCtxMenu");
  if (!menu) return;
  if ($("fileCtxMenu")) $("fileCtxMenu").hidden = true;
  const rect = anchorEl.getBoundingClientRect();
  menu.hidden = false;
  menu.style.left = `${Math.min(rect.right + 6, window.innerWidth - 220)}px`;
  menu.style.top = `${Math.min(rect.top, window.innerHeight - 340)}px`;
  const hint = (id) => {
    const keys = getShortcut(id);
    return keys ? `<span class="shortcut-hint">${escapeHtml(keys)}</span>` : "";
  };
  menu.innerHTML = `
    <button class="ctx-menu-item" data-act="rename"><span>${t("rename")}</span></button>
    <button class="ctx-menu-item" data-act="pin"><span>${conversation.pinned ? t("unpin") : t("pin")}</span></button>
    <button class="ctx-menu-item" data-act="unread"><span>${conversation.unread ? t("markRead") : t("markUnread")}</span></button>
    <div class="ctx-menu-sep"></div>
    <button class="ctx-menu-item" data-act="copy"><span>${t("copyConversation")}</span></button>
    <button class="ctx-menu-item" data-act="fork"><span>${t("fork")}</span></button>
    <div class="ctx-menu-sep"></div>
    <button class="ctx-menu-item" data-act="archive"><span>${t("archive")}</span>${hint("archive")}</button>
    <button class="ctx-menu-item danger" data-act="delete"><span>${t("delete")}</span></button>`;
  menu.querySelectorAll("[data-act]").forEach((button) => {
    button.onclick = async () => {
      const action = button.dataset.act;
      menu.hidden = true;
      if (action === "rename") {
        const value = await openDialog({ title: t("renamePrompt"), input: true, value: conversation.title });
        if (value && value.trim()) {
          conversation.title = value.trim();
          conversation.titleChangedManually = true;
          conversation.titleSummarized = true;
          sessionAction("rename", { sessionId: conversation.sessionId || conversation.id, title: conversation.title });
          renderAll();
        }
      } else if (action === "pin") {
        conversation.pinned = !conversation.pinned;
        sessionAction("pin", { sessionId: conversation.sessionId || conversation.id, pinned: conversation.pinned });
        renderAll();
      } else if (action === "unread") {
        conversation.unread = !conversation.unread;
        sessionAction("unread", { sessionId: conversation.sessionId || conversation.id, unread: conversation.unread });
        renderAll();
      } else if (action === "copy") {
        const transcript = conversation.turns.map((turn) => `${turn.user}\n\n${turn.reply}`).join("\n\n---\n\n");
        await copyText(transcript);
        showToast(t("copied"), "success", 1400);
      } else if (action === "fork") {
        forkConversation(conversation);
      } else if (action === "archive") {
        archiveConversation(conversation);
      } else if (action === "delete") {
        await deleteConversationById(conversation.id);
      }
    };
  });
}

/* -------------------------------------------------------------------------- */
/* Chat execution                                                             */
/* -------------------------------------------------------------------------- */

const ICON_SEND = `<svg class="icon" style="width:16px;height:16px" viewBox="0 0 24 24"><path d="M12 19V5M5 12l7-7 7 7"/></svg>`;
const ICON_STOP = `<svg width="16" height="16" viewBox="0 0 24 24"><rect x="6.5" y="6.5" width="11" height="11" rx="2.5" fill="var(--danger)"/></svg>`;
const ICON_MAX = `<svg class="icon" viewBox="0 0 24 24"><rect x="5" y="5" width="14" height="14" rx="1.5"/></svg>`;
const ICON_RESTORE = `<svg class="icon" viewBox="0 0 24 24"><rect x="4" y="7" width="12" height="12" rx="1.5"/><path d="M8 7V5a1.5 1.5 0 0 1 1.5-1.5H18a1.5 1.5 0 0 1 1.5 1.5v8.5A1.5 1.5 0 0 1 18 15h-2"/></svg>`;

const activeRuns = new Map();
const sessionDetailRequests = new Map();
let chatEventSource = null;
let chatStreamPromise = null;
let chatStreamReady = false;
let chatStreamReconnectTimer = null;
let chatLastEventId = 0;
let extensionUIChain = Promise.resolve();
const handledExtensionRequests = new Set();
const pendingStreamRenders = new Map();

function setRunningUI(running) {
  state.isRunning = running;
  const button = $("btnSend");
  if (!button) return;
  const hasDraft = Boolean(($("composerInput")?.value || "").trim()) || (state.attachments || []).length > 0;
  const showStop = Boolean(running) && !hasDraft;
  button.classList.toggle("running", showStop);
  button.innerHTML = showStop ? ICON_STOP : ICON_SEND;
  button.dataset.ttKey = showStop ? "stop" : running ? "steer" : "send";
  const queueButton = $("btnQueueFollowUp");
  if (queueButton) {
    queueButton.hidden = !running || !hasDraft;
    queueButton.textContent = t("queueSend");
    queueButton.dataset.ttKey = "queueSend";
  }
  const input = $("composerInput");
  if (input) {
    input.placeholder = running
      ? hasDraft ? t("steerPlaceholder") : t("followUpPlaceholder")
      : t("placeholder");
  }
  const hint = $("composerModeHint");
  if (hint) {
    hint.hidden = !running || !hasDraft;
    hint.innerHTML = `<span class="mode-steer">${escapeHtml(t("steerHint"))}</span><span class="mode-queue">${escapeHtml(t("queueHint"))}</span>`;
  }
  refreshTooltips(button.parentElement || document);
}

function updateWindowButton() {
  const button = $("btnWinMax");
  if (!button) return;
  button.innerHTML = state.windowMaximized ? ICON_RESTORE : ICON_MAX;
  button.dataset.ttKey = state.windowMaximized ? "restoreWindow" : "maximize";
  refreshTooltips(button.parentElement || document);
}

async function windowAction(action) {
  let endpoint = action;
  const previousMaximized = state.windowMaximized;
  if (action === "maximize") {
    state.windowMaximized = !state.windowMaximized;
    endpoint = state.windowMaximized ? "maximize" : "restore";
    updateWindowButton();
  }
  try {
    await API.request(`/api/window/${endpoint}`, { method: "POST", body: {}, timeout: 1800 });
    if (action === "close") showToast(t("windowCloseSent"), "success", 1400);
  } catch {
    state.windowMaximized = previousMaximized;
    updateWindowButton();
    showToast(t("windowPreview"), "info", 1400);
  }
}

function closeChatStream() {
  clearTimeout(chatStreamReconnectTimer);
  chatStreamReconnectTimer = null;
  chatStreamReady = false;
  chatStreamPromise = null;
  if (chatEventSource) {
    chatEventSource.close();
    chatEventSource = null;
  }
}

function scheduleChatStreamReconnect() {
  if (!state.backendOnline || chatStreamReconnectTimer) return;
  chatStreamReconnectTimer = setTimeout(() => {
    chatStreamReconnectTimer = null;
    if (state.backendOnline) connectChatStream();
  }, 1400);
}

function connectChatStream() {
  if (chatStreamReady && chatEventSource && chatEventSource.readyState !== EventSource.CLOSED) {
    return Promise.resolve(true);
  }
  if (chatStreamPromise) return chatStreamPromise;
  if (typeof EventSource === "undefined") return Promise.resolve(false);

  clearTimeout(chatStreamReconnectTimer);
  chatStreamReconnectTimer = null;
  const query = chatLastEventId > 0 ? `?lastEventId=${encodeURIComponent(chatLastEventId)}` : "";
  const source = new EventSource(`/api/chat/stream${query}`);
  chatEventSource = source;
  chatStreamPromise = new Promise((resolve) => {
    let resolveReady = resolve;
    const timer = setTimeout(() => {
      if (source !== chatEventSource || chatStreamReady) return;
      resolveReady?.(false);
      resolveReady = null;
      chatStreamPromise = null;
      source.close();
      chatEventSource = null;
      scheduleChatStreamReconnect();
    }, 3500);
    source.onmessage = (message) => {
      if (source !== chatEventSource) return;
      let event;
      try {
        event = JSON.parse(message.data);
      } catch {
        return;
      }
      const eventId = Number(message.lastEventId);
      if (Number.isFinite(eventId) && eventId > 0) chatLastEventId = eventId;
      if (event?.type === "bridge_ready") {
        clearTimeout(timer);
        chatStreamReady = true;
        resolveReady?.(true);
        resolveReady = null;
      }
      handleChatEvent(event);
    };
    source.onerror = () => {
      if (source !== chatEventSource) return;
      clearTimeout(timer);
      resolveReady?.(false);
      resolveReady = null;
      chatStreamReady = false;
      chatStreamPromise = null;
      source.close();
      chatEventSource = null;
      scheduleChatStreamReconnect();
    };
  });
  return chatStreamPromise;
}

async function ensureChatStream() {
  if (!state.backendOnline) return false;
  if (chatStreamReady) return true;
  return connectChatStream();
}

function runTargetFor(conversation) {
  if (!conversation) return null;
  const run = activeRuns.get(conversation.id);
  if (!run) return null;
  const turn = (conversation.turns || []).find((item) => item.id === run.turnId);
  return turn ? { conversation, turn, run } : null;
}

function activeRunTarget() {
  const conversation = state.conversations.find((item) => item.id === state.activeConvId);
  return runTargetFor(conversation);
}

let userPinnedBottom = true;
function isNearBottom(scroller) {
  if (!scroller) return true;
  return scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight <= 48;
}

function scheduleStreamRender(conversation) {
  if (!conversation || conversation.id !== state.activeConvId) return;
  if (pendingStreamRenders.has(conversation.id)) return;
  const raf = window.requestAnimationFrame || ((callback) => setTimeout(callback, 16));
  const id = raf(() => {
    pendingStreamRenders.delete(conversation.id);
    const scroller = $("messagesScroll");
    const shouldFollow = userPinnedBottom && isNearBottom(scroller);
    renderMessages();
    if (scroller && shouldFollow) scroller.scrollTop = scroller.scrollHeight;
  });
  pendingStreamRenders.set(conversation.id, id);
}

function syncConversationSession(conversation, payload = {}) {
  if (!conversation || !payload) return;
  if (payload.sessionId) conversation.sessionId = String(payload.sessionId);
  if (payload.sessionPath) conversation.sessionPath = String(payload.sessionPath);
  if (payload.cwd) conversation.cwd = String(payload.cwd);
  if (payload.projectPath) conversation.projectPath = String(payload.projectPath);
  if (conversation.titlePending && conversation.sessionId && !conversation.titleSummarized && !conversation.titleChangedManually) {
    conversation.titlePending = false;
    void requestSessionSummary(conversation, { final: Boolean(conversation.titleFinalPending) });
  }
}

function syncBridgeStatus(status = {}, allowIdleFinalize = false) {
  const conversation = resolveEventConversation(status);
  if (!conversation) return;
  syncConversationSession(conversation, status);
  const run = activeRuns.get(conversation.id);
  if (status.running && !run) {
    conversation.running = true;
    renderSidebar();
    if (conversation.id === state.activeConvId) setRunningUI(true);
  }
  if (allowIdleFinalize && status.running === false && run) {
    const target = runTargetFor(conversation);
    if (target) finalizeActiveRun(target.conversation, target.turn, { aborted: Boolean(status.aborted) });
  }
}

function chatModelRef() {
  const model = state.models[state.modelIndex] || state.models[0];
  if (!model) return "";
  const id = String(model.id || "");
  if (id.includes("/") || !model.provider) return id;
  return `${model.provider}/${id}`;
}

function currentThinkingLevel() {
  const model = state.models[state.modelIndex] || state.models[0];
  if (!model || !Array.isArray(model.efforts) || !model.efforts.length) return "";
  const idx = Math.max(0, Math.min(Number(model.effortIdx) || 0, model.efforts.length - 1));
  const raw = String(model.efforts[idx] || "").toLowerCase();
  if (!raw) return "";
  const aliases = {
    "关闭": "off",
    "低": "low",
    "中": "medium",
    "高": "high",
    "极高": "xhigh",
    "最大": "max",
    "ultra": "max",
    "max": "max"
  };
  return aliases[raw] || raw;
}

function attachmentImages(attachments = []) {
  return (attachments || [])
    .filter((attachment) => isImageAttachment(attachment))
    .map((attachment) => {
      let data = String(attachment.data || attachment.base64 || "");
      if (!data && typeof attachment.url === "string" && attachment.url.startsWith("data:")) data = attachment.url;
      return {
        type: "image",
        data: stripDataUrl(data),
        mimeType: attachment.mimeType || attachment.type || imageMimeForPath(attachment.name) || "image/png"
      };
    })
    .filter((image) => image.data);
}

function readBlobAsDataUrl(blob) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(typeof reader.result === "string" ? reader.result : "");
    reader.onerror = () => reject(reader.error || new Error("FileReader failed"));
    reader.readAsDataURL(blob);
  });
}

async function ensureAttachmentData(attachments = []) {
  await Promise.all((attachments || []).filter((attachment) => isImageAttachment(attachment)).map(async (attachment) => {
    if (attachment.ready) {
      try { await attachment.ready; } catch { /* fall through to the blob fallback */ }
    }
    let data = String(attachment.data || attachment.base64 || "");
    if (!data && typeof attachment.url === "string" && attachment.url.startsWith("data:")) data = parseDataUrl(attachment.url)?.data || "";
    if (!data && typeof attachment.url === "string" && attachment.url.startsWith("blob:")) {
      try {
        const blob = await fetch(attachment.url).then((response) => response.blob());
        const dataUrl = await readBlobAsDataUrl(blob);
        const parsed = parseDataUrl(dataUrl);
        if (parsed) {
          data = parsed.data;
          attachment.mimeType = attachment.mimeType || parsed.mimeType;
          attachment.type = attachment.type || parsed.mimeType;
        }
      } catch {
        // The send path reports the missing image through its normal error state.
      }
    }
    attachment.data = stripDataUrl(data);
  }));
  return attachments;
}

function canonicalSkillCommandName(skillId) {
  const clean = String(skillId || "").trim();
  if (!clean) return "";
  const lower = clean.toLowerCase();
  if (lower.startsWith("/skill:")) return clean.slice(7);
  if (lower.startsWith("skill:")) return clean.slice(6);
  if (clean.startsWith("/")) return clean.slice(1);
  const matched = (state.allSkills || []).find((skill) =>
    skill.id === clean
    || skill.name === clean
    || skill.path === clean
    || skill.dir === clean
  );
  const name = String(matched?.name || matched?.id || clean).trim();
  return name;
}

function withSkillCommands(text, skills = []) {
  const entries = [];
  for (const skill of skills || []) {
    const name = canonicalSkillCommandName(skill);
    if (!name || entries.some((item) => item.name === name)) continue;
    const meta = (state.allSkills || []).find((item) => item.id === skill || item.name === name || item.id === name) || {};
    const rawPath = String(meta.path || "").trim();
    const rawDir = String(meta.dir || "").trim();
    const filePath = /\.md$/i.test(rawPath)
      ? rawPath
      : rawDir
        ? `${rawDir.replace(/[\\/]+$/, "")}/SKILL.md`
        : (rawPath ? `${rawPath.replace(/[\\/]+$/, "")}/SKILL.md` : "");
    entries.push({ name, filePath });
  }
  const body = String(text ?? "");
  if (!entries.length) return body;
  // Pi's _expandSkillCommand splits on ASCII space (text.indexOf(" ")), not
  // newline. Ending each /skill:<name> line with a space ensures pi extracts
  // only "<name>" and natively expands it into a <skill> instruction block.
  const lines = [];
  entries.forEach((entry) => {
    lines.push(`/skill:${entry.name} `);
  });
  if (entries.length > 1) {
    const extra = entries.slice(1);
    const isEn = state.language === "en";
    lines.push(isEn
      ? "Also load and strictly follow each additional skill above (pi expands the first /skill command natively): use the read tool on the skill's SKILL.md before fulfilling the request, and resolve relative references against its skill directory:"
      : "请同时使用 read 工具读取并严格遵循上述其余 skill 的 SKILL.md 指令（pi 原生直接展开首个 /skill 命令，其余 skill 按以下路径加载），将相对引用解析到对应 skill 目录后再完成用户请求：");
    for (const item of extra) {
      lines.push(`- /skill:${item.name}${item.filePath ? ` -> ${item.filePath}` : ""}`);
    }
  }
  if (body) lines.push(body);
  return lines.join("\n");
}

function buildChatPayload(conversation, text, attachments = [], extra = {}) {
  const project = projectForConversation(conversation);
  const model = state.models[state.modelIndex] || state.models[0] || {};
  const projectPath = String(project?.path || conversation?.projectPath || conversation?.cwd || "");
  const pathRefs = (attachments || [])
    .filter((a) => a && (a.kind === "folder" || a.kind === "file") && (a.path || a.name))
    .map((a) => {
      const p = String(a.path || a.name).trim();
      return /\s/.test(p) ? `@"${p}"` : `@${p}`;
    });
  const finalText = pathRefs.length ? `${pathRefs.join(" ")}\n${text}` : text;
  const payload = {
    message: finalText,
    prompt: finalText,
    conversationId: conversation?.id || "",
    projectPath,
    cwd: String(conversation?.cwd || projectPath),
    model: chatModelRef(),
    provider: model.provider || "",
    modelId: model.id || "",
    thinking: currentThinkingLevel(),
    toolPreset: state.toolPreset || "default",
    codemode: Boolean(state.codemodeEnabled),
    skills: [...state.selectedSkills],
    ...extra
  };
  if (conversation?.sessionId) payload.sessionId = conversation.sessionId;
  if (conversation?.sessionPath) payload.sessionPath = conversation.sessionPath;
  const images = attachmentImages(attachments);
  if (images.length) payload.images = images;
  return payload;
}

function appendStreamText(target, field, value) {
  if (!target || !value) return;
  const current = String(target[field] || "");
  target[field] = current + String(value);
}

function extractMessageThinking(message) {
  if (!Array.isArray(message?.content)) return "";
  return message.content
    .filter((part) => part && part.type === "thinking")
    .map((part) => part.thinking || part.text || "")
    .join("");
}

function extractMessageTools(message) {
  if (!Array.isArray(message?.content)) return [];
  return message.content
    .filter((part) => part && (part.type === "toolCall" || part.type === "tool_call"))
    .map((part, index) => ({
      id: part.id || `call_${index}`,
      ok: true,
      cmd: summarizeToolCall(part.name || part.toolName || "tool", part.arguments || part.args),
      time: "",
      output: ""
    }));
}

function mergeTurnTools(turn, incoming = []) {
  if (!turn || !incoming.length) return;
  for (const tool of incoming) {
    const match = tool.id ? turn.tools.find((item) => item.id === tool.id) : null;
    if (match) Object.assign(match, { ...tool, output: tool.output || match.output, time: tool.time || match.time });
    else turn.tools.push(tool);
  }
}

function applyAssistantMessage(turn, message, run = null) {
  if (!turn || !message || message.role !== "assistant") return;
  const finalReply = contentText(message.content);
  const finalThinking = extractMessageThinking(message);
  if (run) {
    if (finalReply) {
      run.messageText = finalReply;
      turn.reply = `${run.replyPrefix || ""}${finalReply}`;
    } else if (run.messageText) {
      turn.reply = `${run.replyPrefix || ""}${run.messageText}`;
    }
    if (finalThinking) {
      run.thinkingText = finalThinking;
      turn.thinking = `${run.thinkingPrefix || ""}${finalThinking}`;
    } else if (run.thinkingText) {
      turn.thinking = `${run.thinkingPrefix || ""}${run.thinkingText}`;
    }
    run.replyPrefix = String(turn.reply || "");
    run.messageText = "";
    run.thinkingPrefix = String(turn.thinking || "");
    run.thinkingText = "";
    run.segmentChars = 0;
  } else if (finalReply) {
    turn.reply = String(turn.reply || "") + finalReply;
  } else if (finalThinking) {
    turn.thinking = String(turn.thinking || "") + finalThinking;
  }
  mergeTurnTools(turn, extractMessageTools(message));
  applyUsageMetrics(run ? state.conversations.find((item) => item.id === run.conversationId) : activeConv(), message.usage, { streaming: true });
  if (run && message.usage && typeof message.usage === "object") {
    const usage = message.usage.usage && typeof message.usage.usage === "object" ? message.usage.usage : message.usage;
    const output = finiteNumber(usage.output, usage.outputTokens, usage.output_tokens);
    if (output != null && output > 0) {
      run.completedOutputTokens = (Number(run.completedOutputTokens) || 0) + output;
      run.partialMessageOutput = 0;
    }
    run.lastMessageEndKey = String(message.timestamp || message.id || `end_${run.completedMessageCount = (run.completedMessageCount || 0) + 1}`);
  } else if (run) {
    run.completedMessageCount = (run.completedMessageCount || 0) + 1;
    run.lastMessageEndKey = `end_${run.completedMessageCount}`;
  }
}

function modelContextWindow(provider = "", model = "") {
  const providerName = String(provider || "").trim().toLowerCase();
  const modelName = String(model || "").trim().toLowerCase();
  const models = state.models || [];
  const match = models.find((item) => {
    if (!modelName) return false;
    const id = String(item.id || "").toLowerCase();
    const qualified = item.provider ? `${String(item.provider).toLowerCase()}/${id}` : id;
    if (id !== modelName && qualified !== modelName) return false;
    return !providerName || String(item.provider || "").toLowerCase() === providerName;
  }) || models[state.modelIndex] || models[0];
  return Number(match?.contextWindow) || FALLBACK_CONTEXT_WINDOW;
}

function formatTokenSpeed(value) {
  const speed = Math.max(0, Number(value) || 0);
  return `${speed >= 100 ? Math.round(speed) : Math.round(speed * 10) / 10} token/s`;
}

function estimateOutputTokens(chars) {
  return Math.max(0, Number(chars) || 0) / 4;
}

function liveOutputTokens(run) {
  if (!run) return 0;
  const completed = Math.max(0, Number(run.completedOutputTokens) || 0);
  const partial = Math.max(0, Number(run.partialMessageOutput) || 0);
  const estimatedPartial = estimateOutputTokens(run.segmentChars);
  return completed + Math.max(partial, estimatedPartial);
}

function markResponseStart(conversation, run, now = performance.now()) {
  if (!conversation || !run || run.responseStartedAt) return false;
  run.responseStartedAt = now;
  const requestStartedAt = Number(run.requestStartedAt) || Number(run.startedAt) || now;
  run.ttftSeconds = Math.max(0, (now - requestStartedAt) / 1000);
  conversation.metrics = conversation.metrics || {};
  conversation.metrics.ttft = `${run.ttftSeconds.toFixed(1)}s`;
  return true;
}

function markFirstToken(conversation, run, now = performance.now()) {
  if (!conversation || !run) return false;
  markResponseStart(conversation, run, now);
  if (run.firstTokenAt) return false;
  run.firstTokenAt = now;
  return true;
}

function updateLiveTokenSpeed(conversation, run, now = performance.now()) {
  if (!conversation || !run?.firstTokenAt) return;
  const elapsed = Math.max(0.1, (now - run.firstTokenAt) / 1000);
  conversation.metrics = conversation.metrics || {};
  conversation.metrics.tps = formatTokenSpeed(liveOutputTokens(run) / elapsed);
}

function recordStreamDelta(conversation, run, deltaText) {
  if (!conversation || !run || !deltaText) return;
  const text = String(deltaText);
  if (!text.length) return;
  const now = performance.now();
  conversation.metrics = conversation.metrics || {};
  markFirstToken(conversation, run, now);
  run.streamChars = (Number(run.streamChars) || 0) + text.length;
  run.segmentChars = (Number(run.segmentChars) || 0) + text.length;
  updateLiveTokenSpeed(conversation, run, now);
  if (conversation.id === state.activeConvId) renderTopbar();
}

function refreshLiveMetrics() {
  const target = activeRunTarget();
  const run = target?.run || null;
  if (!target || !run?.firstTokenAt) return;
  updateLiveTokenSpeed(target.conversation, run);
  if (target.conversation.id === state.activeConvId) renderTopbar();
}

function applyUsageMetrics(conversation, rawUsage, options = {}) {
  if (!conversation || !rawUsage || typeof rawUsage !== "object") return;
  const usage = rawUsage.usage && typeof rawUsage.usage === "object" ? rawUsage.usage : rawUsage;
  const rawOutput = finiteNumber(usage.output, usage.outputTokens, usage.output_tokens);
  const output = rawOutput != null ? Math.max(0, rawOutput) : 0;
  applyContextMetrics(
    conversation,
    rawUsage,
    null,
    conversation.contextWindow || modelContextWindow(usage.provider || rawUsage.provider, usage.model || rawUsage.model)
  );
  const run = activeRuns.get(conversation.id) || null;
  if (run) {
    if (output > 0) {
      if (!options.final) run.partialMessageOutput = output;
      run.lastUsageOutput = output;
    }
    if (run.responseStartedAt && run.ttftSeconds != null) {
      conversation.metrics.ttft = `${run.ttftSeconds.toFixed(1)}s`;
    }
  }
  if (conversation.id === state.activeConvId) {
    renderTopbar();
    renderContextPopover();
  }
}

function stringifyToolValue(value) {
  if (value == null) return "";
  if (typeof value === "string") return value;
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
}

function summarizeToolCall(name, args) {
  const toolName = String(name || "tool");
  if (args == null) return toolName;
  if (typeof args === "string") return `${toolName} ${args}`.trim();
  const path = args.path || args.file || args.filePath || args.command || args.cmd;
  if (path) return `${toolName} ${String(path)}`;
  return `${toolName} ${JSON.stringify(args)}`;
}

function toolActivityLabel(tool) {
  const name = String(tool?.name || "").trim();
  const command = String(tool?.cmd || "").trim();
  if (/^(bash|shell|exec|terminal)$/i.test(name)) return name;
  return command || name || t("toolCalls");
}

function findOrCreateTool(turn, event) {
  const toolName = event.toolName || event.name || "tool";
  const args = event.args ?? event.arguments;
  const id = String(event.toolCallId || event.tool_call_id || event.id || toolName || `tool_${turn.tools.length + 1}`);
  let tool = turn.tools.find((item) => item.id === id);
  if (!tool) {
    tool = {
      id,
      name: String(toolName),
      ok: true,
      running: false,
      cmd: summarizeToolCall(toolName, args),
      time: "",
      output: ""
    };
    turn.tools.push(tool);
  } else {
    if (event.toolName || event.name) tool.name = String(toolName);
    if (args !== undefined) tool.cmd = summarizeToolCall(toolName, args);
  }
  return tool;
}

function mergeTurnFiles(turn, files) {
  if (!turn || !files?.length) return;
  if (!Array.isArray(turn.files)) turn.files = [];
  for (const file of files) {
    const index = turn.files.findIndex((item) => item.path === file.path);
    if (index >= 0) turn.files[index] = file;
    else turn.files.push(file);
  }
  if (turn.files.length) turn.turnFilesResolved = true;
}

function handleEntryAppended(event) {
  const entry = event.entry || event.data?.entry;
  if (!entry?.id) return;
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  conversation.lastEntryId = String(entry.id);
  const target = runTargetFor(conversation);
  if (!target) return;
  const run = target.run;
  const role = entry.message?.role;
  if (entry.type === "message" && role === "user") {
    const entryText = contentText(entry.message.content);
    if (!target.turn.entryId || !entryText || entryText === target.turn.user) {
      target.turn.entryId = String(entry.id);
      run.entryId = String(entry.id);
    }
  } else if (entry.type === "message" && role === "assistant" && !target.turn.assistantEntryId) {
    target.turn.assistantEntryId = String(entry.id);
  }
}

function normalizeQueueText(value) {
  return String(value || "").replace(/\s+/g, " ").trim();
}

function queueTextMatches(item, text) {
  if (!item) return false;
  const incoming = normalizeQueueText(text);
  if (!incoming) return false;
  const candidates = [item.payloadText, item.piText, item.text]
    .filter(Boolean)
    .map(normalizeQueueText)
    .filter(Boolean);
  if (candidates.some((candidate) => candidate === incoming)) return true;
  if (candidates.some((candidate) => candidate.length >= 8 && incoming.includes(candidate))) return true;
  const plain = normalizeQueueText(String(item.text || "").replace(/^\/skill:\S+\s*/gm, ""));
  return Boolean(plain && plain.length >= 8 && incoming.includes(plain));
}

function pathMentionKeys(value) {
  const paths = [];
  const add = (raw) => {
    const path = String(raw || "").trim().replace(/[\\/]+$/, "").replace(/^@/, "");
    if (path) paths.push(path);
  };
  for (const attachment of extractPathMentions(value).attachments) add(attachment.path);
  const text = String(value || "");
  for (const match of text.matchAll(/(^|[\s])@([A-Za-z0-9_.\-\u4e00-\u9fff]+)/g)) add(match[2]);
  return [...new Set(paths.map((path) => {
    const normalized = path.replace(/\\/g, "/").toLowerCase();
    return normalized.split("/").filter(Boolean).pop() || normalized;
  }))];
}

function submissionEchoMatches(item, text, hasImages = false) {
  if (!item) return false;
  if (queueTextMatches(item, text)) return true;
  const incomingKeys = pathMentionKeys(text);
  const itemKeys = pathMentionKeys([item.payloadText, item.piText, item.text].filter(Boolean).join("\n"));
  for (const attachment of item.attachments || []) {
    if (attachment?.path) {
      const normalized = String(attachment.path).replace(/\\/g, "/").toLowerCase();
      const basename = normalized.split("/").filter(Boolean).pop() || normalized;
      if (basename) {
        itemKeys.push(basename);
        if (incomingKeys.includes(basename)) return true;
      }
    }
    if (attachment?.name) {
      const basename = String(attachment.name).trim().toLowerCase();
      if (basename && incomingKeys.includes(basename)) return true;
    }
  }
  const sharedKey = incomingKeys.find((key) => itemKeys.some((candidate) => candidate === key || candidate.endsWith(`.${key}`) || key.endsWith(`.${candidate}`)));
  if (sharedKey && sharedKey.length >= 2) return true;
  const normalizedIncoming = normalizeQueueText(String(text || "").replace(/@[A-Za-z0-9_.\-\u4e00-\u9fff]+/g, " "));
  const normalizedItem = normalizeQueueText(String(item.text || "").replace(/@[A-Za-z0-9_.\-\u4e00-\u9fff]+/g, " "));
  if (normalizedIncoming && normalizedItem && (normalizedIncoming === normalizedItem || (normalizedItem.length >= 4 && normalizedIncoming.includes(normalizedItem)))) return true;
  return !normalizeQueueText(text) && hasImages && (item.attachments || []).some((attachment) => isImageAttachment(attachment));
}

function rememberDeliveredQueueItem(conversation, item) {
  if (!conversation || !item) return;
  if (!Array.isArray(conversation.deliveredQueueItems)) conversation.deliveredQueueItems = [];
  if (!conversation.deliveredQueueItems.some((entry) => entry.id === item.id)) {
    conversation.deliveredQueueItems.push({ ...item, deliveredAt: Date.now() });
  }
}

function takeDeliveredQueueItem(conversation, text, hasImages = false) {
  if (!conversation) return null;
  const now = Date.now();
  conversation.deliveredQueueItems = (conversation.deliveredQueueItems || [])
    .filter((item) => now - (item.deliveredAt || now) < 120000);
  const carriesImages = (item) => hasImages && (item?.attachments || []).some((attachment) => isImageAttachment(attachment));
  const carriesPathRefs = (item, incoming) => {
    const paths = (item?.attachments || [])
      .filter((attachment) => attachment?.kind === "file" || attachment?.kind === "folder")
      .map((attachment) => String(attachment.path || "").trim())
      .filter(Boolean);
    return paths.length > 0 && paths.every((filePath) => incoming.includes(filePath));
  };
  const index = conversation.deliveredQueueItems.findIndex((item) =>
    submissionEchoMatches(item, text, hasImages) || carriesPathRefs(item, String(text || ""))
  );
  if (index >= 0) return conversation.deliveredQueueItems.splice(index, 1)[0];
  const queueIndex = state.queue.findIndex((item) =>
    item.conversationId === conversation.id
      && (submissionEchoMatches(item, text, hasImages) || carriesPathRefs(item, String(text || "")))
  );
  if (queueIndex >= 0) return state.queue.splice(queueIndex, 1)[0];
  return null;
}

function handleUserMessageStart(conversation, message) {
  if (!conversation) return;
  const rawText = contentText(message?.content);
  const rawImages = contentImages(message?.content);
  const run = activeRuns.get(conversation.id) || null;
  if (!run) return;
  const target = runTargetFor(conversation);
  if (target && !run.userPromptSeen) {
    run.userPromptSeen = true;
    if (rawText && !isAttachmentPlaceholder(rawText) && (!target.turn.user || target.turn.user === t("imageMessage"))) {
      target.turn.user = rawText;
    }
    return;
  }
  const source = takeChatSubmissionForEcho(conversation, rawText, rawImages.length > 0)
    || takeDeliveredQueueItem(conversation, rawText, rawImages.length > 0);
  const text = String(source?.text || rawText || "").trim();
  const attachments = source?.attachments || [];
  if (!text && !attachments.length) return;
  const existingTurn = conversation.turns.find((item) =>
    (source?.submissionId && item.submissionId === source.submissionId)
    || (item.pending && (item.queuedMessage || item.steered) && submissionEchoMatches(item, rawText, rawImages.length > 0))
  );
  if (existingTurn) {
    existingTurn.entryId = String(message?.id || existingTurn.entryId || "");
    existingTurn.pending = false;
    existingTurn.queuedMessage = false;
    existingTurn.steered = false;
    existingTurn.duration = t("running");
    run.turnId = existingTurn.id;
    run.turn = existingTurn;
    run.entryId = existingTurn.entryId;
    run.userPromptSeen = true;
    renderQueue();
    if (conversation.id === state.activeConvId) scheduleStreamRender(conversation);
    return;
  }
  const previous = runTargetFor(conversation)?.turn;
  if (previous) {
    previous.pending = false;
    for (const tool of previous.tools || []) tool.running = false;
    if (!previous.duration || previous.duration === t("running")) {
      previous.duration = fmtDuration((performance.now() - (run.turnStartedAt || run.startedAt || performance.now())) / 1000);
    }
  }
  const turn = createTurnRecord(text, attachments, source?.skills || []);
  turn.pending = false;
  turn.queuedMessage = false;
  if (source?.submissionId) turn.submissionId = source.submissionId;
  turn.submissionKind = source?.kind || "";
  conversation.turns.push(turn);
  conversation.running = true;
  run.turnId = turn.id;
  run.turn = turn;
  run.userPromptSeen = true;
  run.entryId = "";
  run.replyPrefix = "";
  run.messageText = "";
  run.thinkingPrefix = "";
  run.thinkingText = "";
  run.segmentChars = 0;
  run.responseStartedAt = null;
  run.firstTokenAt = null;
  run.ttftSeconds = null;
  run.requestStartedAt = performance.now();
  run.turnStartedAt = performance.now();
  conversation.metrics = conversation.metrics || {};
  conversation.metrics.ttft = "—";
  conversation.metrics.tps = "— token/s";
  renderQueue();
  if (conversation.id === state.activeConvId) {
    setRunningUI(true);
    scheduleStreamRender(conversation);
  }
  renderSidebar();
}

function rememberChatSubmission(conversation, submission) {
  if (!conversation) return;
  if (!Array.isArray(conversation.chatSubmissionRecords)) conversation.chatSubmissionRecords = [];
  if (submission.submissionId && conversation.chatSubmissionRecords.some((entry) => entry.submissionId === submission.submissionId)) return;
  conversation.chatSubmissionRecords.push({ ...submission, createdAt: Date.now() });
  if (conversation.chatSubmissionRecords.length > 30) conversation.chatSubmissionRecords.shift();
}

function markChatSubmissionDelivered(conversation, submissionId) {
  if (!conversation || !submissionId) return;
  const record = (conversation.chatSubmissionRecords || []).find((entry) => entry.submissionId === submissionId);
  if (record) record.delivered = true;
}

function takeChatSubmissionForEcho(conversation, rawText, hasImages = false) {
  if (!conversation) return null;
  const records = conversation.chatSubmissionRecords || [];
  const index = records.findIndex((entry) => !entry.delivered && submissionEchoMatches(entry, rawText, hasImages));
  if (index < 0) return null;
  const [record] = records.splice(index, 1);
  markChatSubmissionDelivered(conversation, record.submissionId);
  return record;
}

function renderSteeredTurn(conversation, submission) {
  if (!conversation) return;
  const turn = createTurnRecord(submission.text, submission.attachments || [], submission.skills || []);
  turn.pending = true;
  turn.queuedMessage = true;
  turn.steered = true;
  turn.anchor = t("taskAnchor", {
    title: String(submission.text || (submission.attachments || [])[0]?.name || t("imageMessage")).replace(/@"[^"]+"|@[A-Za-z0-9_.\-\u4e00-\u9fff]+/g, "").replace(/^\s*·\s*/, "").trim().slice(0, 36) || (submission.attachments || [])[0]?.name || t("imageMessage")
  });
  if (submission.submissionId) turn.submissionId = submission.submissionId;
  turn.submissionKind = "steer";
  conversation.turns.push(turn);
  conversation.running = true;
  renderQueue();
  if (conversation.id === state.activeConvId) {
    scheduleStreamRender(conversation);
    const scroller = $("messagesScroll");
    if (scroller && userPinnedBottom) scroller.scrollTop = scroller.scrollHeight;
  }
  renderSidebar();
}

function handleChatSubmission(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  const kind = event.kind === "steer" || event.streamingBehavior === "steer" ? "steer" : "followUp";
  const submissionId = String(event.submissionId || "");
  const record = (conversation.chatSubmissionRecords || []).find((entry) => entry.submissionId === submissionId);
  const rawAttachments = record?.attachments || (event.images?.length
    ? event.images.map((image, index) => ({
        id: `sub_img_${submissionId || index}_${index}`,
        kind: "image",
        name: image.name || `image-${index + 1}`,
        data: image.data || image.url || "",
        mimeType: image.mimeType || "image/png"
      }))
    : []);
  if (record) {
    record.delivered = true;
    record.piText = String(event.message || "");
    return;
  }
  rememberChatSubmission(conversation, {
    submissionId,
    kind,
    text: String(event.message || ""),
    attachments: rawAttachments,
    skills: []
  });
}

function handleMessageStart(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  const message = event.message;
  if (message?.role === "user") {
    handleUserMessageStart(conversation, message);
    return;
  }
  const target = runTargetFor(conversation);
  if (!target) return;
  const { turn, run } = target;
  if (message?.role === "assistant") {
    markResponseStart(conversation, run, performance.now());
    run.messageSeq = (run.messageSeq || 0) + 1;
    run.segmentChars = 0;
    if (!run.usageByMessage) run.usageByMessage = new Map();
    run.replyPrefix = String(turn.reply || "");
    run.messageText = contentText(message.content);
    run.thinkingPrefix = String(turn.thinking || "");
    run.thinkingText = extractMessageThinking(message);
    if (run.messageText) turn.reply = `${run.replyPrefix}${run.messageText}`;
    if (run.thinkingText) turn.thinking = `${run.thinkingPrefix}${run.thinkingText}`;
    mergeTurnTools(turn, extractMessageTools(message));
    scheduleStreamRender(conversation);
  }
}

function handleMessageUpdate(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  const target = runTargetFor(conversation);
  if (!target) return;
  const { turn, run } = target;
  const update = event.assistantMessageEvent || event.update || {};
  const updateType = update.type || event.updateType || "";
  if (updateType === "text_delta" || event.type === "text_delta" || event.text_delta) {
    const delta = (typeof update.delta === "string" ? update.delta : undefined) ?? (typeof event.delta === "string" ? event.delta : undefined) ?? (typeof event.text_delta === "string" ? event.text_delta : undefined) ?? "";
    if (delta) {
      recordStreamDelta(conversation, run, delta);
      run.messageText = String(run.messageText || "") + String(delta);
      turn.reply = `${run.replyPrefix || ""}${run.messageText}`;
    }
  } else if (updateType === "thinking_delta" || event.type === "thinking_delta" || event.thinking) {
    const delta = (typeof update.delta === "string" ? update.delta : undefined) ?? (typeof event.delta === "string" ? event.delta : undefined) ?? (typeof event.thinking === "string" ? event.thinking : undefined) ?? "";
    if (delta) {
      recordStreamDelta(conversation, run, delta);
      run.thinkingText = String(run.thinkingText || "") + String(delta);
      turn.thinking = `${run.thinkingPrefix || ""}${run.thinkingText}`;
    }
  } else if (updateType === "toolcall_start") {
    const toolId = update.id || update.toolCallId || `call_${turn.tools.length + 1}`;
    const toolName = update.toolName || update.name || "tool";
    if (!turn.tools.some((item) => item.id === toolId)) {
      turn.tools.push({
        id: toolId,
        name: toolName,
        ok: true,
        running: false,
        cmd: summarizeToolCall(toolName, {}),
        time: "",
        output: ""
      });
    }
  } else if (updateType === "toolcall_end" && update.toolCall) {
    const tool = update.toolCall;
    const toolId = tool.id || `call_${turn.tools.length + 1}`;
    const match = turn.tools.find((item) => item.id === toolId);
    if (match) match.cmd = summarizeToolCall(tool.name, tool.arguments);
  }
  const usage = event.usage || update.usage;
  if (usage) applyUsageMetrics(conversation, usage, { streaming: true });
  scheduleStreamRender(conversation);
}

function handleToolStart(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  const target = runTargetFor(conversation);
  if (!target) return;
  markResponseStart(target.conversation, target.run, performance.now());
  const tool = findOrCreateTool(target.turn, event);
  tool.running = true;
  tool.ok = true;
  scheduleStreamRender(target.conversation);
}

function handleToolUpdate(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  const target = runTargetFor(conversation);
  if (!target) return;
  const tool = findOrCreateTool(target.turn, event);
  tool.running = true;
  const partial = event.partialResult ?? event.result ?? event.output;
  if (partial !== undefined) tool.output = stringifyToolValue(partial);
  scheduleStreamRender(target.conversation);
}

function refreshRightPanelForConversation(conversation) {
  if (!conversation || conversation.id !== state.activeConvId) return;
  const files = collectConvFiles(conversation);
  if (!files.some((file) => file.path === state.activeFilePath)) state.activeFilePath = files[0]?.path || null;
  if (state.reviewFiles?.conversationId === conversation.id) {
    const reviewedTurn = (conversation.turns || []).find((turn) => turn.id === state.reviewFiles.turnId);
    if (reviewedTurn && reviewedTurn.files?.length) state.reviewFiles.files = normalizeFiles(reviewedTurn.files);
    else state.reviewFiles = null;
  }
  renderRightPanel();
}

function isFileMutatingTool(event) {
  const name = String(event?.toolName || event?.name || "").toLowerCase();
  return name === "edit" || name === "write" || name === "apply_patch" || name === "multiedit" || name === "str_replace_editor";
}

function handleToolEnd(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  const target = runTargetFor(conversation);
  if (!target) return;
  const tool = findOrCreateTool(target.turn, event);
  tool.running = false;
  tool.ok = !event.isError;
  tool.time = event.durationMs != null ? fmtShortDuration(Number(event.durationMs) || 0) : tool.time;
  if (event.result !== undefined) tool.output = stringifyToolValue(event.result);
  scheduleStreamRender(target.conversation);
  if (!event.isError && isFileMutatingTool(event)) target.turn.hadMutatingTool = true;
}

function handleQueueUpdate(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  if (conversation.queueRewriteDepth > 0) return;
  if (conversation.expectedSubmissions?.length) return;
  if (conversation.chatSubmissionRecords?.some((entry) => entry.kind === "steer" && !entry.delivered)) return;
  const existing = state.queue.filter((item) => item.conversationId === conversation.id);
  const steering = Array.isArray(event.steering) ? event.steering.map((text) => String(text)) : [];
  const followUp = Array.isArray(event.followUp) ? event.followUp.map((text) => String(text)) : [];
  for (const text of steering) consumeSteeredEcho(conversation, text);
  const next = [];
  let leftovers = [];
  const reconcile = (texts, kind) => {
    const pool = existing.filter((item) => (item.kind || "followUp") === kind && (!item.submissionId || !conversation.chatSubmissionRecords?.some((entry) => entry.submissionId === item.submissionId)));
    const used = new Set();
    texts.forEach((text, index) => {
      let matchIndex = pool.findIndex((item, itemIndex) => !used.has(itemIndex) && queueTextMatches(item, text));
      if (matchIndex === -1 && index < pool.length && !used.has(index)) matchIndex = index;
      const match = matchIndex >= 0 ? pool[matchIndex] : null;
      if (matchIndex >= 0) used.add(matchIndex);
      next.push({
        id: match?.id || `q_backend_${kind}_${Date.now()}_${index}_${Math.random().toString(36).slice(2, 5)}`,
        conversationId: conversation.id,
        text: match?.text || String(text),
        payloadText: match?.payloadText || String(text),
        piText: String(text),
        attachments: match?.attachments || [],
        skills: match?.skills || [],
        kind
      });
    });
    pool.forEach((item, itemIndex) => {
      if (!used.has(itemIndex)) leftovers.push(item);
    });
  };
  reconcile(steering, "steer");
  reconcile(followUp, "followUp");
  for (const item of leftovers) rememberDeliveredQueueItem(conversation, item);
  state.queue = state.queue.filter((item) => item.conversationId !== conversation.id).concat(next);
  renderQueue();
}

function handleAgentEnd(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  const target = runTargetFor(conversation);
  if (!target) return;
  const run = target.run;
  const messages = Array.isArray(event.messages) ? event.messages : [];
  const assistantMessages = messages.filter((message) => message?.role === "assistant");
  const lastAssistant = [...messages].reverse().find((message) => message?.role === "assistant");
  if (lastAssistant && run) {
    const text = contentText(lastAssistant.content);
    const alreadyEndedCurrent = Boolean(run.lastMessageEndKey)
      && run.lastMessageEndKey === String(lastAssistant.timestamp || lastAssistant.id || run.lastMessageEndKey);
    const alreadyEndedMessage = Boolean(text)
      && !String(run.messageText || "").trim()
      && String(target.turn.reply || "").trim().endsWith(String(text).trim());
    if (text && text !== run.messageText && !alreadyEndedMessage) {
      const currentReply = String(target.turn.reply || "");
      const partial = String(run.messageText || "");
      run.replyPrefix = partial && currentReply.endsWith(partial)
        ? currentReply.slice(0, currentReply.length - partial.length)
        : currentReply;
      run.messageText = text;
      applyAssistantMessage(target.turn, lastAssistant, run);
    }
    let messagesOutput = 0;
    let hasMessageUsage = false;
    for (const item of assistantMessages) {
      const u = item.usage?.usage || item.usage;
      const out = u ? finiteNumber(u.output, u.outputTokens, u.output_tokens) : null;
      if (out != null && out > 0) {
        messagesOutput += out;
        hasMessageUsage = true;
      }
    }
    const eventUsage = event.usage?.usage || event.usage;
    const eventOutput = eventUsage ? finiteNumber(eventUsage.output, eventUsage.outputTokens, eventUsage.output_tokens) : null;
    if (hasMessageUsage) run.totalOutputTokens = messagesOutput;
    else if (eventOutput != null && eventOutput > 0) run.totalOutputTokens = eventOutput;
    run.usageEndedAt = performance.now();
  }
  if (event.usage) applyUsageMetrics(target.conversation, event.usage, { final: true });
  calibrateFinalTokenSpeed(target.conversation, run);
  scheduleStreamRender(target.conversation);
}

function calibrateFinalTokenSpeed(conversation, run) {
  if (!conversation || !run?.firstTokenAt) return;
  const completed = Number(run.completedOutputTokens) || 0;
  const inFlight = Number(run.partialMessageOutput) || 0;
  const totalOutput = finiteNumber(run.totalOutputTokens, completed + inFlight, run.lastUsageOutput);
  conversation.metrics = conversation.metrics || {};
  if (run.ttftSeconds != null) conversation.metrics.ttft = `${run.ttftSeconds.toFixed(1)}s`;
  if (totalOutput != null && totalOutput > 0) {
    const endedAt = run.usageEndedAt || performance.now();
    run.usageEndedAt = endedAt;
    const elapsed = Math.max(0.05, (endedAt - run.firstTokenAt) / 1000);
    conversation.metrics.tps = formatTokenSpeed(totalOutput / elapsed);
    run.usageOutputTotal = totalOutput;
    run.tpsFinalized = true;
  }
}

function resolveEventConversation(event = {}) {
  const conversationId = String(event.conversationId || event.conversation_id || "").trim();
  const sessionId = String(event.sessionId || event.session_id || "").trim();
  const sessionPath = String(event.sessionPath || event.session_path || "").trim();
  if (conversationId) {
    const byConv = state.conversations.find((conversation) =>
      conversation.id === conversationId || conversation.clientConvId === conversationId
    );
    if (byConv) return byConv;
  }
  if (sessionId) {
    const byId = state.conversations.find((conversation) =>
      conversation.sessionId === sessionId || conversation.id === sessionId
    );
    if (byId) return byId;
  }
  if (sessionPath) {
    const byPath = state.conversations.find((conversation) =>
      conversation.sessionPath && sameLocalPath(conversation.sessionPath, sessionPath)
    );
    if (byPath) return byPath;
  }
  // Never fall back to the active conversation when the event carries a
  // specific identifier that does not match any known conversation.
  if (conversationId || sessionId || sessionPath) return null;
  if (activeRuns.size === 1) {
    const [onlyId] = activeRuns.keys();
    return state.conversations.find((conversation) => conversation.id === onlyId) || null;
  }
  return null;
}

function handleUsageEvent(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  applyUsageMetrics(conversation, event);
}

function handleWorkspaceDiff(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  if (event.status === "unavailable") return;
  const rawFiles = Array.isArray(event.files)
    ? event.files
    : Array.isArray(event.changedFiles)
      ? (typeof event.changedFiles === "number" ? null : event.changedFiles)
      : null;
  if (!rawFiles) return;
  const rootDir = String(event.repoRoot || event.cwd || "");
  if (rootDir) conversation.repoRoot = rootDir;
  if (event.cwd) conversation.cwd = String(event.cwd);
  const files = normalizeFiles(rawFiles);
  for (const file of files) file.absPath = absoluteFilePath(file.path, conversation, rootDir);
  conversation.diffRevision = Date.now();
  conversation.lastWorkspaceFiles = rawFiles;
  conversation.lastWorkspaceRoot = rootDir;
  // Only refresh workspace-level files here; turn.files is computed from
  // baseline-vs-after snapshots so unchanged workspace diffs never leak into a turn.
  conversation.workspaceFiles = files;
  if (conversation.id === state.activeConvId && state.rightTab !== "review") {
    const visibleFiles = collectConvFiles(conversation);
    if (!visibleFiles.some((file) => file.path === state.activeFilePath)) state.activeFilePath = visibleFiles[0]?.path || null;
    renderRightPanel();
  }
}

function normalizeDiffPathKey(path) {
  let key = String(path || "").trim().replace(/\\/g, "/").replace(/\/+$/, "");
  while (key.startsWith("./")) key = key.slice(2);
  if (/^[a-z]:\//i.test(key)) key = key.toLowerCase();
  return key;
}

function fileDiffSignature(file, rootDir = "") {
  const normalized = normalizeFile(file);
  if (!normalized) return "";
  const stats = parseDiffStats(normalized.diff);
  const additions = normalized.diff ? stats.additions : (Number(normalized.additions) || 0);
  const deletions = normalized.diff ? stats.deletions : (Number(normalized.deletions) || 0);
  return `${Number(additions) || 0}\u0001${Number(deletions) || 0}\u0001${String(normalized.diff || "").replace(/\r\n/g, "\n")}`;
}

function snapshotDiffMap(rawFiles, rootDir = "") {
  const map = new Map();
  if (!Array.isArray(rawFiles)) return map;
  for (const raw of rawFiles) {
    const normalized = normalizeFile(raw);
    if (!normalized || !normalized.path) continue;
    const key = normalizeDiffPathKey(normalized.path);
    if (!key) continue;
    const item = {
      ...normalized,
      additions: normalized.diff ? parseDiffStats(normalized.diff).additions : (Number(normalized.additions) || 0),
      deletions: normalized.diff ? parseDiffStats(normalized.diff).deletions : (Number(normalized.deletions) || 0),
      absPath: normalized.absPath || absoluteFilePath(normalized.path, activeConv(), rootDir),
      signature: fileDiffSignature(normalized, rootDir)
    };
    map.set(key, item);
  }
  return map;
}

async function resolveWorkspaceCwd(conversation) {
  const fromConv = String(conversation?.cwd || projectForConversation(conversation)?.path || conversation?.projectPath || "").trim();
  if (fromConv) return fromConv;
  if (!state.backendOnline) return "";
  try {
    const status = await API.request("/api/chat/status", { timeout: 4000 });
    return String(status?.cwd || status?.data?.cwd || "").trim();
  } catch {
    return "";
  }
}

async function requestWorkspaceDiffSnapshot(cwd) {
  if (!state.backendOnline || !cwd) return null;
  try {
    const response = await API.request(`/api/workspace/diff?cwd=${encodeURIComponent(cwd)}`, {
      method: "GET",
      timeout: 15000
    });
    if (response && typeof response === "object" && response.error && !response.repoRoot) return null;
    const extracted = extractDiffFilesPayload(response);
    if (!extracted) return null;
    const rootDir = extracted.repoRoot || cwd;
    return { cwd, rootDir, map: snapshotDiffMap(extracted.files, rootDir) };
  } catch {
    return null;
  }
}

function computeTurnDiffFiles(conversation, turn, before, after) {
  if (!before || !after) return null;
  if (before.unavailable || after.unavailable) return null;
  if (before.cwd && after.cwd && !sameLocalPath(before.cwd, after.cwd)) return null;
  const changed = [];
  for (const [key, afterFile] of after.map.entries()) {
    const beforeFile = before.map.get(key);
    if (!beforeFile || beforeFile.signature !== afterFile.signature) {
      changed.push(afterFile);
    }
  }
  const rootDir = after.rootDir || conversation?.repoRoot || "";
  for (const file of changed) {
    file.absPath = absoluteFilePath(file.path, conversation, rootDir);
  }
  return changed;
}

async function captureTurnDiffBaseline(conversation) {
  if (!state.backendOnline || !conversation) return null;
  const cwd = await resolveWorkspaceCwd(conversation);
  if (!cwd) return null;
  const snapshot = await requestWorkspaceDiffSnapshot(cwd);
  return snapshot || { cwd, rootDir: "", map: new Map(), unavailable: true };
}

function refreshReviewForTurn(conversation, turn) {
  if (state.reviewFiles?.conversationId !== conversation.id || state.reviewFiles.turnId !== turn.id) return;
  state.reviewFiles.files = normalizeFiles(turn.files || []);
  if (!state.reviewFiles.files.length) {
    state.reviewFiles = null;
    if (state.rightTab === "review") state.rightTab = "files";
  }
}

async function fetchTurnWorkspaceDiff(conversation, turn, baseline = turn?.diffBaseline || null) {
  if (!conversation || !turn) return;
  if (turn.turnFilesResolved) return;
  const seq = (turn.diffRequestSeq || 0) + 1;
  turn.diffRequestSeq = seq;
  turn.diffSettledPending = true;
  turn.diffBaseline = baseline || null;
  turn.files = [];
  if (!state.backendOnline) {
    turn.diffSettledPending = false;
    turn.turnFilesResolved = true;
    if (conversation.id === state.activeConvId) renderMessages();
    return;
  }
  const cwd = baseline?.cwd || await resolveWorkspaceCwd(conversation);
  let after = cwd ? await requestWorkspaceDiffSnapshot(cwd) : null;
  if (turn.diffRequestSeq !== seq) return;

  if (!after) {
    // Short retry for git lock contention right after agent_settled.
    await delay(350);
    if (turn.diffRequestSeq !== seq) return;
    after = cwd ? await requestWorkspaceDiffSnapshot(cwd) : null;
  }
  if (turn.diffRequestSeq !== seq) return;

  const diffFiles = computeTurnDiffFiles(conversation, turn, baseline, after) || [];
  turn.diffSettledPending = false;
  turn.diffAppliedAt = Date.now();
  applyTurnDiffFiles(conversation, turn, diffFiles, after?.rootDir || baseline?.rootDir || cwd);
}

function applyTurnDiffFiles(conversation, turn, files, rootDir = "") {
  const normalized = normalizeFiles(files || []);
  turn.files = normalized;
  turn.turnFilesResolved = true;
  turn.diffAppliedAt = Date.now();
  if (rootDir) conversation.repoRoot = rootDir;
  const merged = new Map();
  for (const item of [...(conversation.files || []), ...collectConvFiles(conversation), ...normalized]) {
    merged.set(item.path, item);
  }
  conversation.files = Array.from(merged.values());
  refreshReviewForTurn(conversation, turn);
  if (conversation.id === state.activeConvId) {
    renderMessages();
    if (state.rightTab !== "review") refreshRightPanelForConversation(conversation);
    else renderRightPanel();
    renderSidebar();
  }
  return normalized.length > 0;
}

function extractDiffFilesPayload(payload) {
  if (Array.isArray(payload)) return { files: payload, repoRoot: "" };
  if (!payload || typeof payload !== "object") return null;
  const nested = payload.data && typeof payload.data === "object" ? payload.data : null;
  const diff = payload.diff && typeof payload.diff === "object" ? payload.diff : null;
  const files = (Array.isArray(payload.files) ? payload.files : null)
    || (Array.isArray(payload.changedFiles) ? payload.changedFiles : null)
    || (nested && Array.isArray(nested.files) ? nested.files : null)
    || (diff && Array.isArray(diff.files) ? diff.files : null)
    || null;
  if (!Array.isArray(files)) return null;
  return {
    files,
    repoRoot: String(payload.repoRoot || nested?.repoRoot || diff?.repoRoot || "")
  };
}

function applyConversationTitle(conversation, title) {
  const next = String(title || "").trim();
  if (!conversation || !next) return false;
  conversation.title = next;
  conversation.titleProvisional = false;
  renderSidebar();
  renderTopbar();
  return true;
}

function fallbackSummaryTitle(firstTurn) {
  const clean = (value) => String(value || "")
    .replace(/```[\s\S]*?```/g, " ")
    .replace(/[#*`>_~[\]()]/g, " ")
    .replace(/\s+/g, " ")
    .trim();
  const user = clean(firstTurn?.user);
  const reply = clean(firstTurn?.reply);
  const attachmentName = messageAttachments(firstTurn)[0]?.name || "";
  const meaningfulUser = user && !/^[0-9\s.,，。!！?？]+$/.test(user) ? user : "";
  const source = meaningfulUser || attachmentName || reply || user || t("newChat");
  return source.length > 28 ? `${source.slice(0, 28)}…` : source;
}

async function requestSessionSummary(conversation, options = {}) {
  const final = Boolean(options.final);
  if (!conversation) return;
  if (conversation.titleSummarizing) {
    if (final) conversation.titleFinalPending = true;
    return;
  }
  if (!final && conversation.titleSummarized) return;
  if (final && conversation.titleFinalized) return;
  conversation.titleSummarizing = true;
  const first = conversation.turns[0];
  if (!first) {
    conversation.titleSummarizing = false;
    return;
  }
  const sid = String(conversation.sessionId || "").trim();
  if (!sid || sid.startsWith("c_")) {
    // Never borrow the globally active pi session: it may belong to another
    // conversation and would write a title onto the wrong session.
    conversation.titlePending = true;
    if (final) conversation.titleFinalPending = true;
    conversation.titleSummarizing = false;
    return;
  }
  const body = {
    sessionId: sid,
    sessionPath: conversation.sessionPath || "",
    id: sid,
    user: String(first.user || ""),
    reply: String(first.reply || "")
  };
  try {
    const response = await API.request("/api/sessions/summarize", {
      method: "POST",
      timeout: 15000,
      body
    });
    const title = response?.response?.title
      || response?.title
      || response?.data?.response?.title
      || response?.data?.title;
    if (title) {
      applyConversationTitle(conversation, title);
      conversation.titleSummarized = true;
      conversation.titleFallbackDone = true;
      if (final) conversation.titleFinalized = true;
      if (conversation.titleFinalPending && !conversation.titleFinalized) {
        conversation.titleFinalPending = false;
        setTimeout(() => void requestSessionSummary(conversation, { final: true }), 0);
      }
      return;
    }
  } catch {
    // Fall through to the immediate local title so every first turn gets a title.
  } finally {
    conversation.titleSummarizing = false;
  }
  if (!conversation.titleChangedManually && (!conversation.titleSummarized || final)) {
    applyConversationTitle(conversation, fallbackSummaryTitle(first));
    conversation.titleSummarized = true;
    conversation.titleFallbackDone = true;
    if (state.backendOnline && conversation.sessionId) {
      API.request("/api/sessions/action", {
        method: "POST",
        timeout: 5000,
        body: { action: "rename", sessionId: conversation.sessionId, title: conversation.title }
      }).catch(() => {});
    }
  }
  if (final) conversation.titleFinalized = true;
  if (conversation.titleFinalPending && !conversation.titleFinalized) {
    conversation.titleFinalPending = false;
    setTimeout(() => void requestSessionSummary(conversation, { final: true }), 0);
  }
}

const RUN_SCOPED_EVENTS = new Set([
  "agent_start",
  "message_start",
  "message_update",
  "text_delta",
  "thinking_delta",
  "message_end",
  "usage",
  "entry_appended",
  "tool_execution_start",
  "tool_execution_update",
  "tool_execution_end",
  "agent_end",
  "agent_settled",
  "queue_update",
  "chat_submission",
  "input"
]);

function eventTargetsActiveRun(event) {
  if (event?.type === "queue_update") return true;
  const conversation = resolveEventConversation(event);
  if (!conversation) return false;
  return activeRuns.has(conversation.id) || Boolean(conversation.running);
}

function settleBackgroundConversation(event) {
  const conversation = resolveEventConversation(event);
  if (!conversation) return;
  activeRuns.delete(conversation.id);
  conversation.running = false;
  conversation.cancelled = Boolean(event.aborted);
  const last = conversation.turns?.[conversation.turns.length - 1];
  if (last?.pending) {
    last.pending = false;
    last.turnFilesResolved = true;
    last.duration = "—";
    if (event.aborted && !String(last.reply || "").trim()) last.reply = t("interrupted");
  }
  conversation.unread = true;
  renderSidebar();
}

function handleChatEvent(event) {
  if (!event || typeof event !== "object") return;
  if (event.type === "chat_submission") {
    handleChatSubmission(event);
    return;
  }
  if (RUN_SCOPED_EVENTS.has(event.type) && !eventTargetsActiveRun(event)) {
    if (event.type === "agent_settled") settleBackgroundConversation(event);
    return;
  }
  switch (event.type) {
    case "bridge_ready":
      syncBridgeStatus(event.status || {}, true);
      break;
    case "bridge_status":
      if (event.status === "sessions_updated") {
        scheduleSessionsRefresh();
        break;
      }
      if (event.status === "title_updated" && event.sessionId && event.title) {
        const conv = state.conversations.find((c) => !c.titleChangedManually && (c.id === event.sessionId || c.sessionId === event.sessionId));
        if (conv && applyConversationTitle(conv, event.title)) {
          conv.titleSummarized = true;
          conv.titleFallbackDone = true;
        }
        break;
      }
      syncBridgeStatus(event);
      if (event.status === "exited") {
        const conversation = resolveEventConversation(event);
        const runTarget = runTargetFor(conversation);
        if (runTarget) {
          const target = runTarget;
          if (target) finalizeActiveRun(target.conversation, target.turn, { error: event.error || "pi session exited" });
        } else if (conversation) {
          settleBackgroundConversation(event);
        }
      }
      break;
    case "agent_start":
      {
        const conversation = resolveEventConversation(event);
        const target = runTargetFor(conversation);
        if (target) {
          target.run.started = true;
          target.conversation.running = true;
          if (target.conversation.id === state.activeConvId) setRunningUI(true);
        }
      }
      break;
    case "message_start":
      handleMessageStart(event);
      break;
    case "message_update":
      handleMessageUpdate(event);
      break;
    case "text_delta":
    case "thinking_delta":
      handleMessageUpdate({ ...event, assistantMessageEvent: { type: event.type, delta: event.delta ?? event.text ?? "" } });
      break;
    case "message_end":
      if (event.message?.role === "assistant") {
        const conversation = resolveEventConversation(event);
        const target = runTargetFor(conversation);
        if (target) {
          applyAssistantMessage(target.turn, event.message, target.run);
          scheduleStreamRender(target.conversation);
        }
      }
      break;
    case "usage":
      handleUsageEvent(event);
      break;
    case "workspace_diff":
      handleWorkspaceDiff(event);
      break;
    case "entry_appended":
      handleEntryAppended(event);
      break;
    case "tool_execution_start":
      handleToolStart(event);
      break;
    case "tool_execution_update":
      handleToolUpdate(event);
      break;
    case "tool_execution_end":
      handleToolEnd(event);
      break;
    case "agent_end":
      handleAgentEnd(event);
      break;
    case "agent_settled":
      {
        const conversation = resolveEventConversation(event);
        if (!conversation) break;
        let settledTurn = null;
        const run = activeRuns.get(conversation.id) || null;
        const runBaseline = run?.diffBaseline || null;
        const runBaselineReady = run?.baselineReady || null;
        if (run) {
          const target = runTargetFor(conversation);
          if (target) {
            settledTurn = target.turn;
            if (!event.aborted && state.backendOnline) settledTurn.diffSettledPending = true;
            finalizeActiveRun(target.conversation, target.turn, { aborted: Boolean(event.aborted) });
            if (!event.aborted && state.backendOnline) {
              void (async () => {
                if (runBaselineReady) await runBaselineReady;
                settledTurn.diffSettledPending = false;
                if (!settledTurn.turnFilesResolved) {
                  const baseline = runBaseline || (await runBaselineReady) || conversation.diffBaseline || null;
                  await fetchTurnWorkspaceDiff(conversation, settledTurn, baseline);
                } else if (conversation.id === state.activeConvId) {
                  renderMessages();
                }
              })();
            } else {
              settledTurn.turnFilesResolved = true;
            }
          }
        }
        if (state.backendOnline) {
          settledTurn = settledTurn || conversation.turns?.[conversation.turns.length - 1] || null;
          if (!run) conversation.running = false;
          if (settledTurn && !settledTurn.turnFilesResolved && !turnIsSettling(conversation, settledTurn)) {
            if (event.aborted || conversation.cancelled) settledTurn.turnFilesResolved = true;
            else void fetchTurnWorkspaceDiff(conversation, settledTurn, conversation.diffBaseline || null);
          }
          if (settledTurn === conversation.turns[0] && !conversation.titleChangedManually && !conversation.titleFinalized) {
            void requestSessionSummary(conversation, { final: true });
          }
        }
      }
      break;
    case "queue_update":
      handleQueueUpdate(event);
      break;
    case "chat_submission":
      handleChatSubmission(event);
      break;
    case "input":
      {
        const conversation = resolveEventConversation(event);
        const target = runTargetFor(conversation);
        if (target && !target.run.started) target.run.started = true;
      }
      break;
    case "extension_ui_request":
      handleExtensionUIRequest(event);
      break;
    case "extension_error":
      showToast(String(event.error || "Extension error"), "danger", 2400);
      break;
    default:
      break;
  }
}

function finalizeActiveRun(conversation, turn, options = {}) {
  if (!conversation) return;
  const run = activeRuns.get(conversation.id) || null;
  conversation.metrics = conversation.metrics || {};
  if (run?.firstTokenAt) {
    calibrateFinalTokenSpeed(conversation, run);
  }
  if (options.usage && typeof options.usage === "object" && run) {
    const u = options.usage.usage || options.usage;
    const out = finiteNumber(u.output, u.outputTokens, u.output_tokens);
    if (out != null && out > 0) run.totalOutputTokens = out;
    calibrateFinalTokenSpeed(conversation, run);
  }
  conversation.running = false;
  conversation.pending = false;
  if (turn) {
    turn.pending = false;
    for (const tool of turn.tools || []) tool.running = false;
    if (options.aborted && !String(turn.reply || "").trim()) turn.reply = t("interrupted");
    if (options.error && !String(turn.reply || "").trim()) turn.reply = `> ${options.error}`;
    if (run) turn.duration = fmtDuration((performance.now() - (run.turnStartedAt || run.startedAt)) / 1000);
  }
  if (run && run.conversationId === conversation.id) activeRuns.delete(conversation.id);
  if (conversation.id === state.activeConvId) {
    setRunningUI(false);
    renderMessages();
    renderTopbar();
    const scroller = $("messagesScroll");
    if (scroller) scroller.scrollTop = scroller.scrollHeight;
  } else {
    conversation.unread = true;
  }
  renderSidebar();
  renderRightPanel();
  if (!state.backendOnline) drainQueue(conversation);
}

function openExtensionDialog(request = {}) {
  return new Promise((resolve) => {
    const method = String(request.method || request.kind || "confirm");
    const options = Array.isArray(request.options) ? request.options.map(String) : [];
    const hasText = method === "input" || method === "editor";
    const isEditor = method === "editor";
    const overlay = document.createElement("div");
    overlay.className = "dialog-overlay";
    overlay.tabIndex = -1;
    overlay.innerHTML = `
      <div class="dialog-card extension-ui-card" role="dialog" aria-modal="true">
        <div class="dialog-head">${escapeHtml(request.title || t("confirm"))}</div>
        <div class="dialog-body">
          ${request.message ? `<div class="extension-ui-message">${escapeHtml(request.message)}</div>` : ""}
          ${method === "select" ? `<div class="extension-ui-options">${options.map((option) => `<button class="extension-ui-option" type="button" data-extension-option="${escapeAttr(option)}">${escapeHtml(option)}</button>`).join("")}</div>` : ""}
          ${hasText ? (isEditor
            ? `<textarea id="extensionUiInput" class="extension-ui-input" placeholder="${escapeAttr(request.placeholder || "")}">${escapeHtml(request.prefill || request.value || "")}</textarea>`
            : `<input id="extensionUiInput" class="extension-ui-input" value="${escapeAttr(request.value || request.prefill || "")}" placeholder="${escapeAttr(request.placeholder || "")}" />`) : ""}
        </div>
        <div class="dialog-actions">
          <button class="secondary-btn" type="button" data-extension-cancel>${t("cancel")}</button>
          ${method === "select" ? "" : `<button class="primary-btn" type="button" data-extension-ok>${t("confirm")}</button>`}
        </div>
      </div>`;
    document.body.appendChild(overlay);
    const input = overlay.querySelector("#extensionUiInput");
    const finish = (response) => {
      overlay.remove();
      resolve(response);
    };
    overlay.querySelector("[data-extension-cancel]").onclick = () => finish({ cancelled: true });
    overlay.querySelector("[data-extension-ok]")?.addEventListener("click", () => {
      if (method === "confirm") finish({ confirmed: true });
      else finish({ value: input?.value ?? "" });
    });
    overlay.querySelectorAll("[data-extension-option]").forEach((button) => {
      button.onclick = () => finish({ value: button.dataset.extensionOption });
    });
    overlay.addEventListener("click", (event) => {
      if (event.target === overlay) finish({ cancelled: true });
    });
    overlay.addEventListener("keydown", (event) => {
      if (event.isComposing || event.keyCode === 229) return;
      if (event.key === "Escape") {
        event.preventDefault();
        finish({ cancelled: true });
      } else if (event.key === "Enter" && !isEditor) {
        event.preventDefault();
        overlay.querySelector("[data-extension-ok]")?.click();
      }
    });
    setTimeout(() => (input || overlay.querySelector(".extension-ui-option") || overlay.querySelector("[data-extension-ok]") || overlay).focus(), 0);
  });
}

async function replyExtensionUI(id, response, target = null) {
  const conversation = target || activeRunTarget()?.conversation || activeConv();
  await API.request("/api/chat/ui/reply", {
    method: "POST",
    timeout: 15000,
    body: {
      id,
      ...response,
      conversationId: target?.conversationId || conversation?.id || "",
      sessionId: target?.sessionId || conversation?.sessionId || "",
      sessionPath: target?.sessionPath || conversation?.sessionPath || ""
    }
  });
}

function handleExtensionUIRequest(rawEvent) {
  const request = rawEvent.ui_request && typeof rawEvent.ui_request === "object"
    ? {
        ...rawEvent.ui_request,
        method: rawEvent.ui_request.method || rawEvent.ui_request.kind
      }
    : rawEvent;
  const id = String(request.id || rawEvent.id || "");
  const method = String(request.method || request.kind || "");
  if (!id || !method || handledExtensionRequests.has(id)) return;
  handledExtensionRequests.add(id);

  if (method === "notify") {
    const kind = String(request.notifyType || "info");
    showToast(request.message || "", kind === "error" ? "danger" : "info", 2600);
    return;
  }
  if (method === "setStatus") {
    state.extensionStatuses = state.extensionStatuses || {};
    if (request.statusText == null) delete state.extensionStatuses[request.statusKey];
    else state.extensionStatuses[request.statusKey] = String(request.statusText);
    return;
  }
  if (method === "setWidget") {
    state.extensionWidgets = state.extensionWidgets || {};
    if (request.widgetLines == null) delete state.extensionWidgets[request.widgetKey];
    else state.extensionWidgets[request.widgetKey] = Array.isArray(request.widgetLines) ? request.widgetLines : [];
    return;
  }
  if (method === "setTitle") {
    if (request.title) document.title = String(request.title);
    return;
  }
  if (method === "set_editor_text") {
    const input = $("composerInput");
    if (input) {
      input.value = String(request.text || "");
      input.dispatchEvent(new Event("input", { bubbles: true }));
    }
    return;
  }
  if (!["select", "confirm", "input", "editor"].includes(method)) return;

  const eventConversation = resolveEventConversation(rawEvent);
  const replyTarget = {
    conversationId: String(rawEvent.conversationId || eventConversation?.id || ""),
    sessionId: String(rawEvent.sessionId || eventConversation?.sessionId || ""),
    sessionPath: String(rawEvent.sessionPath || eventConversation?.sessionPath || "")
  };
  extensionUIChain = extensionUIChain.then(async () => {
    const response = await openExtensionDialog({ ...request, method });
    try {
      await replyExtensionUI(id, response, replyTarget);
    } catch (error) {
      handledExtensionRequests.delete(id);
      showToast(t("extensionUiReplyFailed", { message: error?.message || String(error) }), "danger", 2400);
    }
  }).catch((error) => {
    handledExtensionRequests.delete(id);
    showToast(t("extensionUiReplyFailed", { message: error?.message || String(error) }), "danger", 2400);
  });
}

function turnIsSettling(conversation, turn) {
  return Boolean(turn?.diffSettledPending);
}

function createTurnRecord(text, attachments = [], skills = []) {
  const attachmentList = normalizeAttachments(attachments);
  const images = attachmentList
    .filter((attachment) => attachment.kind === "image")
    .map((attachment) => ({ url: attachmentDataUrl(attachment), name: attachment.name }))
    .filter((image) => image.url);
  const anchorTitle = String(text || attachmentList[0]?.name || t("imageMessage")).slice(0, 36);
  return {
    id: `t_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    entryId: "",
    assistantEntryId: "",
    anchor: t("taskAnchor", { title: anchorTitle }),
    duration: t("running"),
    user: text,
    skills: [...new Set((skills || []).map((skill) => String(skill || "").trim()).filter(Boolean))],
    thinking: "",
    tools: [],
    reply: "",
    files: [],
    turnFilesResolved: !state.backendOnline,
    attachments: attachmentList,
    images,
    pending: true
  };
}

function dispatchTurn(conversation, text, attachments = [], skills = [], preBaseline = undefined) {
  const startedAt = performance.now();
  const turn = createTurnRecord(text, attachments, skills);
  conversation.runToken = (conversation.runToken || 0) + 1;
  turn.runToken = conversation.runToken;
  conversation.turns.push(turn);
  if (conversation.turns.length === 1 && (!conversation.title || conversation.title === t("newChat"))) {
    const provisional = fallbackSummaryTitle(turn);
    if (provisional) {
      conversation.title = provisional;
      conversation.titleProvisional = true;
    }
  }
  conversation.running = true;
  conversation.cancelled = false;
  conversation.metrics = conversation.metrics || {};
  conversation.metrics.ttft = "—";
  conversation.metrics.tps = "— token/s";
  const token = turn.runToken;
  if (conversation.id === state.activeConvId) {
    setRunningUI(true);
    renderMessages();
    $("messagesScroll").scrollTop = $("messagesScroll").scrollHeight;
  }
  renderSidebar();
  renderTopbar();
  void requestChatReply(conversation, turn, text, attachments, token, startedAt, preBaseline);
}

function applyLocalReply(conversation, turn, text, startedAt, skills = []) {
  turn.thinking = `Skills: ${(skills || []).join(", ") || "—"} · ${t("authModeTitle")}: ${authModeLabels()[state.authModeIndex] || ""}`;
  turn.tools = [
    { ok: true, cmd: "pi --mode rpc (local preview)", time: "0.8s", output: "" }
  ];
  turn.reply = t("localReply", { text });
  turn.files = [];
  turn.turnFilesResolved = true;
  turn.duration = fmtDuration((performance.now() - startedAt) / 1000);
  turn.pending = false;
  conversation.metrics = conversation.metrics || {};
  conversation.metrics.ttft = "0.9s";
  conversation.metrics.tps = "182 token/s";
  conversation.metrics.totalTok = fmtTok((parseInt(String(conversation.metrics.totalTok || "0").replace(/[^\d]/g, ""), 10) || 0) + 640);
}

async function requestChatReply(conversation, turn, text, attachments, token, startedAt = performance.now(), preBaseline = undefined) {
  if (!state.backendOnline) {
    await delay(700);
    if (conversation.runToken !== token) return;
    applyLocalReply(conversation, turn, text, startedAt, turn.skills || []);
    finalizeActiveRun(conversation, turn);
    return;
  }

  const run = {
    conversationId: conversation.id,
    turnId: turn.id,
    startedAt,
    turnStartedAt: startedAt,
    entryId: turn.entryId || "",
    userPromptSeen: false,
    replyPrefix: String(turn.reply || ""),
    messageText: "",
    thinkingPrefix: String(turn.thinking || ""),
    thinkingText: "",
    requestStartedAt: null,
    responseStartedAt: null,
    firstTokenAt: null,
    streamChars: 0,
    segmentChars: 0,
    ttftSeconds: null,
    completedOutputTokens: 0,
    partialMessageOutput: 0,
    started: false
  };
  activeRuns.set(conversation.id, run);
  const runRef = run;
  runRef.baselineReady = (async () => {
    let baseline = preBaseline !== undefined
      ? preBaseline
      : await captureTurnDiffBaseline(conversation);
    if (baseline && typeof baseline.then === "function") baseline = await baseline;
    if (runRef === activeRuns.get(conversation.id)) runRef.diffBaseline = baseline;
    if (turn.diffBaseline === undefined || turn.diffBaseline === null) turn.diffBaseline = baseline;
    conversation.diffBaseline = baseline;
    return baseline;
  })();

  const ready = await ensureChatStream();
  if (runRef !== activeRuns.get(conversation.id) || conversation.runToken !== token) return;
  if (!ready) {
    const message = t("streamUnavailable");
    if (runRef === activeRuns.get(conversation.id)) activeRuns.delete(conversation.id);
    turn.pending = false;
    turn.reply = `> ${message}`;
    turn.duration = fmtDuration((performance.now() - startedAt) / 1000);
    turn.turnFilesResolved = true;
    conversation.running = false;
    if (conversation.id === state.activeConvId) setRunningUI(false);
    renderAll();
    showToast(message, "danger", 2200);
    return;
  }
  // The baseline snapshot must describe the workspace before pi starts the turn.
  await runRef.baselineReady;
  if (runRef !== activeRuns.get(conversation.id) || conversation.runToken !== token) return;

  try {
    const skills = Array.isArray(turn.skills) ? turn.skills : [];
    const bodyText = withSkillCommands(text, skills);
    runRef.requestStartedAt = performance.now();
    const response = await API.request("/api/chat/send", {
      method: "POST",
      timeout: 30000,
      body: buildChatPayload(conversation, bodyText, attachments, { skills })
    });
    if (runRef !== activeRuns.get(conversation.id)) return;
    if (conversation.runToken !== token) return;
    syncConversationSession(conversation, response);
    const currentRun = activeRuns.get(conversation.id) || runRef;
    if (currentRun) {
      if (response?.sessionId) currentRun.sessionId = response.sessionId;
      if (response?.sessionPath) currentRun.sessionPath = response.sessionPath;
    }
    if (response?.disposition === "handled") {
      setTimeout(async () => {
        if (runRef === activeRuns.get(conversation.id) && !runRef.started) {
          finalizeActiveRun(conversation, turn);
          await runRef.baselineReady;
          applyTurnDiffFiles(conversation, turn, [], runRef.diffBaseline?.rootDir || "");
        }
      }, 400);
    }
  } catch (error) {
    if (conversation.runToken !== token) return;
    const message = t("sendFailed", { message: error?.message || String(error) });
    const currentRun = activeRuns.get(conversation.id);
    if (currentRun && currentRun.turnId === turn.id) activeRuns.delete(conversation.id);
    turn.pending = false;
    turn.reply = `> ${message}`;
    turn.duration = fmtDuration((performance.now() - startedAt) / 1000);
    turn.turnFilesResolved = true;
    conversation.running = false;
    if (conversation.id === state.activeConvId) setRunningUI(false);
    renderAll();
    showToast(message, "danger", 2600);
  }
}

function drainQueue(conversation) {
  if (state.backendOnline) return;
  setTimeout(() => {
    if (conversation.running) return;
    const index = state.queue.findIndex((item) => item.conversationId === conversation.id);
    if (index === -1) return;
    const [item] = state.queue.splice(index, 1);
    renderQueue();
    dispatchTurn(conversation, item.text, item.attachments || [], item.skills || []);
  }, 260);
}

async function captureAndStoreQueuedBaseline(conversation) {
  if (!conversation || !state.backendOnline) return null;
  const cwd = await resolveWorkspaceCwd(conversation);
  const snapshot = cwd ? await requestWorkspaceDiffSnapshot(cwd) : null;
  conversation.queuedDiffBaseline = snapshot || conversation.diffBaseline || null;
  return conversation.queuedDiffBaseline;
}

async function sendSteer(conversation, text, attachments = [], skills = []) {
  const ready = await ensureChatStream();
  if (!ready) throw new Error(t("streamUnavailable"));
  const submissionId = `sub_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;
  const submission = {
    submissionId,
    kind: "steer",
    text,
    payloadText: withSkillCommands(text, skills),
    attachments,
    skills: [...(skills || [])]
  };
  rememberChatSubmission(conversation, submission);
  renderSteeredTurn(conversation, submission);
  try {
    const response = await API.request("/api/chat/send", {
      method: "POST",
      timeout: 30000,
      body: buildChatPayload(conversation, withSkillCommands(text, skills), attachments, {
        streamingBehavior: "steer",
        submissionId,
        skills: [...(skills || [])]
      })
    });
    syncConversationSession(conversation, response);
    return response;
  } catch (error) {
    conversation.chatSubmissionRecords = (conversation.chatSubmissionRecords || []).filter((entry) => entry.submissionId !== submissionId);
    conversation.turns = conversation.turns.filter((turn) => turn.submissionId !== submissionId);
    renderQueue();
    if (conversation.id === state.activeConvId) scheduleStreamRender(conversation);
    throw error;
  }
}

async function queueFollowUp(conversation, text, attachments = [], skills = []) {
  const item = {
    id: `q_${Date.now()}_${Math.random().toString(36).slice(2, 5)}`,
    conversationId: conversation.id,
    text,
    payloadText: withSkillCommands(text, skills),
    attachments,
    skills: [...(skills || [])],
    kind: "followUp",
    diffBaseline: null
  };
  const submissionId = `sub_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;
  item.submissionId = submissionId;
  rememberChatSubmission(conversation, {
    submissionId,
    kind: "followUp",
    text: item.text,
    payloadText: item.payloadText,
    attachments: item.attachments || [],
    skills: [...item.skills]
  });
  state.queue.push(item);
  renderQueue();
  if (!state.backendOnline) {
    showToast(t("queued"), "info", 1400);
    return;
  }
  try {
    const ready = await ensureChatStream();
    if (!ready) throw new Error(t("streamUnavailable"));
    const response = await API.request("/api/chat/send", {
      method: "POST",
      timeout: 30000,
      body: buildChatPayload(conversation, item.payloadText, attachments, {
        streamingBehavior: "followUp",
        submissionId,
        skills: [...item.skills]
      })
    });
    syncConversationSession(conversation, response);
    item.turnAttached = true;
    if (response?.disposition === "handled") {
      state.queue = state.queue.filter((entry) => entry.id !== item.id);
      renderQueue();
    }
    showToast(t("queued"), "info", 1400);
  } catch (error) {
    conversation.chatSubmissionRecords = (conversation.chatSubmissionRecords || []).filter((entry) => entry.submissionId !== submissionId);
    state.queue = state.queue.filter((entry) => entry.id !== item.id);
    renderQueue();
    showToast(t("sendFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
}

async function stopConversation(conversation) {
  if (!conversation || !conversation.running) return;
  const run = activeRuns.get(conversation.id) || null;
  const last = conversation.turns[conversation.turns.length - 1];
  if (!state.backendOnline) {
    conversation.running = false;
    conversation.cancelled = true;
    conversation.runToken = (conversation.runToken || 0) + 1;
    if (last?.pending) {
      last.pending = false;
      if (!last.reply) last.reply = t("interrupted");
      last.duration = t("seconds", { seconds: 1 });
    }
    setRunningUI(false);
    renderAll();
    showToast(t("stopped"), "info", 1500);
    return;
  }
  conversation.running = false;
  conversation.cancelled = true;
  if (last?.pending) {
    last.pending = false;
    if (!last.reply) last.reply = t("interrupted");
    if (run) last.duration = fmtDuration((performance.now() - (run.turnStartedAt || run.startedAt)) / 1000);
  }
  if (conversation.id === state.activeConvId) setRunningUI(false);
  renderMessages();
  renderSidebar();
  try {
    try {
      await API.request("/api/chat/queue/clear", {
        method: "POST",
        timeout: 8000,
        body: {
          conversationId: conversation.id || "",
          sessionId: conversation.sessionId || "",
          sessionPath: conversation.sessionPath || ""
        }
      });
    } catch {
      // Older bridges may not expose clear_queue; abort still stops the run.
    }
    state.queue = state.queue.filter((item) => item.conversationId !== conversation.id);
    renderQueue();
    await API.request("/api/chat/abort", {
      method: "POST",
      timeout: 35000,
      body: {
        conversationId: conversation.id || "",
        sessionId: conversation.sessionId || "",
        sessionPath: conversation.sessionPath || ""
      }
    });
    showToast(t("stopped"), "info", 1500);
  } catch (error) {
    conversation.cancelled = false;
    conversation.running = true;
    if (last) {
      last.pending = true;
      if (last.reply === t("interrupted")) last.reply = "";
    }
    if (conversation.id === state.activeConvId) setRunningUI(true);
    renderAll();
    showToast(t("abortFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
}

async function handleSend() {
  const input = $("composerInput");
  const conversation = activeConv();
  await waitPendingAttachmentTasks();
  if (!conversation) return;
  const text = input.value.trim();
  const attachments = state.attachments.slice();
  const skills = Array.isArray(state.selectedSkills) ? state.selectedSkills.slice() : [];
  const running = Boolean(conversation?.running || activeRuns.get(conversation?.id));
  if (!text && !attachments.length) {
    if (running) stopConversation(conversation);
    return;
  }
  input.value = "";
  input.style.height = "";
  state.attachments = [];
  state.selectedSkills = [];
  renderSkills();
  renderAttachments();
  $("slashPopover").hidden = true;
  $("atPopover").hidden = true;
  await ensureAttachmentData(attachments);
  const finalText = text;
  if (running) {
    void steerComposer("steer", { text: finalText, attachments, skills, skipClear: true });
  } else {
    const preBaseline = captureTurnDiffBaseline(conversation);
    dispatchTurn(conversation, finalText, attachments, skills, preBaseline);
  }
  setRunningUI(true);
}

async function steerComposer(mode = "steer", draft = null) {
  const input = $("composerInput");
  const conversation = activeConv();
  await waitPendingAttachmentTasks();
  if (!conversation) return;
  const text = draft ? draft.text : input.value.trim();
  const attachments = draft ? draft.attachments : state.attachments.slice();
  const skills = draft ? draft.skills : (Array.isArray(state.selectedSkills) ? state.selectedSkills.slice() : []);
  if (!text && !attachments.length) return;
  const running = Boolean(conversation?.running || activeRuns.get(conversation?.id));
  if (!running && mode === "steer") {
    void handleSend();
    return;
  }
  if (!draft?.skipClear) {
    input.value = "";
    input.style.height = "";
    state.attachments = [];
    state.selectedSkills = [];
    renderSkills();
    renderAttachments();
  }
  await ensureAttachmentData(attachments);
  if (!state.backendOnline) {
    if (mode === "steer") {
      conversation.runToken = (conversation.runToken || 0) + 1;
      conversation.running = false;
      const last = conversation.turns[conversation.turns.length - 1];
      if (last?.pending) {
        last.pending = false;
        if (!last.reply) last.reply = t("interrupted");
      }
      dispatchTurn(conversation, text, attachments, skills);
      renderAll();
      showToast(t("steered"), "success", 1400);
    } else {
      void queueFollowUp(conversation, text, attachments, skills);
    }
    return;
  }
  const item = {
    id: `q_${Date.now()}_${Math.random().toString(36).slice(2, 5)}`,
    conversationId: conversation.id,
    text,
    payloadText: withSkillCommands(text, skills),
    attachments,
    skills: [...skills],
    kind: "followUp"
  };
  if (mode === "steer") {
    try {
      await sendSteer(conversation, text, attachments, skills);
      showToast(t("steered"), "success", 1400);
    } catch (error) {
      if (!input.value) {
        input.value = text;
        state.attachments = attachments;
        state.selectedSkills = skills;
        renderSkills();
        renderAttachments();
      }
      setRunningUI(true);
      showToast(t("sendFailed", { message: error?.message || String(error) }), "danger", 2600);
    }
    return;
  }
  state.queue.push(item);
  renderQueue();
  try {
    const response = await sendFollowUpNow(conversation, item);
    if (response?.disposition === "handled") {
      state.queue = state.queue.filter((entry) => entry.id !== item.id);
      renderQueue();
    }
    showToast(t("queued"), "success", 1400);
  } catch (error) {
    state.queue = state.queue.filter((entry) => entry.id !== item.id);
    renderQueue();
    if (!input.value) {
      input.value = text;
      state.attachments = attachments;
      state.selectedSkills = skills;
      renderSkills();
      renderAttachments();
    }
    setRunningUI(true);
    showToast(t("sendFailed", { message: error?.message || String(error) }), "danger", 2600);
  }
  setRunningUI(running);
}

async function sendFollowUpNow(conversation, item) {
  const ready = await ensureChatStream();
  if (!ready) throw new Error(t("streamUnavailable"));
  const submissionId = `sub_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;
  rememberChatSubmission(conversation, {
    submissionId,
    kind: "followUp",
    text: item.text,
    payloadText: item.payloadText,
    attachments: item.attachments || [],
    skills: [...(item.skills || [])]
  });
  const response = await API.request("/api/chat/send", {
    method: "POST",
    timeout: 30000,
    body: buildChatPayload(conversation, item.payloadText, item.attachments || [], {
      streamingBehavior: "followUp",
      submissionId,
      skills: [...(item.skills || [])]
    })
  });
  syncConversationSession(conversation, response);
  return response;
}

/* -------------------------------------------------------------------------- */
/* Attachments                                                                */
/* -------------------------------------------------------------------------- */

function renderAttachments() {
  const strip = $("attachmentStrip");
  if (!strip) return;
  strip.hidden = state.attachments.length === 0;
  strip.innerHTML = "";
  const folderSvg = `<svg class="icon" style="width:14px;height:14px;flex-shrink:0;color:var(--muted)" viewBox="0 0 24 24"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`;
  const fileSvg = `<svg class="icon" style="width:14px;height:14px;flex-shrink:0;color:var(--muted)" viewBox="0 0 24 24"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/></svg>`;
  state.attachments.forEach((attachment) => {
    const chip = document.createElement("div");
    chip.className = `attachment-chip${attachment.kind === "image" ? " attachment-chip-image" : ""}`;
    if (attachment.path) chip.title = attachment.path;
    const imageUrl = attachment.kind === "image" ? (attachment.url || attachmentDataUrl(attachment)) : "";
    const lead = attachment.kind === "folder"
      ? folderSvg
      : attachment.kind === "file"
        ? fileSvg
        : imageUrl
          ? `<img src="${escapeAttr(imageUrl)}" alt="" />`
          : fileSvg;
    chip.innerHTML = `${lead}<span class="attachment-name">${escapeHtml(attachment.name)}</span><button class="attachment-remove" type="button" data-tt-key="remove" aria-label="remove">×</button>`;
    chip.querySelector("button").onclick = () => {
      state.attachments = state.attachments.filter((item) => item.id !== attachment.id);
      renderAttachments();
    };
    strip.appendChild(chip);
  });
}

function addPathAttachments(entries) {
  const list = Array.isArray(entries) ? entries : [];
  let added = false;
  for (const item of list) {
    const rawPath = String(item?.path || item?.name || "").trim();
    if (!rawPath) continue;
    const baseName = String(item?.name || rawPath.split(/[\\/]/).filter(Boolean).pop() || rawPath).trim();
    const kind = item?.kind === "folder" ? "folder" : "file";
    if (state.attachments.some((a) => (a.kind === "folder" || a.kind === "file") && a.path === rawPath)) {
      continue;
    }
    state.attachments.push({
      id: `p_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      kind,
      name: baseName,
      path: rawPath
    });
    added = true;
  }
  if (added) renderAttachments();
}

const pendingAttachmentTasks = new Set();

function trackAttachmentTask(task) {
  const promise = Promise.resolve(task).catch(() => false).finally(() => pendingAttachmentTasks.delete(promise));
  pendingAttachmentTasks.add(promise);
  return promise;
}

async function waitPendingAttachmentTasks() {
  while (pendingAttachmentTasks.size) {
    await Promise.allSettled([...pendingAttachmentTasks]);
  }
}

function addImageDataUrl(dataUrl, name = "") {
  const parsed = parseDataUrl(dataUrl);
  if (!parsed || !isImageMime(parsed.mimeType) || !parsed.data) return false;
  const resolvedName = String(name || `image-${Date.now()}.png`).trim();
  if (state.attachments.some((attachment) => attachment.kind === "image" && attachment.data && attachment.data === parsed.data)) {
    return true;
  }
  state.attachments.push({
    id: attachmentId("img"),
    kind: "image",
    name: resolvedName,
    type: parsed.mimeType,
    mimeType: parsed.mimeType,
    data: parsed.data,
    url: dataUrl,
    ready: Promise.resolve()
  });
  renderAttachments();
  showToast(t("imageAttached"), "info", 1200);
  return true;
}

async function addImageFromPath(path, name = "") {
  const filePath = String(path || "").trim();
  if (!filePath) return false;
  try {
    const data = await API.request("/api/files/image", {
      method: "POST",
      timeout: 20000,
      body: { path: filePath }
    });
    const dataUrl = String(data?.dataUrl || data?.data || "");
    if (!dataUrl) throw new Error("empty image response");
    return addImageDataUrl(dataUrl, data?.name || name || attachmentNameFromPath(filePath));
  } catch {
    return false;
  }
}

async function addImageFromUrl(url, name = "") {
  const source = String(url || "").trim();
  if (!/^https?:\/\//i.test(source)) return false;
  try {
    const data = await API.request("/api/files/image", {
      method: "POST",
      timeout: 20000,
      body: { url: source }
    });
    const dataUrl = String(data?.dataUrl || data?.data || "");
    if (!dataUrl) throw new Error("empty image response");
    return addImageDataUrl(dataUrl, data?.name || name || attachmentNameFromPath(source));
  } catch {
    return false;
  }
}

function extractHtmlImageSources(html) {
  const source = String(html || "").trim();
  if (!source) return [];
  const values = [];
  const add = (value) => {
    const text = String(value || "").trim();
    if (!text) return;
    if (!values.some((item) => item === text)) values.push(text);
  };
  try {
    const doc = new DOMParser().parseFromString(source, "text/html");
    doc.querySelectorAll("img[src]").forEach((image) => add(image.getAttribute("src")));
  } catch {
    // Fall back to the regex below for older embedded runtimes.
  }
  if (!values.length) {
    const regex = /<img\b[^>]*\bsrc\s*=\s*(?:"([^"]+)"|'([^']+)'|([^\s>]+))/gi;
    let match;
    while ((match = regex.exec(source))) add(match[1] || match[2] || match[3] || "");
  }
  return values;
}

function fileUrlToPath(value) {
  try {
    const url = new URL(value);
    if (url.protocol !== "file:") return "";
    let filePath = decodeURIComponent(url.pathname || "");
    const host = decodeURIComponent(url.hostname || "");
    if (host) return `\\\\${host}${filePath.replace(/\//g, "\\")}`;
    if (/^\/[A-Za-z]:/.test(filePath)) filePath = filePath.slice(1);
    return filePath.replace(/\//g, "\\");
  } catch {
    return "";
  }
}

function addImageFiles(files) {
  const images = Array.from(files || []).filter((file) => isImageFile(file));
  if (!images.length) return;
  for (const file of images) {
    const mimeType = isImageMime(file.type) ? file.type : imageMimeForPath(file.name) || "image/png";
    const attachment = {
      id: attachmentId("img"),
      kind: "image",
      name: file.name || `image-${Date.now()}.png`,
      type: mimeType,
      mimeType,
      data: "",
      url: URL.createObjectURL(file)
    };
    state.attachments.push(attachment);
    attachment.ready = new Promise((resolve) => {
      const reader = new FileReader();
      reader.onload = () => {
        const parsed = parseDataUrl(reader.result);
        if (parsed) {
          attachment.data = parsed.data;
          attachment.mimeType = attachment.mimeType || parsed.mimeType;
        }
        resolve();
      };
      reader.onerror = () => resolve();
      reader.readAsDataURL(file);
    });
  }
  renderAttachments();
  showToast(t("imageAttached"), "info", 1200);
}

async function addImageSources(sources, options = {}) {
  let added = false;
  for (const source of sources || []) {
    const value = typeof source === "string" ? source : String(source?.url || "");
    if (!value) continue;
    if (/^data:image\//i.test(value)) {
      if (addImageDataUrl(value, source?.name || "")) added = true;
      continue;
    }
    if (/^file:/i.test(value)) {
      const filePath = fileUrlToPath(value);
      if (!filePath) continue;
      const name = source?.name || attachmentNameFromPath(filePath);
      if (await addImageFromPath(filePath, name)) {
        added = true;
      } else {
        addPathAttachments([{ kind: "file", name, path: filePath }]);
        added = true;
      }
      continue;
    }
    if (/^https?:\/\//i.test(value)) {
      if (await addImageFromUrl(value, source?.name || attachmentNameFromPath(value))) added = true;
    }
  }
  if (!added && options.showFailure) showToast(t("imageReadFailed"), "danger", 2400);
  return added;
}

function looksLikeAbsoluteDroppedPath(value) {
  const text = String(value || "").trim();
  return /^[A-Za-z]:[\\/]/.test(text) || /^\\\\[^\\]/.test(text);
}

function droppedPathCandidates(dt) {
  const candidates = [];
  const add = (value) => {
    const text = String(value || "").trim();
    if (!looksLikeAbsoluteDroppedPath(text)) return;
    if (!candidates.some((item) => item.toLowerCase() === text.toLowerCase())) candidates.push(text);
  };
  for (const line of String(dt.getData("text/plain") || "").split(/\r?\n/)) add(line);
  for (const line of String(dt.getData("text/uri-list") || "").split(/\r?\n/)) {
    const value = line.trim();
    if (!/^file:/i.test(value)) continue;
    const filePath = fileUrlToPath(value);
    if (filePath) add(filePath);
  }
  return candidates;
}

function matchingDroppedPath(candidates, name, index = 0) {
  const base = String(name || "").trim().toLowerCase();
  if (base) {
    const match = candidates.find((candidate) => {
      const tail = candidate.replace(/[\\/]+$/, "").split(/[\\/]/).pop() || "";
      return tail.toLowerCase() === base;
    });
    if (match) return match;
  }
  return candidates[index] || "";
}

/* -------------------------------------------------------------------------- */
/* Composer popovers                                                          */
/* -------------------------------------------------------------------------- */

function currentToken(input) {
  const value = input.value;
  const caret = input.selectionStart ?? value.length;
  const left = value.slice(0, caret);
  const match = left.match(/(^|\s)([/@])([^\s/@]*)$/);
  if (!match) return null;
  return {
    type: match[2],
    query: match[3],
    start: left.length - match[0].length + match[1].length,
    end: caret
  };
}

function replaceToken(input, token, replacement) {
  const value = input.value;
  input.value = `${value.slice(0, token.start)}${replacement}${value.slice(token.end)}`;
  const caret = token.start + replacement.length;
  input.setSelectionRange(caret, caret);
  input.focus();
}

function renderSlashPopover(query = "") {
  const popover = $("slashPopover");
  const needle = query.toLowerCase();
  const commands = state.slashCommands.filter((command) =>
    command.cmd.toLowerCase().includes(needle) || String(command.desc || "").toLowerCase().includes(needle)
  );
  popover.hidden = commands.length === 0;
  popover.innerHTML = commands.map((command, index) => `
    <button class="nav-item" type="button" data-slash="${escapeAttr(command.cmd)}" data-index="${index}">
      <span style="font-family:var(--mono);font-weight:600">${escapeHtml(command.cmd)}</span>
      <span style="font-size:11.5px;color:var(--muted)">${escapeHtml(slashDescription(command))}</span>
    </button>`).join("");
  popover.querySelectorAll("[data-slash]").forEach((button) => {
    button.onclick = () => {
      const token = currentToken($("composerInput"));
      if (token) replaceToken($("composerInput"), token, `${button.dataset.slash} `);
      popover.hidden = true;
    };
  });
  state.slashIndex = Math.min(state.slashIndex || 0, Math.max(0, commands.length - 1));
  const buttons = Array.from(popover.querySelectorAll("[data-slash]"));
  buttons.forEach((button, index) => button.style.background = index === state.slashIndex ? "var(--sunken)" : "");
}

function slashDescription(command) {
  const map = {
    "/compact": ["压缩当前会话上下文", "Compact the conversation context"],
    "/fork": ["从当前节点创建分支会话", "Fork the conversation from here"],
    "/clear": ["清空当前对话视图", "Clear the conversation view"],
    "/dream": ["触发 memlog 睡眠期记忆巩固", "Run memlog sleep consolidation"]
  };
  const entry = map[command.cmd];
  return entry ? entry[state.language === "en" ? 1 : 0] : command.desc || "";
}

function availableFilePaths() {
  const set = new Set();
  for (const file of state.files) set.add(file.path);
  for (const file of activeFiles()) set.add(file.path);
  return Array.from(set).filter(Boolean);
}

function renderAtPopover(query = "") {
  const popover = $("atPopover");
  const needle = query.toLowerCase();
  const files = availableFilePaths().filter((path) => path.toLowerCase().includes(needle)).slice(0, 40);
  popover.hidden = files.length === 0;
  popover.innerHTML = files.map((path, index) => `
    <button class="nav-item" type="button" data-at-path="${escapeAttr(path)}" data-index="${index}">
      <span style="font-family:var(--mono);font-size:12px">${escapeHtml(path)}</span>
    </button>`).join("");
  popover.querySelectorAll("[data-at-path]").forEach((button) => {
    button.onclick = () => {
      const token = currentToken($("composerInput"));
      if (token) replaceToken($("composerInput"), token, `@${button.dataset.atPath} `);
      popover.hidden = true;
    };
  });
  state.atIndex = Math.min(state.atIndex || 0, Math.max(0, files.length - 1));
  Array.from(popover.querySelectorAll("[data-at-path]")).forEach((button, index) => {
    button.style.background = index === state.atIndex ? "var(--sunken)" : "";
  });
}

function closePopovers(exceptId = "") {
  for (const id of ["addPopover", "authPopover", "skillsPopover", "ctxPopover", "modelPopover", "slashPopover", "atPopover"]) {
    if (id !== exceptId) {
      const element = $(id);
      if (element) element.hidden = true;
      if (id === "modelPopover") modelPickerDraft = null;
    }
  }
}

/* -------------------------------------------------------------------------- */
/* Global search                                                              */
/* -------------------------------------------------------------------------- */

const searchState = { results: [], index: 0, timer: null, seq: 0 };

function openSearch() {
  const overlay = $("globalSearch");
  overlay.hidden = false;
  $("searchInput").value = "";
  searchState.results = [];
  searchState.index = 0;
  renderSearchResults("", null);
  setTimeout(() => $("searchInput").focus(), 0);
}

function closeSearch() {
  $("globalSearch").hidden = true;
}

function localMemlogSearch(query) {
  const needle = query.toLowerCase();
  const hits = [];
  for (const conversation of state.conversations) {
    if (conversation.archived) continue;
    for (const turn of conversation.turns) {
      const source = `${turn.user || ""}\n${turn.reply || ""}\n${turn.thinking || ""}`;
      const position = source.toLowerCase().indexOf(needle);
      if (position === -1) continue;
      const start = Math.max(0, position - 38);
      const end = Math.min(source.length, position + needle.length + 72);
      hits.push({
        id: `${conversation.id}:${turn.id}`,
        conversationId: conversation.id,
        title: conversation.title,
        snippet: source.slice(start, end).replace(/\s+/g, " ").trim(),
        date: ""
      });
    }
  }
  return hits.slice(0, 12);
}

async function searchMemlog(query) {
  try {
    let data;
    try {
      data = await API.request(`/api/memlog/search?q=${encodeURIComponent(query)}&limit=12`, { timeout: 1800 });
    } catch {
      data = await API.request("/api/memlog/search", {
        method: "POST",
        body: { query, q: query, limit: 12 },
        timeout: 1800
      });
    }
    const source = data?.results || data?.hits || data?.items || data?.matches || data?.data || data;
    if (!Array.isArray(source)) return null;
    return source.map((item, index) => ({
      id: String(item.id || item.sessionId || item.conversationId || `hit_${index}`),
      conversationId: item.conversationId || item.sessionId || item.session || "",
      title: item.title || item.sessionTitle || item.project || "",
      snippet: item.snippet || item.text || item.content || item.match || "",
      date: item.date || item.timestamp || ""
    }));
  } catch {
    return null;
  }
}

function memlogHitTitle(hit) {
  if (hit.title || hit.conversationId) return hit.title || hit.conversationId;
  const root = String(hit.project_root || "").replace(/[\\/]+$/, "");
  if (root) {
    const parts = root.split(/[\\/]/);
    return parts[parts.length - 1] || root;
  }
  return hit.session_id || t("searchMemlog");
}

function renderSearchResults(query, memlogResults) {
  const container = $("searchResults");
  const needle = query.toLowerCase();
  const conversations = query
    ? state.conversations.filter((conversation) => !conversation.archived && conversation.title.toLowerCase().includes(needle)).slice(0, 8)
    : state.conversations.filter((conversation) => !conversation.archived).slice(0, 6);
  const projects = state.projects.filter((project) =>
    !query || project.name.toLowerCase().includes(needle) || project.path.toLowerCase().includes(needle)
  ).slice(0, 8);
  const memlog = query ? (memlogResults ?? localMemlogSearch(query)) : [];
  const results = [];
  let html = "";

  html += `<div class="search-group-title">${query ? t("searchConversations") : t("recent")}</div>`;
  if (conversations.length) {
    html += conversations.map((conversation) => {
      const result = { type: "conversation", id: conversation.id };
      results.push(result);
      const project = state.projects.find((item) => item.id === conversation.projectId);
      return `<button class="search-result" type="button" data-result="${results.length - 1}">
        <span class="search-result-main">
          <span class="search-result-title">${escapeHtml(conversation.title)}</span>
          <span class="search-result-sub">${escapeHtml(project?.path || t("noProject"))}</span>
        </span>
        <span class="search-result-kind">${t("searchConversations")}</span>
      </button>`;
    }).join("");
  } else {
    html += `<div class="search-empty">${t("searchNoResults")}</div>`;
  }

  html += `<div class="search-group-title">${t("searchProjects")}</div>`;
  if (projects.length) {
    html += projects.map((project) => {
      results.push({ type: "project", id: project.id });
      return `<button class="search-result" type="button" data-result="${results.length - 1}">
        <span class="search-result-main">
          <span class="search-result-title">${escapeHtml(project.name)}</span>
          <span class="search-result-sub" style="font-family:var(--mono)">${escapeHtml(project.path)}</span>
        </span>
        <span class="search-result-kind">${t("searchProjects")}</span>
      </button>`;
    }).join("");
  } else {
    html += `<div class="search-empty">${t("searchNoResults")}</div>`;
  }

  if (query) {
    html += `<div class="search-group-title">${t("searchMemlog")}</div>`;
    if (memlog.length) {
      html += memlog.slice(0, 12).map((hit) => {
        results.push({ type: "memlog", hit });
        return `<button class="search-result" type="button" data-result="${results.length - 1}">
          <span class="search-result-main">
            <span class="search-result-title">${escapeHtml(memlogHitTitle(hit))}</span>
            <span class="search-result-sub">${escapeHtml(hit.snippet || "")}</span>
          </span>
          <span class="search-result-kind">memlog</span>
        </button>`;
      }).join("");
    } else {
      html += `<div class="search-empty">${t("searchNoResults")}</div>`;
    }
  }

  container.innerHTML = html;
  searchState.results = results;
  searchState.index = 0;
  container.querySelectorAll("[data-result]").forEach((button) => {
    button.onclick = () => activateSearchResult(searchState.results[Number(button.dataset.result)]);
  });
  updateSearchFocus();
}

function updateSearchFocus() {
  const buttons = $$("#searchResults .search-result");
  buttons.forEach((button, index) => button.classList.toggle("focused", index === searchState.index));
  buttons[searchState.index]?.scrollIntoView({ block: "nearest" });
}

function activateSearchResult(result) {
  if (!result) return;
  if (result.type === "conversation") {
    selectConversation(result.id);
    closeSearch();
  } else if (result.type === "project") {
    const project = state.projects.find((item) => item.id === result.id);
    if (project) openProject(project);
    closeSearch();
  } else if (result.type === "memlog") {
    const hit = result.hit;
    const conversation = state.conversations.find((item) =>
      item.id === hit.conversationId || item.id === hit.id || item.sessionId === hit.session_id || item.title === hit.title
    );
    if (conversation) {
      selectConversation(conversation.id);
    } else {
      const input = $("composerInput");
      input.value = `> ${hit.snippet || ""}\n\n${input.value}`;
      input.focus();
    }
    closeSearch();
    showToast(t("quoted"), "info", 1400);
  }
}

function runSearch() {
  const query = $("searchInput").value.trim();
  clearTimeout(searchState.timer);
  if (!query) {
    renderSearchResults("", null);
    return;
  }
  const seq = ++searchState.seq;
  // Show local conversation/project matches immediately; memlog results are
  // merged in when the async search returns.
  renderSearchResults(query, null);
  searchState.timer = setTimeout(async () => {
    const memlog = await searchMemlog(query);
    if (seq !== searchState.seq) return;
    renderSearchResults(query, memlog);
  }, 160);
}

/* -------------------------------------------------------------------------- */
/* Event binding                                                              */
/* -------------------------------------------------------------------------- */

function bindEvents() {
  $("btnToggleLeft").onclick = () => $("app").classList.toggle("left-collapsed");
  $("btnToggleRight").onclick = () => $("app").classList.toggle("right-collapsed");
  if ($("btnRightFiles")) $("btnRightFiles").onclick = () => {
    $("app").classList.remove("right-collapsed");
    renderRightPanel();
  };
  $("btnTopConvMore").onclick = (event) => {
    event.stopPropagation();
    openConvMenu(activeConv(), event.currentTarget);
  };
  $("btnWinMin").onclick = () => windowAction("minimize");
  $("btnWinMax").onclick = () => windowAction("maximize");
  $("btnWinClose").onclick = () => windowAction("close");
  if ($("btnTopSearch")) $("btnTopSearch").onclick = () => openSearch();

  $("btnNewChat").onclick = () => newChat();
  $("btnSortProjects").onclick = () => {
    state.projectSortMode = state.projectSortMode === "manual" ? "name" : "manual";
    renderSidebar();
  };
  $("btnNewProject").onclick = () => openEditProjectModal(null);
  $("btnCloseProject").onclick = () => { $("modalProject").hidden = true; };
  $("btnBrowseProjectPath").onclick = browseProjectDirectory;
  $("btnCreateProject").onclick = async () => {
    const name = $("inpProjName").value.trim();
    const path = $("inpProjPath").value.trim();
    if (!name || !path) return;
    if (!isAbsoluteLocalPath(path)) {
      showToast(t("projectPathInvalid"), "danger", 2200);
      return;
    }
    const modal = $("modalProject");
    const editId = modal.dataset.editId;
    const editPath = modal.dataset.editPath || "";
    const button = $("btnCreateProject");
    if (!state.backendOnline) {
      // Static preview mode: keep projects in memory only.
      if (editId) {
        const target = state.projects.find((p) => p.id === editId);
        if (target) {
          target.name = name;
          target.path = path;
        }
        showToast(t("projectSaved"), "success", 1400);
      } else {
        state.projects.push({ id: `p_${Date.now()}`, name, path });
        state.activeProjectId = state.projects[state.projects.length - 1].id;
        showToast(t("projectCreated"), "success", 1400);
      }
      modal.dataset.editId = "";
      modal.dataset.editPath = "";
      $("inpProjName").value = "";
      $("inpProjPath").value = "";
      modal.hidden = true;
      renderSidebar();
      renderTopbar();
      return;
    }
    button.disabled = true;
    try {
      const body = editId
        ? { action: "update", path: editPath, newName: name, newPath: path }
        : { action: "create", name, path };
      await API.request("/api/projects", { method: "POST", timeout: 8000, body });
      modal.dataset.editId = "";
      modal.dataset.editPath = "";
      $("inpProjName").value = "";
      $("inpProjPath").value = "";
      modal.hidden = true;
      if (!editId) {
        const created = state.projects.find((p) => p.path === path);
        if (created) state.activeProjectId = created.id;
      }
      await loadProjects();
      showToast(editId ? t("projectSaved") : t("projectCreated"), "success", 1400);
    } catch (error) {
      showToast(t("projectActionFailed", { message: error?.message || String(error) }), "danger", 2600);
    } finally {
      button.disabled = false;
    }
  };
  $("modalProject").addEventListener("click", (event) => {
    if (event.target === $("modalProject")) $("modalProject").hidden = true;
  });

  $("btnOpenSettings").onclick = () => openSettings();
  $("btnCloseSettings").onclick = () => {
    $("modalSettings").hidden = true;
    $("heatTooltip").hidden = true;
  };
  $("modalSettings").addEventListener("click", (event) => {
    if (event.target === $("modalSettings")) {
      $("modalSettings").hidden = true;
      $("heatTooltip").hidden = true;
    }
  });
  $$("[data-stab]").forEach((button) => {
    button.onclick = () => {
      state.activeSettingTab = button.dataset.stab;
      renderSettingsPane();
      if (state.activeSettingTab === "models") loadModels().catch(() => {});
      if (state.activeSettingTab === "usage") loadHeatmap(state.heatmapRange).catch(() => {});
    };
  });

  $("btnAddAttach").onclick = (event) => {
    event.stopPropagation();
    closePopovers();
    $("imageFileInput")?.click();
  };
  $("btnAuthMode").onclick = (event) => {
    event.stopPropagation();
    closePopovers("authPopover");
    $("authPopover").hidden = !$("authPopover").hidden;
  };
  $("btnModelPicker").onclick = (event) => {
    event.stopPropagation();
    const popover = $("modelPopover");
    if (!popover.hidden) {
      modelPickerDraft = null;
      popover.hidden = true;
      return;
    }
    closePopovers("modelPopover");
    startModelPickerDraft();
    popover.innerHTML = "";
    popover.hidden = false;
    renderModelMenu();
    setTimeout(() => $("modelSearchInput")?.focus(), 0);
  };
  $("btnSkillsWand").onclick = (event) => {
    event.stopPropagation();
    closePopovers("skillsPopover");
    $("skillsPopover").hidden = !$("skillsPopover").hidden;
  };
  $("btnCtxRing").onclick = (event) => {
    event.stopPropagation();
    const tip = $("ctxHoverTip");
    if (tip) tip.hidden = true;
    closePopovers("ctxPopover");
    $("ctxPopover").hidden = !$("ctxPopover").hidden;
  };
  $("btnCtxRing").onmouseenter = () => {
    const tip = $("ctxHoverTip");
    if (tip && $("ctxPopover").hidden) tip.hidden = false;
  };
  $("btnCtxRing").onmouseleave = () => {
    const tip = $("ctxHoverTip");
    if (tip) tip.hidden = true;
  };
  $("btnWorktreeToggle").onclick = () => {
    state.worktreeEnabled = !state.worktreeEnabled;
    scheduleSettingsSave();
    renderSkills();
    renderAddMenu();
  };
  $("btnSend").onclick = () => {
    const conversation = activeConv();
    const hasDraft = Boolean(($("composerInput")?.value || "").trim()) || state.attachments.length > 0;
    if ((conversation?.running || activeRuns.get(conversation?.id)) && !hasDraft) void stopConversation(conversation);
    else handleSend();
  };
  $("btnQueueFollowUp").onclick = () => {
    const conversation = activeConv();
    if (!conversation || !(conversation.running || activeRuns.get(conversation.id))) return;
    const hasDraft = Boolean(($("composerInput")?.value || "").trim()) || state.attachments.length > 0;
    if (!hasDraft) {
      showToast(t("followUpPlaceholder"), "info", 1600);
      return;
    }
    void steerComposer("followUp");
  };
  $("imageFileInput").onchange = (event) => {
    const selected = Array.from(event.target.files || []);
    const imgs = selected.filter((f) => f.type && f.type.startsWith("image/"));
    const others = selected.filter((f) => !f.type || !f.type.startsWith("image/"));
    if (imgs.length) addImageFiles(imgs);
    if (others.length) {
      addPathAttachments(others.map((f) => ({ kind: "file", name: f.name, path: f.path || f.name })));
    }
    event.target.value = "";
  };

  document.addEventListener("click", (event) => {
    if (!event.target.closest(".popover") && !event.target.closest(".toolbar-group")) closePopovers();
    if (!event.target.closest("#convCtxMenu") && !event.target.closest('[data-quick="more"]') && !event.target.closest("#btnTopConvMore")) {
      $("convCtxMenu").hidden = true;
    }
    if (!event.target.closest("#fileCtxMenu")) $("fileCtxMenu").hidden = true;
    if (!event.target.closest(".ui-select")) {
      $$(".ui-select-menu").forEach((menu) => { menu.hidden = true; });
    }
  });

  const msgScroller = $("messagesScroll");
  if (msgScroller) {
    msgScroller.addEventListener("scroll", () => {
      userPinnedBottom = isNearBottom(msgScroller);
    }, { passive: true });
  }
  $("messagesInner")?.addEventListener("click", (event) => {
    if (event.defaultPrevented) return;
    const reviewTarget = event.target.closest('[data-action="review"], .files-changed-card .review-link');
    if (reviewTarget) {
      const card = reviewTarget.closest(".files-changed-card");
      const section = reviewTarget.closest(".turn-block");
      const conversation = activeConv();
      if (!card || !section || !conversation) return;
      const turnId = reviewTarget.dataset.turnId || card.dataset.turnId || section.id.replace(/^turn-/, "");
      const turn = (conversation.turns || []).find((item) => String(item.id) === String(turnId));
      event.preventDefault();
      event.stopPropagation();
      openReview(conversation, turn ? turn.files : [], undefined, turn?.id || turnId, turn?.user || "");
      return;
    }
    const head = event.target.closest('.files-changed-card .files-changed-head');
    if (head && !event.target.closest(".files-changed-row")) {
      event.stopPropagation();
      toggleFilesChangedCard(head.closest(".files-changed-card"));
    }
  });
  const composer = $("composerInput");
  composer.addEventListener("input", () => {
    composer.style.height = "auto";
    composer.style.height = `${Math.min(composer.scrollHeight, 180)}px`;
    const conversation = activeConv();
    setRunningUI(Boolean(conversation?.running || activeRuns.get(conversation?.id)));
    const token = currentToken(composer);
    if (token?.type === "/") {
      state.slashIndex = 0;
      renderSlashPopover(token.query);
      $("atPopover").hidden = true;
    } else if (token?.type === "@") {
      state.atIndex = 0;
      renderAtPopover(token.query);
      $("slashPopover").hidden = true;
    } else {
      $("slashPopover").hidden = true;
      $("atPopover").hidden = true;
    }
  });
  composer.addEventListener("keydown", (event) => {
    // Never treat keys as commands while an IME composition is active
    // (Enter confirms Chinese/Japanese candidates, it must not send).
    if (event.isComposing || event.keyCode === 229) return;
    if (!$("slashPopover").hidden) {
      const buttons = $$("#slashPopover [data-slash]");
      if (event.key === "ArrowDown") {
        event.preventDefault();
        state.slashIndex = Math.min(state.slashIndex + 1, buttons.length - 1);
        buttons.forEach((button, index) => button.style.background = index === state.slashIndex ? "var(--sunken)" : "");
        return;
      }
      if (event.key === "ArrowUp") {
        event.preventDefault();
        state.slashIndex = Math.max(state.slashIndex - 1, 0);
        buttons.forEach((button, index) => button.style.background = index === state.slashIndex ? "var(--sunken)" : "");
        return;
      }
      if (event.key === "Enter" || event.key === "Tab") {
        event.preventDefault();
        buttons[state.slashIndex]?.click();
        return;
      }
    }
    if (!$("atPopover").hidden) {
      const buttons = $$("#atPopover [data-at-path]");
      if (event.key === "ArrowDown") {
        event.preventDefault();
        state.atIndex = Math.min(state.atIndex + 1, buttons.length - 1);
        buttons.forEach((button, index) => button.style.background = index === state.atIndex ? "var(--sunken)" : "");
        return;
      }
      if (event.key === "ArrowUp") {
        event.preventDefault();
        state.atIndex = Math.max(state.atIndex - 1, 0);
        buttons.forEach((button, index) => button.style.background = index === state.atIndex ? "var(--sunken)" : "");
        return;
      }
      if (event.key === "Enter" || event.key === "Tab") {
        event.preventDefault();
        buttons[state.atIndex]?.click();
        return;
      }
    }
    if (event.key === "Escape") {
      closePopovers();
      return;
    }
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      handleSend();
    }
  });
  const handleImagePaste = (event) => {
    const clipboard = event.clipboardData;
    if (!clipboard) return;
    const fromItems = Array.from(clipboard.items || [])
      .filter((item) => item.kind === "file" && item.type.startsWith("image/"))
      .map((item) => item.getAsFile())
      .filter(Boolean);
    const fromFiles = Array.from(clipboard.files || [])
      .filter((file) => file.type?.startsWith("image/"));
    const files = fromItems.length ? fromItems : fromFiles;
    const htmlSources = extractHtmlImageSources(clipboard.getData("text/html") || "");
    const plain = clipboard.getData("text/plain") || "";
    const placeholderOnly = !files.length && !htmlSources.length && isAttachmentPlaceholder(plain);
    if (!files.length && !htmlSources.length && !placeholderOnly) return;
    event.preventDefault();
    if (files.length) {
      addImageFiles(files);
    } else if (htmlSources.length) {
      trackAttachmentTask(addImageSources(htmlSources, { showFailure: true }));
    } else if (placeholderOnly) {
      showToast(t("imageReadFailed"), "danger", 2400);
    }
  };
  composer.addEventListener("paste", handleImagePaste);
  document.addEventListener("paste", (event) => {
    if (event.target === composer) return;
    if (event.target?.closest("input, textarea, [contenteditable]")) return;
    handleImagePaste(event);
  });
  const dropTargets = [composer, composer.closest(".composer-card"), $("chatMain") || document.querySelector(".main")].filter(Boolean);
  const setDropActive = (active) => {
    const card = composer.closest(".composer-card");
    if (card) card.classList.toggle("drop-active", active);
  };
  const handleFileOrFolderDrop = (event) => {
    event.preventDefault();
    event.stopPropagation();
    setDropActive(false);

    const dt = event.dataTransfer;
    if (!dt) return;

    // 1) Dragging a project from the sidebar into the conversation binds it and adds folder chip
    const draggedProjId = dt.getData("text/x-pi-project") || dt.getData("application/x-pi-project");
    if (draggedProjId) {
      const proj = state.projects.find((p) => p.id === draggedProjId);
      const conv = activeConv();
      if (proj && conv) {
        conv.projectId = proj.id;
        conv.cwd = proj.path;
        renderTopbar();
        renderSidebar();
        addPathAttachments([{ kind: "folder", name: proj.name, path: proj.path }]);
        return;
      }
    }

    const imageFiles = [];
    const pathEntries = [];
    const imageSources = [];
    const htmlSources = extractHtmlImageSources(dt.getData("text/html") || "");
    for (const source of htmlSources) {
      if (/^(data:image\/|file:|https?:\/\/)/i.test(source)) imageSources.push(source);
    }
    const uriEntries = String(dt.getData("text/uri-list") || "")
      .split(/\r?\n/)
      .map((line) => line.trim())
      .filter((line) => line && !line.startsWith("#"));
    for (const entry of uriEntries) {
      if (/^file:/i.test(entry)) {
        const filePath = fileUrlToPath(entry);
        if (filePath && imageMimeForPath(filePath)) imageSources.push(entry);
      } else if (/^https?:\/\//i.test(entry) && /\.(png|jpe?g|gif|webp|bmp|svg|avif|ico)(?:[?#].*)?$/i.test(entry)) {
        imageSources.push(entry);
      }
    }
    const absolutePaths = droppedPathCandidates(dt);
    const items = Array.from(dt.items || []);
    if (items.length) {
      for (const [index, item] of items.entries()) {
        if (item.kind !== "file") continue;
        const entry = typeof item.webkitGetAsEntry === "function" ? item.webkitGetAsEntry() : null;
        const file = item.getAsFile();
        if (entry && entry.isDirectory) {
          const dirPath = (file && file.path)
            || matchingDroppedPath(absolutePaths, entry.name, index)
            || entry.fullPath?.replace(/^\//, "")
            || entry.name;
          if (dirPath) pathEntries.push({ kind: "folder", name: entry.name || dirPath, path: dirPath });
          continue;
        }
        if (file && isImageFile(file)) {
          imageFiles.push(file);
        } else if (file) {
          pathEntries.push({
            kind: "file",
            name: file.name,
            path: file.path || matchingDroppedPath(absolutePaths, file.name, index) || file.name
          });
        }
      }
    } else {
      for (const [index, file] of Array.from(dt.files || []).entries()) {
        if (isImageFile(file)) imageFiles.push(file);
        else {
          pathEntries.push({
            kind: "file",
            name: file.name,
            path: file.path || matchingDroppedPath(absolutePaths, file.name, index) || file.name
          });
        }
      }
    }

    if (imageFiles.length && imageSources.length) {
      const imageFileNames = new Set(imageFiles.map((file) => String(file.name || "").toLowerCase()).filter(Boolean));
      for (let index = imageSources.length - 1; index >= 0; index--) {
        if (!/^file:/i.test(imageSources[index])) continue;
        if (imageFileNames.has(attachmentNameFromPath(fileUrlToPath(imageSources[index])).toLowerCase())) {
          imageSources.splice(index, 1);
        }
      }
    }

    const imagePathKeys = new Set(
      imageSources
        .filter((source) => /^file:/i.test(source))
        .map((source) => fileUrlToPath(source).toLowerCase())
        .filter(Boolean)
    );
    if (imagePathKeys.size) {
      for (let index = pathEntries.length - 1; index >= 0; index--) {
        if (imagePathKeys.has(String(pathEntries[index].path || "").toLowerCase())) pathEntries.splice(index, 1);
      }
    }

    const plain = String(dt.getData("text/plain") || "").trim();
    if (!imageFiles.length && !imageSources.length && !pathEntries.length) {
      const plain = absolutePaths[0] || "";
      if (plain && looksLikeAbsoluteDroppedPath(plain)) {
        pathEntries.push({ kind: "folder", name: plain.split(/[\\/]/).filter(Boolean).pop() || plain, path: plain });
      }
    }

    if (imageFiles.length) addImageFiles(imageFiles);
    if (imageSources.length) trackAttachmentTask(addImageSources(imageSources, { showFailure: true }));
    if (pathEntries.length) addPathAttachments(pathEntries);
    if (!imageFiles.length && !imageSources.length && !pathEntries.length && isAttachmentPlaceholder(plain)) {
      showToast(t("imageReadFailed"), "danger", 2400);
    }
    composer.focus();
  };
  for (const el of dropTargets) {
    el.addEventListener("dragover", (event) => {
      event.preventDefault();
      setDropActive(true);
    });
    el.addEventListener("dragleave", (event) => {
      if (!event.relatedTarget || !el.contains(event.relatedTarget)) setDropActive(false);
    });
    el.addEventListener("drop", handleFileOrFolderDrop);
  }

  $("searchInput").addEventListener("input", runSearch);
  $("searchInput").addEventListener("keydown", (event) => {
    const buttons = $$("#searchResults .search-result");
    if (event.key === "ArrowDown") {
      event.preventDefault();
      searchState.index = Math.min(searchState.index + 1, buttons.length - 1);
      updateSearchFocus();
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      searchState.index = Math.max(searchState.index - 1, 0);
      updateSearchFocus();
    } else if (event.key === "Enter") {
      event.preventDefault();
      activateSearchResult(searchState.results[searchState.index]);
    } else if (event.key === "Escape") {
      closeSearch();
    }
  });
  $("globalSearch").addEventListener("click", (event) => {
    if (event.target === $("globalSearch")) closeSearch();
  });

  document.addEventListener("keydown", (event) => {
    if (recordingShortcutId) {
      finishShortcutRecording(event);
      return;
    }
    if (event.key === "Escape") {
      if (!$("globalSearch").hidden) { closeSearch(); return; }
      if (!$("modalSettings").hidden) { $("modalSettings").hidden = true; return; }
      if (!$("modalProject").hidden) { $("modalProject").hidden = true; return; }
      closePopovers();
      $("convCtxMenu").hidden = true;
      $("fileCtxMenu").hidden = true;
      return;
    }
    if (!$("globalSearch").hidden) return;
    if (matchShortcut(event, getShortcut("search"))) {
      event.preventDefault();
      openSearch();
      return;
    }
    const actions = {
      newChat: () => newChat(),
      toggleLeft: () => $("app").classList.toggle("left-collapsed"),
      toggleRight: () => $("app").classList.toggle("right-collapsed"),
      settings: () => openSettings(),
      archive: () => archiveConversation(activeConv())
    };
    for (const [id, action] of Object.entries(actions)) {
      if (matchShortcut(event, getShortcut(id))) {
        event.preventDefault();
        action();
        return;
      }
    }
  }, true);
}

function openSettings(tab = null) {
  if (tab) state.activeSettingTab = tab;
  $("modalSettings").hidden = false;
  renderSettingsPane();
  loadSettingsFromServer();
  if (state.activeSettingTab === "models") loadModels().catch(() => {});
  if (state.activeSettingTab === "usage") loadHeatmap(state.heatmapRange).catch(() => {});
}

function boot() {
  loadLocalPrefs();
  ensureState();
  bindTooltipEvents();
  bindEvents();
  renderAll();
  setInterval(refreshLiveMetrics, 200);
  void bootstrap();
}

boot();


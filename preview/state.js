// Initial rich preview state for Pi Desktop (Nova-grade UI)

function buildHeatmapData(days) {
  const out = [];
  const end = new Date("2026-12-23T00:00:00");
  for (let i = days - 1; i >= 0; i--) {
    const d = new Date(end);
    d.setDate(end.getDate() - i);
    const iso = d.toISOString().slice(0, 10);
    const seed = (d.getDate() * 37 + (d.getMonth() + 1) * 19 + i * 7) % 100;
    const recentBoost = i < 75 ? 1 : 0.25;
    const active = seed * recentBoost;
    let level = 0;
    let tokens = 0;
    if (active > 72) { level = 4; tokens = 2400000 + seed * 18000; }
    else if (active > 52) { level = 3; tokens = 1100000 + seed * 12000; }
    else if (active > 34) { level = 2; tokens = 420000 + seed * 6000; }
    else if (active > 18) { level = 1; tokens = 120000 + seed * 2000; }
    const cacheRate = tokens > 0 ? 78 + (seed % 19) : 0;
    out.push({ date: iso, tokens, level, cacheRate });
  }
  return out;
}

export const initialState = {
  theme: "light",
  language: "zh-CN",
  sparkleEnabled: true,
  autoUpdate: true,
  version: "0.1.0-preview",
  codemodeEnabled: true,
  memlogEnabled: true,
  toolPreset: "default", // none | default | full
  mcpExposure: "codemode", // codemode | deferred | direct | hidden
  worktreeEnabled: false,
  projectSortMode: "manual", // manual | name | recent
  shortcuts: [
    { id: "newChat", label: "新建对话", keys: "Ctrl+N" },
    { id: "toggleLeft", label: "折叠/展开左侧栏", keys: "Ctrl+B" },
    { id: "toggleRight", label: "折叠/展开右侧栏", keys: "Ctrl+Alt+B" },
    { id: "search", label: "搜索对话与项目", keys: "Ctrl+K" },
    { id: "steer", label: "排队发送 (Follow-up)", keys: "Ctrl+Enter" },
    { id: "archive", label: "归档当前对话", keys: "Ctrl+Alt+A" },
    { id: "settings", label: "打开设置", keys: "Ctrl+," }
  ],
  authModes: ["始终授权", "Ask 确认", "Plan 只读"],
  authModeIndex: 0,
  models: [
    { id: "group/ds", name: "DeepSeek (group/ds)", provider: "magpie", baseUrl: "http://127.0.0.1:3425/v1", api: "openai", efforts: ["低", "中", "高", "极高"], effortIdx: 3 },
    { id: "claude-sonnet-4.6", name: "Claude Sonnet 4.6", provider: "magpie", baseUrl: "http://127.0.0.1:3425/v1", api: "anthropic", efforts: ["低", "中", "高"], effortIdx: 2 },
    { id: "gpt-5.4", name: "GPT-5.4", provider: "magpie", baseUrl: "http://127.0.0.1:3425/v1", api: "openai", efforts: ["低", "中", "高"], effortIdx: 1 },
    { id: "gpt-4o-mini", name: "GPT-4o mini", provider: "openai", baseUrl: "https://api.openai.com/v1", api: "openai", efforts: [], effortIdx: 0 }
  ],
  modelIndex: 0,
  rightTab: "files",
  activeSettingTab: "models",
  heatmapRange: "total", // 7 | 30 | 90 | total
  heatmapData: buildHeatmapData(364),
  isRunning: false,
  queue: [],
  selectedSkills: [],
  allSkills: [
    { id: "project-guide", desc: "源码导学与调用链分析" },
    { id: "workers-best-practices", desc: "Cloudflare Workers 生产最佳实践" },
    { id: "reverse-engineering", desc: "二进制静态分析与抓包取证" },
    { id: "web-perf", desc: "Core Web Vitals 性能诊断" },
    { id: "great-resume", desc: "技术经历与项目亮点重构" },
    { id: "cf-cli", desc: "Cloudflare 官方 CLI 自动化" }
  ],
  slashCommands: [
    { cmd: "/compact", desc: "压缩当前会话上下文" },
    { cmd: "/fork", desc: "从当前节点创建分支会话" },
    { cmd: "/clear", desc: "清空当前对话视图" },
    { cmd: "/dream", desc: "触发 memlog 睡眠期记忆巩固" }
  ],
  extSubTab: "extensions", // mcp | extensions | skills
  extensions: [
    { id: "magpie-mcp-resilience", scope: "全局", path: "C:\\Users\\trevv\\.pi\\agent\\extensions\\magpie-mcp-resilience.js", enabled: true },
    { id: "never-stop", scope: "全局", path: "C:\\Users\\trevv\\.pi\\agent\\extensions\\never-stop.ts", enabled: true },
    { id: "pi-purge", scope: "全局", path: "C:\\Users\\trevv\\.pi\\agent\\npm\\node_modules\\pi-purge\\extensions\\pi-purge.ts", enabled: true }
  ],
  mcpServers: [
    { id: "memlog", scope: "全局", tools: 5, enabled: true },
    { id: "github", scope: "全局", tools: 42, enabled: true },
    { id: "cloudflare", scope: "项目", tools: 18, enabled: true }
  ],
  projects: [
    { id: "p1", name: "memlog", path: "D:\\用户\\trevv\\桌面\\memlog" },
    { id: "p2", name: "pi-desktop", path: "D:\\用户\\trevv\\桌面\\pi-desktop" },
    { id: "p3", name: "nova", path: "D:\\用户\\trevv\\桌面\\nova" }
  ],
  conversations: [
    {
      id: "c1",
      title: "memlog L2 原始日志与中文分词评测",
      projectId: "p1",
      pinned: true,
      contextPct: 24,
      contextBreakdown: [
        { label: "消息", pct: 68.4, color: "#1084fe" },
        { label: "工具", pct: 16.2, color: "#009957" },
        { label: "系统提示词", pct: 6.8, color: "#8b5cf6" },
        { label: "技能", pct: 4.5, color: "#f59e0b" },
        { label: "记忆 (memlog)", pct: 3.1, color: "#06b6d4" },
        { label: "其他", pct: 1.0, color: "#9ca3af" }
      ],
      cacheHit: 93,
      metrics: { ttft: "1.4s", tps: "195 token/s", totalTok: "4.3M tok", cache: "93%" },
      turns: [
        {
          id: "t1",
          anchor: "阶段 1 · 编译原生 memlog.exe 并验证 17 条 Eval 基准",
          duration: "共执行 12 秒",
          user: "帮我编译原生 memlog.exe，并跑一遍 17 条中文与代码混合检索评测。",
          thinking: "先用 ae.exe build 生成 Windows x86-64 原生二进制，再运行 memlog.exe eval 检查 Recall@5、MRR 与 stale_accuracy。",
          tools: [
            { ok: true, cmd: "ae.exe build src\\main.ae -o memlog.exe", time: "9.8s" },
            { ok: true, cmd: ".\\memlog.exe eval", time: "0.4s" }
          ],
          reply: `### 原生构建与评测结论\n原生 **memlog.exe** 编译通过，17 条中英文混合基准用例全部达标：\n- **Recall@5**：\`0.9608\`，**Recall@10**：\`1.0000\`\n- **MRR**：\`0.9706\`，**stale_accuracy**：\`1.0000\`\n\`\`\`powershell\nae.exe build src\\main.ae -o memlog.exe\n.\\memlog.exe eval\n\`\`\``
        },
        {
          id: "t2",
          anchor: "阶段 2 · 采集本机 20,427 条真实 pi 会话并运行睡眠巩固",
          duration: "共执行 1 分 07 秒",
          user: "采集我本机 ~/.pi/agent/sessions 里的真实会话，再测一下浅层睡眠。",
          thinking: "已发现 sleep_strip_quotes 对中文路径使用了字节 slice(0,1)，改为 starts_with/ends_with 后重编复测。",
          tools: [
            { ok: true, cmd: ".\\memlog.exe ingest --source ~\\.pi\\agent\\sessions", time: "54s" },
            { ok: false, cmd: ".\\memlog.exe sleep --mode shallow (修复前 UTF-8 切片越界)", time: "0.2s" },
            { ok: true, cmd: ".\\memlog.exe sleep --mode shallow (indexed=20428 stale=2439)", time: "11s" }
          ],
          reply: "已完成 `20,427` 条真实历史事件增量采集，并修复了中文路径 UTF-8 切片边界问题。浅层睡眠共索引 `20,428` 条事件，自动标脏 `2,439` 条文件已变更的过时记录。"
        }
      ]
    },
    {
      id: "c2",
      title: "Pi Desktop MyGo 原生 UI 交互规范",
      projectId: "p2",
      pinned: true,
      contextPct: 14,
      contextBreakdown: [
        { label: "消息", pct: 79.5, color: "#1084fe" },
        { label: "工具", pct: 13.6, color: "#009957" },
        { label: "系统提示词", pct: 3.7, color: "#8b5cf6" },
        { label: "技能", pct: 3.2, color: "#f59e0b" },
        { label: "记忆 (memlog)", pct: 0.0, color: "#06b6d4" },
        { label: "其他", pct: 0.0, color: "#9ca3af" }
      ],
      cacheHit: 95,
      metrics: { ttft: "1.1s", tps: "218 token/s", totalTok: "1.8M tok", cache: "95%" },
      turns: [
        {
          id: "t3",
          anchor: "阶段 1 · 对齐 Nova 设计 Token 与三栏布局",
          duration: "共执行 28 秒",
          user: "按照 Nova 风格先做一个可交互预览页，包含排队队列、魔法棒 Skills 和蓝色热力图。",
          thinking: "提取 Nova 的 #fcfcfc 画布、#1084fe 强调蓝与 24px 圆角规范，构建三栏可折叠界面与交互状态机。",
          tools: [
            { ok: true, cmd: "read_file D:\\用户\\trevv\\桌面\\nova\\web\\styles.css", time: "0.1s" }
          ],
          reply: "已生成高保真可交互预览页，你可以直接测试左右折叠、排队队列（编辑/插队/删除）、魔法棒多选 Skills、上下文圆环、右侧执行轨迹与设置页 7/30/90/总计热力图。"
        }
      ]
    },
    {
      id: "c3",
      title: "排查 Windows Job Object 子进程清理",
      projectId: "p2",
      pinned: false,
      contextPct: 9,
      contextBreakdown: [
        { label: "消息", pct: 82.0, color: "#1084fe" },
        { label: "工具", pct: 10.0, color: "#009957" },
        { label: "系统提示词", pct: 8.0, color: "#8b5cf6" }
      ],
      cacheHit: 89,
      metrics: { ttft: "1.6s", tps: "174 token/s", totalTok: "620K tok", cache: "89%" },
      turns: []
    }
  ],
  activeConvId: "c1",
  files: [
    {
      path: "src/sleep.ae",
      diff: `@@ -127,9 +127,9 @@ fn sleep_strip_quotes(text: &string) -> string {\n   if size >= 2 {\n-    let first = slice(value, 0, 1);\n-    let last = slice(value, size - 1, size);\n-    if (first == "\\"" && last == "\\"") {\n+    let is_double = starts_with(value, "\\"") && ends_with(value, "\\"");\n+    let is_single = starts_with(value, "'") && ends_with(value, "'");\n+    if is_double || is_single {\n       value = trim(slice(value, 1, size - 1));\n     }\n   }`
    },
    {
      path: "src/tokenizer.ae",
      diff: `@@ -52,4 +52,6 @@ pub fn tokenize_text(text: string) -> Vec[string] {\n+  // CJK Bigram + Trigram sliding window\n+  // English camelCase + snake_case split\n   var tokens: Vec[string] = Vec[];`
    },
    {
      path: "eval/golden.jsonl",
      diff: `@@ -1,2 +1,3 @@\n {"id":"q01","category":"cn_fuzzy","query":"中文分词方案"}\n+{"id":"q17","category":"stale_file","query":"sleep 中文路径切片"}`
    }
  ],
  activeFilePath: "src/sleep.ae"
};

// The rich fixture above is a design preview only. Real app boots must start
// from an empty dataset so missing backend data can never masquerade as real
// conversations, models or files. Opt in with `?demo=1` for UI work.
const demoMode = typeof window !== "undefined"
  && new URLSearchParams(window.location.search).get("demo") === "1";
if (!demoMode) {
  initialState.projects = [];
  initialState.conversations = [];
  initialState.models = [];
  initialState.heatmapData = [];
  initialState.allSkills = [];
  initialState.extensions = [];
  initialState.mcpServers = [];
  initialState.files = [];
  initialState.activeConvId = null;
  initialState.activeFilePath = "";
}

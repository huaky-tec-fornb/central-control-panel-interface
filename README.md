# 中控面板 / Central Control Panel

跨设备 UDP 中控面板，双击即用。左侧区域列表 + 右侧控制按钮的二级布局，支持可视化编辑，无需编程即可配置。

A cross-platform UDP control panel — double-click to run. Two-level layout with a region sidebar and control buttons on the right. Visual editing, no coding required.

## 快速开始 / Quick Start

1. 双击 `ccp-interface`（Windows 双击 `ccp-interface.exe`）
2. 浏览器自动打开 `http://localhost:8080`
3. Pad 上打开终端显示的局域网地址即可使用

---

1. Double-click `ccp-interface` (on Windows, `ccp-interface.exe`)
2. Browser opens automatically at `http://localhost:8080`
3. On a tablet, use the LAN address shown in the terminal

## 项目结构 / Project Structure

```
├── main.go              # Go 服务端（HTTP + UDP proxy，纯标准库）
│                        # Go server (HTTP + UDP proxy, stdlib only)
├── go.mod
├── build.sh             # 跨平台编译脚本 / Cross-platform build script
├── socket_unix.go       # Unix socket 选项（端口重用） / Unix socket options (port reuse)
├── socket_windows.go    # Windows socket 选项 / Windows socket options
├── .gitignore
└── web/                 # 前端文件（可直接编辑） / Frontend files (editable without recompiling)
    ├── index.html       # 页面结构 / Page structure
    ├── style.css        # 样式（顶部 DESIGN TOKENS 改配色） / Styles (edit DESIGN TOKENS to change colors)
    ├── app.js           # 前端逻辑 / Frontend logic
    └── config.json      # 面板配置（自动维护，也可手动编辑） / Panel config (auto-maintained, can edit manually)
```

## 编译 / Build

```bash
# 仅当前平台 / Current platform only
go build -o ccp-interface .

# 一次性编译 macOS + Windows / Build all platforms at once
./build.sh
```

输出在 `build/` 目录下，每个平台自带 `web/` 文件夹。

Output is in `build/`, each platform includes the `web/` folder.

## 使用方式 / Usage

### 日常使用 / Daily Use
- 点击左侧区域 → 右侧显示该区域的按钮 / Click a region on the left → buttons appear on the right
- 点击按钮 → 发送 UDP 命令 / Click a button → sends the UDP command
- ⚙ 图标在右上角，点击进入编辑模式 / ⚙ icon in the top-right corner enters edit mode

### 编辑模式 / Edit Mode
- 点击右上角 ⚙ 进入编辑模式（齿轮变绿 ✓） / Click ⚙ to enter edit mode (gear turns green ✓)
- **添加区域**：左侧底部「+ 添加区域」→ 填名称、IP、端口 / **Add region**: click "+ Add Region" at the bottom of the sidebar → fill in name, IP, port
- **添加按钮**：右侧底部「+ 添加按钮」→ 填名称、命令 / **Add button**: click "+ Add Button" at the bottom → fill in label, command
- **编辑/删除**：每个区域和按钮旁的 ✎ ✕ 图标 / **Edit/Delete**: ✎ ✕ icons next to each region and button
- **红色按钮**：勾选「红色背景」，适合危险操作 / **Red button**: check "Red background" for dangerous operations
- **占位按钮**：勾选「占位（不触发功能）」，纯装饰 / **Placeholder button**: check "Placeholder (no action)" for decoration only
- **修改标题**：编辑模式下点击标题文字即可修改 / **Edit title**: click the title text in edit mode
- 修改后自动保存到 `config.json` / Changes auto-save to `config.json`

### 按钮布局 / Button Layout
- PC 上右侧按钮两列网格排列 / On desktop, buttons are in a 2-column grid
- Pad/手机上自动变单列 / On tablet/mobile, they collapse to a single column

## config.json 格式 / config.json Format

```json
{
  "groups": [
    {
      "name": "会议室 A",
      "ip": "192.168.1.50",
      "port": 8888,
      "controls": [
        { "type": "button", "label": "投影仪开", "cmd": "proj:power:on" },
        { "type": "button", "label": "投影仪关", "cmd": "proj:power:off", "danger": true },
        { "type": "button", "label": "", "placeholder": true }
      ]
    }
  ]
}
```

| 字段 / Field | 说明 / Description |
|------|------|
| `name` | 区域名称 / Region name |
| `ip` / `port` | UDP 目标 / UDP target |
| `label` | 按钮显示文字（占位时可留空） / Button label (can be empty for placeholders) |
| `cmd` | 发送的 UDP 命令 / UDP command to send |
| `danger` | `true` 显示红色背景 / `true` shows red background |
| `placeholder` | `true` 不触发 UDP，虚线边框占位 / `true` no UDP, dashed border placeholder |

## 技术细节 / Technical Details

- **后端 / Backend**：Go 标准库，零外部依赖。HTTP Server + UDP Socket / Go stdlib, zero external dependencies
- **前端 / Frontend**：原生 HTML/CSS/JS，无框架，零构建步骤 / Vanilla HTML/CSS/JS, no framework, zero build steps
- **端口重用 / Port reuse**：`SO_REUSEADDR` 确保关闭后可立即重启 / ensures immediate restart after shutdown
- **优雅退出 / Graceful shutdown**：SIGINT/SIGTERM/SIGHUP 信号处理，端口立即释放 / signal handling, port released immediately
- **实时预览 / Live reload**：编辑 web/ 下文件后浏览器自动刷新 / browser auto-refreshes when files under web/ are edited
- **长运行稳定 / Long-running stability**：Go HTTP Server，无内存泄漏，适合长期运行 / no memory leaks, suitable for long-running deployments

## 分发 / Distribution

将对应平台的 `ccp-interface` + `web/` 文件夹打包给对方，解压双击即可。接收方不需要安装 Go、Python 或任何依赖。

Package the platform-specific `ccp-interface` + `web/` folder, unzip and double-click. The recipient does not need Go, Python, or any dependencies installed.

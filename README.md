# 中控面板 (Central Control Panel)

跨设备 UDP 中控面板，双击即用。左侧区域列表 + 右侧控制按钮的二级布局，支持可视化编辑，无需编程即可配置。

## 快速开始

1. 双击 `ccp-interface`（Windows 双击 `ccp-interface.exe`）
2. 浏览器自动打开 `http://localhost:8080`
3. Pad 上打开终端显示的局域网地址即可使用

## 项目结构

```
├── main.go              # Go 服务端（HTTP + UDP proxy，纯标准库）
├── go.mod
├── build.sh             # 跨平台编译脚本
├── socket_unix.go       # Unix socket 选项（端口重用）
├── socket_windows.go    # Windows socket 选项
├── .gitignore
└── web/                 # 前端文件（可直接编辑）
    ├── index.html       # 页面结构
    ├── style.css        # 样式（顶部 DESIGN TOKENS 改配色）
    ├── app.js           # 前端逻辑
    └── config.json      # 面板配置（自动维护，也可手动编辑）
```

## 编译

```bash
# 仅当前平台
go build -o ccp-interface .

# 一次性编译 macOS + Windows
./build.sh
```

输出在 `build/` 目录下，每个平台自带 `web/` 文件夹。

## 使用方式

### 日常使用
- 点击左侧区域 → 右侧显示该区域的按钮
- 点击按钮 → 发送 UDP 命令
- ⚙ 图标在右上角，点击进入编辑模式

### 编辑模式
- 点击右上角 ⚙ 进入编辑模式（齿轮变绿 ✓）
- **添加区域**：左侧底部「+ 添加区域」→ 填名称、IP、端口
- **添加按钮**：右侧底部「+ 添加按钮」→ 填名称、命令
- **编辑/删除**：每个区域和按钮旁的 ✎ ✕ 图标
- **红色按钮**：勾选「红色背景」，适合危险操作
- **占位按钮**：勾选「占位（不触发功能）」，纯装饰
- **修改标题**：编辑模式下点击标题文字即可修改
- 修改后自动保存到 `config.json`

### 按钮布局
- PC 上右侧按钮两列网格排列
- Pad/手机上自动变单列

## config.json 格式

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

| 字段 | 说明 |
|------|------|
| `name` | 区域名称 |
| `ip` / `port` | UDP 目标 |
| `label` | 按钮显示文字（占位时可留空） |
| `cmd` | 发送的 UDP 命令 |
| `danger` | `true` 显示红色背景 |
| `placeholder` | `true` 不触发 UDP，虚线边框占位 |

## 技术细节

- **后端**：Go 标准库，零外部依赖。HTTP Server + UDP Socket
- **前端**：原生 HTML/CSS/JS，无框架，零构建步骤
- **端口重用**：`SO_REUSEADDR` 确保关闭后可立即重启
- **优雅退出**：SIGINT/SIGTERM/SIGHUP 信号处理，端口立即释放
- **实时预览**：编辑 web/ 下文件后浏览器自动刷新
- **长运行稳定**：Go HTTP Server，无内存泄漏，适合长期运行

## 分发

将对应平台的 `ccp-interface` + `web/` 文件夹打包给对方，解压双击即可。接收方不需要安装 Go、Python 或任何依赖。

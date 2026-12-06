# LOL-tool / GameHub (多游戏智能助手 & 桌面效率工具箱 v2.2.0)

<p align="center">
  <img src="https://img.shields.io/badge/Version-v2.2.0-gold?style=for-the-badge" alt="Version">
  <img src="https://img.shields.io/badge/Branch-release%2F2.0--games-blueviolet?style=for-the-badge" alt="Branch">
  <img src="https://img.shields.io/badge/Stack-Go%201.25%20%7C%20React%2019%20%7C%20SQLite-blue?style=for-the-badge" alt="Tech Stack">
  <img src="https://img.shields.io/badge/GUI-Wails%20v2-emerald?style=for-the-badge" alt="Wails">
  <img src="https://img.shields.io/badge/Package-~9.1MB%20(UPX)-purple?style=for-the-badge" alt="Size">
  <img src="https://img.shields.io/badge/Anti--Ban-100%25%20Zero--Injection-brightgreen?style=for-the-badge" alt="Anti-Ban">
  <img src="https://img.shields.io/badge/License-MIT-orange?style=for-the-badge" alt="License">
</p>

<p align="center">
  <b>轻巧 · 丝滑 · 零注入 · 集英雄联盟深度辅助、多游戏工作空间、专业实时变声器、快捷截图贴图与常用开发小工具于一体的桌面伴侣</b>
</p>

<p align="center">
  <b>🌐 语言 / Language:</b> <a href="README.md"><b>中文说明文档</b></a> | <a href="README_EN.md"><b>English Documentation</b></a>
</p>

---

## 📖 项目简介

**LOL-tool (GameHub v2.2.0)** 基于 **Wails v2 (Go 1.25) + React 19 + TypeScript + Tailwind CSS v4 + SQLite** 构建，最初专为英雄联盟大乱斗与排位打造，如今已全面进化为**多游戏工作空间 + 全局桌面工具箱**：

- **100% 零内存注入**：英雄联盟模块完全基于 Riot 官方 LCU REST API / WebSocket 事件总线，不注入游戏进程、不修改内存，兼容 Vanguard。
- **单文件便携运行**：内置本地 SQLite 配置与数据库（`%APPDATA%\lol-helper\app_data.db`）及免下载 VB-Cable 虚拟声卡驱动包，经 UPX 压缩后单文件仅 **~9.1 MB**。
- **多主题 & 双语热切换**：支持 8 套深浅主题（Titanium / Hextech / Aurora / Arcane / Crimson / Azure / Iris / Slate White）、全局字号缩放与中英文实时切换。

---

## ✨ 核心功能全览

### 一、⚔️ 英雄联盟 (League of Legends) 工作空间

#### 1. 核心自动化与大乱斗秒抢
- **自动接受对局 (ReadyCheck)**：支持 0ms / 800ms / 1800ms 拟人延迟自由调节。
- **智能人数排队 (Smart Queue)**：支持设定目标人数（不限 / 单排 ~ 五黑），全员就绪后自动开排。
- **自动跳过荣誉 & 再来一局**：赛后跳过结算动画并自动将整支开黑车队带回组队房间。
- **大乱斗本命英雄毫秒级秒抢 (ARAM Bench Auto-Swap)**：
  - LCU WebSocket 瞬时监听 + 250ms 兜底重试，默认开启 **「自动秒换」** 模式（也可切换「仅提示」）。
  - 支持**拖拽自由调整优先级**与**一键置顶 #1**，备选池出现更高优先级本命英雄自动秒换。

#### 2. 6 档战力先知 & 海克斯复合赛马雷达
- 进入选人/对局自动并发分析全场 10 人近期战绩，输出 **S+ / S / A / B / C / D** 六档战力评级与 5 大支柱指标（团队伤害/承伤/治疗占比、守护者出装时长感知、连败红温熔断、五杀/拆塔高光、胜率与段位）。
- **战力独立单查 & 玩家备注**：支持按 Riot ID 穿透单查，支持给玩家打标签备注（大腿 / 坑货 / 喷子 / 挂机），本地 SQLite 持久化。
- **受控战报发送**：绝不自动刷屏；支持选人界面直发或局内一键复制到剪贴板。

#### 3. 好友聊天、摸鱼视频与局内体验
- **应用内好友聊天**：实时双向收发 LCU 好友消息、未读角标、一键邀请进房、消息提示音与开关控制。
- **阵亡摸鱼视频播放器**：阵亡后自动弹出本地随机视频或网页独立小窗（抖音 / B站 / 爱奇艺），支持复活倒计时与复活自动关闭。
- **今日战绩 & 防红温冷静锁**：实时统计今日胜负/连胜/连败，达到连败阈值自动提醒或暂停排队。
- **局内超窄悬浮胶囊 HUD & 高光音效包**：支持一键折叠为置顶迷你条，支持一血/多杀/抢龙音效。

---

### 二、🎮 多游戏扩展工作空间 (Multi-Game Hub)

左侧顶部下拉菜单可随时切换不同游戏工作空间，并自动检测本机正在运行的游戏：

| 工作空间 | 核心能力 |
| :--- | :--- |
| **🏠 游戏总览 (Hub Overview)** | 自动识别运行中的游戏进程、按需启用/隐藏游戏模块、全局工具快捷入口 |
| **🪂 PUBG 绝地求生** | 生涯战绩查询、`GameUserSettings.ini` 灵敏度与画质配置多方案备份/还原 |
| **🔫 CS2 反恐精英 2** | 本地 GSI 实时战况接收（KDA/血量/回合/武器）、阵亡联动摸鱼视频、准星代码库管理 |
| **🛡️ OW2 守望先锋 2** | 战网玩家生涯战绩查询、英雄克制关系速查 |
| **📦 单机游戏中心** | Mod 账本与一键启停、游戏存档快照备份与回滚、游戏笔记与目录快速打开 |

---

### 三、🧰 全局通用桌面工具 (Global Tools)

无论当前处于哪个游戏工作空间，左侧「全局通用工具」区随时可用：

#### 1. 🔧 常用小工具箱 (v2.2.0 新增)
一站式集成日常高频开发与实用工具，无需再切浏览器找工具网站：
- **MD5 / 加密编解码**：
  - 实时计算 **MD5**（32位小写 / 32位大写 / 16位小写 / 16位大写）、**SHA-1**、**SHA-256**、**SHA-512**、**HMAC-SHA256**
  - **AES-256-GCM** 口令对称加密/解密
  - **Base64 / URL / Unicode** 双向编解码 + **JWT Token** Header/Payload 解析
- **Unix 时间转换**：
  - 实时跳动 10 位秒 / 13 位毫秒时间戳（支持暂停/一键复制）
  - 时间戳 ↔ 本地北京时间 / UTC / ISO 互转（自动识别秒/毫秒），内置快捷偏移按钮与相对时间差
- **JSON 格式化**：
  - 一键美化（2/4 空格切换）、压缩单行、按 Key 排序、字符串转义/去转义、语法校验与体积统计
- **IP 归属地查询（支持 IP138）**：
  - 支持一键查本机公网 IP、输入任意 IPv4 或域名（自动 DNS 解析）查询国家/省市/运营商
  - 支持填入 **IP138 官方 Token** 直连 `api.ip138.com`；留空自动使用内置国内高速库，并附带 IP138 详情页直达与查询历史
- **实用生成器**：UUID v4 批量生成、高强度随机密码生成、HEX ↔ RGB 颜色选择器与色块预览

#### 2. 🎙️ 专业级实时变声器 & 开黑语音包
- **Signalsmith Stretch (C++ WASM 频谱相位声码器)**：
  - 音调（Pitch）与声道共振峰（Formant）独立调节，支持胸腔低频切除、空间混响、三段人声 EQ，内置自然女声 / 清甜少女 / 元气萝莉 / 磁性大叔 / 暗裔恶魔 / 赛博机器人 / 战术对讲机等预设。
  - 支持 6 秒录音循环 A/B 调音对比，切换标签页后台不断流。
- **Go 原生 Windows 驱动直通 (`winmm.dll` waveOut)**：
  - 内置免费 **VB-Cable 虚拟声卡驱动**，支持一键弹窗安装。
  - 独创本地 WebSocket + Go `waveOut` 直通 `CABLE Input`（彻底绕过 WebView2 `setSinkId` 失效问题），耳返与虚拟麦完全独立分流，带实时推流包数/虚拟麦音量监控、+7.5dB 防爆音软限幅及一键发送测试扫频。
- **开黑语音包 (Soundboard)**：内置 6 款趣味音效，支持导入本地 `.mp3 / .wav` 音频直发给游戏队友。

#### 3. 📷 快捷截图与贴图
- 全局快捷键（默认 `Alt+A`，支持自定义）随时唤起区域截屏、画笔/矩形/箭头/文字标注、复制到剪贴板、保存本地或**置顶贴图悬浮在屏幕最上层**。

#### 4. ❤️ 桌面伴侣 & 护眼守护
- 对局感知护眼/喝水提醒、防熬夜时间与局数守护、支持 **「打完本局 60 秒自动关机」**（可一键取消）。

---

### 四、💻 隐藏终端、云端攻略与双渠道更新
- **设置中心隐藏终端 (`lolsh >`)**：内置 20+ 常用状态/诊断指令、GitCode 云端 Markdown 攻略实时阅读器（含海克斯大乱斗攻略）与隐藏烟花彩蛋。
- **GitCode + GitHub 双渠道检测更新**：国内直连无需代理即可在线检测与下载更新。

---

## 📸 经典界面预览

<div align="center">
  <table border="0">
    <tr>
      <td align="center" width="50%">
        <b>⚡ 自动化控制与实时双语运行日志</b><br/><br/>
        <img src="docs/images/preview-automation.png" alt="Automation Preview" width="380" />
      </td>
      <td align="center" width="50%">
        <b>🐎 对局马匹雷达与海克斯战绩诊断</b><br/><br/>
        <img src="docs/images/preview-horse-radar.png" alt="Horse Radar Preview" width="380" />
      </td>
    </tr>
  </table>
</div>

---

## 🚀 快速使用指南

### 方式一：直接运行成品（推荐）
- **国内直连下载**：[GitCode Releases](https://gitcode.com/mengjio007/lol-tool/releases)
- **GitHub 官方下载**：[GitHub Releases](https://github.com/mengjio007/LOL-tool/releases/latest)

下载单文件 `lol-helper-v2.2.0.exe` 后直接双击运行即可，免安装、自动识别游戏客户端。

### 方式二：从源码编译

#### 环境要求
- [Go](https://go.dev/) 1.25+
- [Node.js](https://nodejs.org/) 20+
- [Wails CLI v2](https://wails.io/)：`go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- [UPX](https://upx.github.io/)（可选，用于体积压缩）

#### 编译步骤
```powershell
# 1. 克隆仓库并切换到 2.0-games 分支
git clone git@github.com:mengjio007/LOL-tool.git
cd LOL-tool
git checkout release/2.0-games

# 2. 安装前端依赖
cd frontend
npm install
cd ..

# 3. 编译生产版本
wails build -clean -o lol-helper-v2.2.0.exe

# 4. （可选）UPX 极限压缩
upx -9 -f --compress-icons=0 build\bin\lol-helper-v2.2.0.exe
```

---

## 🛠️ 技术栈与核心架构

| 层次 | 技术选型 | 说明 |
| :--- | :--- | :--- |
| **桌面框架** | [Wails v2](https://wails.io/) | Go + WebView2 原生高性能桌面容器 |
| **后端服务** | [Go 1.25](https://go.dev/) | LCU 通信、Win32 `winmm.dll` 音频直通、截屏与热键、多游戏 GSI/存档引擎、加密与 IP 查询 |
| **本地存储** | SQLite (`modernc.org/sqlite`) | 纯 Go 无 CGO SQLite，持久化配置、玩家备注、Mod 账本、准星库与视频记录 |
| **前端界面** | [React 19](https://react.dev/) + [TypeScript](https://www.typescriptlang.org/) + [Vite 8](https://vitejs.dev/) | 强类型组件架构，Tailwind CSS v4 多主题系统 |
| **实时音频 DSP** | [Signalsmith Stretch](https://github.com/Signalsmith-Audio/signalsmith-stretch) (WASM) | 专业频谱相位声码器，音调与声道共振峰分离 |
| **二进制压缩** | [UPX 5](https://upx.github.io/) | 无损 PE 压缩（~20.6 MB → ~9.1 MB） |

---

## ⚖️ 免责声明 (Disclaimer)

1. 本项目为开源桌面辅助与效率工具，仅调用游戏客户端公开本地接口（如 Riot LCU API、CS2 GSI 等），**不包含任何内存注入、反汇编篡改、外挂脚本或破坏竞技公平性的功能**。
2. 请合理合法使用本工具，共同维护良好的游戏环境。
3. League of Legends、PUBG、CS2、Overwatch 2 等商标均归各自版权方所有，本项目与任何游戏厂商无官方关联。

---

## 📄 开源许可证

本项目遵循 [MIT License](LICENSE) 开源协议。

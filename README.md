# tbase

本地优先的个人知识库：无限级目录树 + 单栏即时渲染写作，用 **Go + [Viva](https://vivaui.dev)** 直接经 Direct3D 绘制，**没有 Electron、没有内嵌浏览器、没有 JavaScript**，单个 exe 约 12 MB。

![主界面](docs/screenshot-note.png)

## 为什么是 Go + Viva

| 方案 | 结论 |
| --- | --- |
| Rust + egui | 需要先装 rustup + mingw 链接器（约 800 MB）才能出第一个窗口，富文本排版与中文 IME 都要自研 |
| Go + lxn/walk（Win32 原生控件） | 试做过一版，能跑，但系统控件的观感受限，且 RichEdit 的富文本排版难以做到现代观感 |
| **Go + Viva** | 纯 Go 单 exe、GPU 矢量绘制、原生窗口与 IME、内置 116 个组件，最终选用 |

## 功能

- **布局**：自绘标题栏——应用图标在最上方（默认图标 `appicon.png`，可自行替换），右上角只有搜索与主题切换；左侧 40px 图标轨（目录 / 日历 / 标签）切换导航面板，点轨道空白收起；目录与编辑区之间的分隔线可拖动调宽，鼠标移上去变成左右箭头；右侧图标轨切换大纲
- **文档视图统一成两行**：第一行是「图标 + 标题」（点图标换图标），第二行是「类型 · 创建时间 · 更新时间 · 自定义标签（带 × ）· ＋标签」；笔记右侧另有编辑/保存图标
- **打开内容按类型**：笔记是即时渲染编辑器；文档（Word/Excel/PPT/PDF）统一显示**下划线地址 + 目录**——地址点一下用系统程序打开，目录列出章节，不在应用内铺全文；链接同样给下划线地址
- **多标签页**：打开的笔记/文档并列成标签，可单独关闭；标签栏最左有「关闭其他」图标（只留当前）
- **目录树**：无限分级；**拖拽即可移动与排序**（拖到目录＝移入，拖到文件＝插到其前）；选中某行后它的右端才出现 `＋`（新建子项）与 `🗑`（删除），未选中时行内保持干净；**双击行内直接改名**（不弹窗，✓ 确认；点其他任何地方＝取消）；**点行首图标直接换图标**（内置 40 个矢量图标，按「文件 / 符号 / 生活 / 杂项」分类，可滚动挑选）；右键菜单含其余操作
- **三类节点**：新建对话框里选 **笔记**（Markdown）/ **文件**（Word、Excel、PPT、PDF，可选复制进库或仅引用）/ **链接**（网页地址）
- **即时渲染编辑**：整篇保持渲染态，点哪块哪块变成 Markdown 源码，块下方立刻显示渲染结果（单栏所见即所得）
- **标签**：在编辑区标题下方直接增减——自定义标签的胶囊内带 `×` 可即时删除，末尾是 `＋标签`；自动标签（笔记/创建/更新）不可改。侧栏标签面板**可多选，取交集过滤**
- **日历**：按月浏览，点击日期筛选当天创建或修改的所有节点；每天显示条目数
- **双向链接**：正文写 `[[笔记名]]`（全角的 `【【】】` 也认），渲染成可点的胶囊（与「链接到」同款底色，点击跳转；缺失目标红框 ✗，点击转去搜索）；同名笔记用 `[[目录/笔记]]` 区分（先按当前笔记所在目录找，再按全库路径找），目标不存在时胶囊带红色 ✗，「链接到」里也标红。键入 `[[` 会弹出候选（笔记与目录、可按名字或路径过滤，首位是「新建笔记」），↑↓ 选择、Tab 或回车补全
- **文档预览**：只列结构——Word 按标题样式/编号列出章节层级，Excel 列出全部工作表，PPT 按页列出标题；PDF 交给系统默认阅读器，应用内只给地址。正文仍由纯 Go 解析器抽取，供全文检索
- **全文检索**：标题、笔记正文、链接目标、Office 抽取正文
- **大纲面板**：工具栏「大纲」列出当前笔记的标题树，点标题直接跳到该段
- **密码与加密**：新建时设置密码（scrypt 校验），可选 AES-256-GCM 密文落盘；右上角齿轮打开**设置**（左侧按功能分为「知识库 / 安全 / 关于」，后续云同步等也放这里），安全页可**修改密码**（加密库会先全部重加密再换密钥，失败不留半新半旧）
- **深浅色主题**：启动时跟随 Windows 应用主题，工具栏 ☾/☀ 可随时切换

| | |
| --- | --- |
| ![标签与反链](docs/screenshot-backlinks.png) | ![日历筛选](docs/screenshot-calendar.png) |
| ![右键菜单](docs/screenshot-menu.png) | ![搜索与标签过滤](docs/screenshot-search.png) |
| ![文档目录预览](docs/screenshot-doc.png) | ![PDF 交系统打开](docs/screenshot-pdf.png) |

主题默认跟随 Windows，工具栏 ☀/☾ 可随时切换：

![浅色主题](docs/screenshot-light.png)

## 存储格式

知识库就是你选定的那个目录，没有私有数据库：

```
我的知识库/
├── tbase.json              # 设置、salt、图标、排序、标签
├── 工作笔记/
│   ├── 项目 A/
│   │   └── 需求记录.md      # 笔记就是普通 Markdown
│   └── 会议纪要.md
├── 项目主页.link            # 链接节点：{"kind":"url","target":"https://…"}
├── 季度汇报.doc             # 文档节点：{"name":"…","kind":"copied|external","path":"…"}
├── files/                  # 选择「复制进库」时文档的实体
└── 欢迎使用 tbase.md
```

- 笔记可以被任何 Markdown 编辑器、Git、云盘直接读写
- 加密模式（新建时勾选）下，笔记为 `*.mdenc`、链接与文档描述为密文，密钥由密码经 scrypt 派生
- 密码忘记则加密库无法恢复（明文库不受影响，密码只做应用级加锁）

## 运行与构建

```bash
# 先嵌入 exe 图标与版本信息（生成 rsrc_windows_amd64.syso，仓库里已带一份）
go-winres simply --icon appicon.ico --manifest gui --product-name tbase     --file-description "tbase 本地知识库" --product-version 0.14.6 --file-version 0.14.6     --copyright "Apache-2.0" --original-filename tbase.exe --arch amd64
# -H windowsgui 让 exe 走 GUI 子系统（否则双击会弹一个命令行窗口）
# -trimpath 让二进制里不留本机路径
go build -trimpath -ldflags "-H windowsgui -s -w" -o tbase.exe .
./tbase.exe
```

命令行打开指定知识库（跳过启动页，仍校验密码）：

```bash
TBASE_WORKSPACE="D:/notes/我的知识库" TBASE_PASSWORD="..." ./tbase.exe
```

生成演示库：

```bash
go run ./tools/mkws "D:/tbase-demo"   # 生成的演示库密码是 demo1234
```

打包（需要 Viva CLI，`go install github.com/vivaui/viva/cmd/viva@v0.7.1`）：

```bash
# --program 用刚构建的 exe，保证包里的程序也是 GUI 子系统
viva package --program tbase.exe --target windows --format zip --no-sign   --file tools/install.ps1=install.ps1 --file tools/uninstall.ps1=uninstall.ps1 --file README.md=README.md
# → build/tbase-<version>-windows-amd64.zip（含 tbase.exe、install.ps1、uninstall.ps1）
```

安装：解压后运行 `powershell -ExecutionPolicy Bypass -File install.ps1`，程序装到
`%LOCALAPPDATA%\Programs\tbase`，创建开始菜单快捷方式，并在「设置 → 应用」里登记卸载项
（`uninstall.ps1` 只删程序，不动你的知识库目录）。

NSIS 安装器（`--format nsis`）需要本机有 `makensis`；本环境 SourceForge 下载被限速到
~250 B/s，winget 也超时，因此目前用上面的脚本安装包替代。

`viva vet ./...` 可以做界面层的静态检查；`viva dev .` 支持热重载开发。

## 测试

```bash
go test ./...        # 存储层与 OOXML 解析的单元测试（无需显示器）
viva vet ./...       # 界面层静态检查
```

`internal/store` 覆盖密码、明文/密文往返、目录树、重命名迁移元数据、标签、日历、双向链接、搜索、文档节点；
`internal/doc` 覆盖 docx/xlsx/pptx 抽取与损坏文件的报错。

## 快捷键

| 按键 | 作用 |
| --- | --- |
| `Ctrl+S` | 提交当前块并写盘 |
| `Ctrl+Enter` | 提交当前块 |
| `Esc` | 放弃当前块（不写盘）|
| `Ctrl+F` | 搜索与标签过滤 |
| 右键节点 | 新建 / 重命名 / 图标 / 删除等其余操作 |
| 右侧「大纲」轨道 | 打开/关闭标题大纲，点条目跳转 |
| 左轨「目录/日历/标签」 | 切换左侧面板；点轨道空白收起面板 |
| 行内图标 | `＋` 新建子项、`↑`/`↓` 排序、`🗑` 删除 |
| 双击节点 / 拖拽 | 重命名 / 移动与排序 |
| 点节点图标 | 直接弹出图标选择器 |
| 拖动节点 | 拖到目录上＝移动进去；拖到文件上＝插到该文件之前 |

## 代码结构

```
main.go                    程序入口，加载配置后打开窗口
internal/store/            知识库：目录扫描、CRUD、密码与加密、标签、日历、搜索、链接索引
internal/doc/              OOXML 解析（docx / xlsx / pptx → Markdown）
internal/vapp/             Viva 界面：主窗口、侧栏三模式、块编辑器、各类弹窗、矢量图标
internal/winutil/          调用系统：打开文件、选择文件夹/文件、资源管理器定位
tools/mkws/                演示库生成器
tools/check/               无头自检（标签/日历/反链/文档检索）
tools/dev/                 截图与鼠标模拟脚本（开发用）
viva.toml                  打包配置（name/id/version）
```

## 已知限制

- **`[[双向链接]]`**：正文里的 `[[笔记]]` 以纯文本呈现（见下方说明），导航走笔记底部的「链接到」胶囊与「反向链接」行；补全窗口出现在编辑块下方，选中即补全
- **Viva 0.7.1 的已知缺陷**：任何 Markdown 链接（含 http）在渲染块里被点击都会让进程直接退出。因此 wiki 链接不渲染成可点链接，等上游修复后可以打开
- **块编辑**：编辑时该块显示源码，其余块保持渲染；不是字符级的所见即所得
- **拖拽**：只支持拖到目标行上（目录＝移入、文件＝插到其前），没有"拖到行间插入线"的细分位置
- **PDF**：不在应用内渲染版面，用系统默认阅读器打开（本机是 Chrome）。自写的 `internal/pdfx` 只做对象/流解析与文字抽取，供全文检索使用；扫描件没有文字层，搜索不到内容
- **PDF 文字**：有 ToUnicode 的字体能正确还原中文；缺 ToUnicode 的简单字体按 CP1252 近似。排版书常见的"子集字体 + 极简 ToUnicode + 多层文本"会还原出错字（如「印刷版」成「印刷免在」），所以 PDF 只把抽出的文字用于检索，阅读仍交给系统阅读器
- **文档预览只到"目录"**：应用内不还原版面，Word 的章节取自标题样式，没有样式时按「1.2 标题」这类编号推断（所以文档自带的目录行会一并列出）；Excel 列工作表名、PPT 列每页首行标题。要看正文请单击地址用原程序打开
- **`[[双向链接]]` 点击**：见上方 Viva 缺陷说明，正文里的链接不渲染成可点链接
- 仅支持 Windows（Viva 本身支持 macOS/Linux，代码可移植）
- 打包出的 zip/程序未签名，Windows SmartScreen 会提示

## 许可

Apache-2.0

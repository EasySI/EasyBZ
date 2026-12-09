# Easy标注（EasyBZ）

> 让标注快一点，再快一点。

Easy标注（EasyBZ）是一款**为个人打造、开箱即用的跨平台图像标注工具**，基于纯 Go 与 [Gio](https://gioui.org) 构建。**完全离线运行**——无需账号、无需联网，所有图片与标注数据都保存在本地工作区，随开随用、迁移便捷。

内置矩形框、多边形、关键点、折线与画笔掩码等工具，覆盖目标检测、实例分割与掩码标注等任务；键盘流快捷键搭配滚轮缩放与长按拖拽平移，让标注高效而流畅。原生兼容 **YOLO / COCO / LabelMe / Pascal VOC**，导入即用、导出即训。

除标注工作台外，还内置**视频转图片**与**图片格式转换**两个独立工具页：视频可按自定义帧间隔批量抽帧并预览播放，图片可在 PNG / JPEG / GIF / BMP / TIFF / WebP 之间互转。

![欢迎页](docs/images/welcome.png)

---

## 下载可执行文件

仓库内附带预编译版本，点击直接下载：

| 平台 | 文件 |
| --- | --- |
| Linux (x86-64) | [easybz-linux-amd64](https://github.com/EasySI/EasyBZ/raw/master/bin/easybz-linux-amd64) |
| Windows (x64) | [easybz-windows-amd64.exe](https://github.com/EasySI/EasyBZ/raw/master/bin/easybz-windows-amd64.exe) |
| Windows (ARM64) | [easybz-windows-arm64.exe](https://github.com/EasySI/EasyBZ/raw/master/bin/easybz-windows-arm64.exe) |

> macOS 版本需在 macOS 上自行构建；Linux 版本为动态链接，运行时需要 X11 / Wayland 与 OpenGL 图形栈。视频转图片与 WebP 输出依赖系统的 `ffmpeg` / `ffprobe`（见下文）。

---

## 特性一览

| 特性 | 说明 |
| --- | --- |
| **纯 Go · 轻量** | 单一可执行文件，无外部运行时依赖（Linux 需图形栈） |
| **本地优先 · 隐私可控** | 图片与标注只存本地工作区，不依赖网络或账号 |
| **跨平台** | Windows / Linux / macOS 通用 |
| **多格式互通** | YOLO、COCO、LabelMe、Pascal VOC 双向导入导出 |
| **多种标注工具** | 矩形框、多边形、关键点、折线、画笔掩码 |
| **键盘流** | 建形、翻页、切标签、撤销重做、保存均可纯键盘完成 |
| **图像工具** | 裁剪另存、标注烙入另存、图片 Base64 Data URI |
| **视频抽帧** | 导入视频按帧间隔批量导出图片，内置播放预览与 5 秒快进 / 快退 |
| **格式转换** | PNG / JPEG / GIF / BMP / TIFF / WebP 互转，可调有损压缩质量 |
| **标签与质检** | 自定义标签集，统计与质检面板一览进度与类别分布 |

---

## 界面与功能

### 欢迎页

最近工作区列表、新建 / 打开工作区入口，可直接进入「视频转图片」「图片格式转换」两个独立工具页，并提供导入图片、键盘流标注、一键导出等「快速上手」快捷卡片。

![欢迎页](docs/images/welcome.png)

### 新建工作区

填写工作区名称、保存位置、标注任务与标注类型，自定义标签集，并选择图片**复制到工作区**或**引用原位置**。创建时自动生成 `project.easybz` 与缩略图目录。

![新建工作区](docs/images/new-project.png)

### 标注工作台

左侧为图像列表，中部为可交互画布，右侧为标签、选中对象与图像信息面板，顶部为标题栏、菜单栏与工具栏。

![检测工作台](docs/images/workspace-detection.png)

<table>
<tr>
<td width="50%"><img src="docs/images/workspace-segmentation.png" alt="分割工作台"><br><sub>分割模式：多边形 / 掩码标注</sub></td>
<td width="50%"><img src="docs/images/workspace-mask-dark.png" alt="深色掩码模式"><br><sub>深色主题 + 掩码画笔</sub></td>
</tr>
</table>

工作台要点：

- **三种模式**：检测（矩形 / 多边形 / 关键点 / 折线）、分割（增加掩码画笔）、掩码（画笔 / 橡皮）。打开工作区时会根据已有标注自动推断模式。
- **工具栏**：当前模式的建形工具，附带撤销、重做、缩放与十字线，以及「统计 / 裁剪 / 导入 / 导出」操作。
- **左侧图像列表**：按文件名搜索，按状态筛选（全部 / 未标注 / 进行中 / 已完成），并显示整体标注进度。
- **画布**：拖拽绘制矩形；单击逐点绘制多边形，双击 / 右键 / `Enter` 或点回首点完成；滚轮缩放，放大后长按拖动平移，支持单击选中与拖拽移动已有对象。工作区还没有图片时，画布中央显示带**上传图标**的空状态提示，点击整块区域即可开始导入。
- **右侧面板**：标签选择（按 `1`–`9` 快捷键）、选中对象的属性、标注列表与图像信息。

### 标签管理

统一维护标签集的名称、快捷键与颜色，支持新建、删除、导入 / 导出标签集；重命名标签会同步更新该标签下已有的标注。

![标签管理](docs/images/label-manager.png)

### 导入图片

可从工具栏「导入」、左侧面板「导入图片」、`文件 → 导入图片…`、欢迎页的「导入图片」快捷卡，或直接点击画布的空状态区域进入。选择一个包含图片的文件夹，子文件夹会被**递归扫描**；已导入过的图片自动跳过，不重复添加。若文件夹内包含 YOLO / COCO / LabelMe / VOC 标注文件，会连同标注一并导入。

- **目录链接可穿透**：Windows 下经 OneDrive「已知文件夹移动」等目录联结（junction）或符号链接进入的文件夹也会正常递归扫描，不会因为路径是链接而漏读。
- **结果有反馈**：导入完成后提示实际新增的张数；文件夹中没有可用图片、或图片已在工作区中时分别给出提示，不再出现「导入成功却没有图片」的情况。
- **支持格式**：JPG / JPEG、PNG、GIF、BMP、TIFF、WebP。

![导入图片](docs/images/import.png)

### 导出标注

支持 **YOLO（.txt）**、**COCO（.json）**、**LabelMe（.json）**、**Pascal VOC（.xml）** 四种格式，可选择导出范围（仅已完成 / 已完成+进行中 / 全部 / 当前图片）、筛选标签类别，并可勾选复制原图到输出目录。导出不会修改原始工作区数据。

![导出标注](docs/images/export.png)

### 统计与质检

汇总当前工作区的完成度与质量：已完成图片、标注对象、未标注图片与空标注图片四张概览卡片；各类别标注数量与完成进度环；并根据类别分布给出质检提示。可从「视图 → 统计与质检」或工作台右上角的「统计」进入。

![统计与质检](docs/images/statistics.png)

### 视频转图片

从欢迎页进入的**独立工具页**，不读写任何标注工作区数据，适合先把监控视频、行车记录等素材批量抽成图片，再导入工作区标注。

- **导入视频**：支持 MP4 / MOV / MKV / AVI / WebM 等 ffmpeg 可解析的常见容器，文件选择器可切换「显示全部文件」。
- **内置播放预览**：中间播放器支持播放 / 停止、快退 5 秒 / 快进 5 秒与进度条；暂停状态下跳转立即取帧，方便定位关键画面。
- **可配置抽帧**：设置「每 N 帧取一张」，选择输出格式（PNG / JPEG / GIF / BMP / TIFF / WebP），并自定义输出根目录。
- **输出组织**：图片写入 `输出根目录/images/`，文件名取自转换开始时刻并逐张按毫秒递进；与已有文件重名时自动跳过，不覆盖旧图片。
- **结果一览**：转换完成或取消后，左侧列出本次生成的图片（缩略图 + 源时间点），右侧显示视频信息与已生成数量；转换在后台进行，可随时取消并保留已生成文件。

> 视频解码依赖系统安装的 `ffmpeg` 与 `ffprobe`。未检测到时页面会给出各平台安装命令与「重新检测」；也可设置环境变量 `EASYBZ_FFMPEG` 指向 ffmpeg 所在目录。

![视频转图片](docs/images/video-to-images.png)

### 图片格式转换

同样是**独立工具页**：选择一张图片预览后，输出为你需要的格式，适合把素材统一成训练所需的 PNG / JPEG，或转成体积更小的 WebP 分享。

- **输出格式**：PNG、JPEG、GIF、BMP、TIFF、WebP。
- **质量调节**：JPEG / WebP 等有损格式可设置 1–100 的质量。
- **输出位置**：可指定输出目录与文件名，界面实时显示最终路径；遇到同名文件会自动避让，不覆盖已有图片。
- **源信息**：显示原图的格式、尺寸与文件大小，便于判断转换是否划算。

> WebP 输出需要系统提供 `ffmpeg`，未安装时请改用其他格式。

![图片格式转换](docs/images/image-convert.png)

### 图像工具

#### 裁剪并另存

在画布上拖动选择区域，确认后按**时间戳命名**保存到工作区 `images/` 目录，并弹框显示保存路径（可一键复制）。裁剪结果作为导出产物，**不会出现在左侧图像列表**。

![裁剪完成](docs/images/crop-saved.png)

#### 标注另存为图片

把当前图片的标注（框、多边形、点、折线等）**烙入原图**另存为全分辨率副本，同样按时间戳命名，标注区域以带填充的高对比色描绘，便于直接查看与分享。

#### 图片 Base64

为当前图片生成 `data:` URI（含原始大小与 Base64 字符数预览），一键复制，可直接用于 `<img src>` 或 CSS `background`。

![图片 Base64](docs/images/base64.png)

### 设置

常规（缩略图大小）、外观（浅色 / 深色 / 跟随系统）、存储与备份（配置文件与工作区路径）、快捷键入口与关于信息。偏好保存在本地配置文件，随工作区独立生效。

![设置](docs/images/settings.png)

### 快捷键

内置可搜索的快捷键总览，覆盖导航、工具、标签、编辑、文件与鼠标操作，按 `F1` 随时打开。

![快捷键](docs/images/shortcuts.png)

### AI 辅助（开发中）

当前版本仍需手动标注；未来版本计划在**本地**运行模型，图片不会上传到任何服务器。

![AI 辅助标注](docs/images/ai-assist.png)

### 关于

当前版本 **V1.2.0**（2026-12-31 发布）。

![关于](docs/images/about.png)

---

## 键盘与鼠标操作

| 操作 | 快捷键 |
| --- | --- |
| 上一张 / 下一张图片 | `A` / `←`，`D` / `→` |
| 选择 / 移动 | `V` |
| 矩形框（检测 / 分割） | `R` |
| 多边形 | `P` |
| 关键点 | `K` |
| 折线 | `L` |
| 掩码画笔（分割 / 掩码） | `B` |
| 橡皮（掩码） | `E` |
| 按序号选择标签 | `1` … `9` |
| 撤销 / 重做 | `Ctrl+Z` / `Ctrl+Y`（或 `Ctrl+Shift+Z`） |
| 删除选中对象 | `Del` / `⌫` |
| 完成当前多边形 | 双击 / 右键 / `Enter` / 点回首点 |
| 取消当前操作 | `Esc` |
| 立即保存 | `Ctrl+S` |
| 快捷键总览 | `F1` |

> 鼠标操作：拖拽绘制矩形；单击逐点添加多边形顶点；滚轮缩放画布；放大后长按拖动平移；单击选中、拖动移动已有对象。

---

## 构建与运行

环境要求：

- **Go 1.25+**（`go.mod` 使用 Go 1.25.5）
- Linux 构建需要 cgo，以及 X11 / Wayland 图形栈的开发库
- **可选**：系统 `ffmpeg` / `ffprobe`（用于视频转图片与 WebP 输出）；可通过 `PATH` 或 `EASYBZ_FFMPEG` 指定

```bash
make run      # 直接运行（等价于 go run ./cmd/easybz）
make build    # 构建到 bin/easybz
make test     # 运行单元测试
make vet      # 静态检查
make fmt      # 格式化代码
```

也可直接使用 `go build`。Windows 下建议加上 `-H=windowsgui`，避免额外弹出控制台窗口：

```bash
# Linux / macOS
go build -trimpath -o bin/easybz ./cmd/easybz

# Windows
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags "-H=windowsgui" -o easybz.exe ./cmd/easybz
```

---

## 数据存储

新建工作区后的目录结构：

```
<工作区>/
├── project.easybz     # 工程清单（名称、标签集、图片模式等）
├── images/            # 复制模式的图片，以及裁剪 / 标注另存产物
├── annotations/       # 每张图片的标注文档 <sha256(路径)>.json
└── masks/             # 画笔 / 橡皮生成的掩码 PNG
```

各目录的作用：

| 目录 | 作用 |
| --- | --- |
| `project.easybz` | 工程清单：名称、标签集、图片模式与项目设置 |
| `images/` | 复制模式下的图片；裁剪与「标注另存为图片」的产物 |
| `annotations/` | 每张图片的标注 JSON，文件名为图片路径的 SHA-256 |
| `masks/` | 画笔 / 橡皮标注的掩码位图，仅掩码相关工具使用 |

> **多余目录可以删除**：旧版本会在工作区中额外创建 `thumbnails/`、`backups/`、`exports/`、`logs/` 四个预留目录，当前版本并不使用它们——缩略图在内存中生成，导出写入你选择的输出目录，日志输出到标准错误。新版本不再创建这些目录，已有工作区中的旧目录可直接删除，不影响任何数据。

- **复制模式**：图片统一复制进 `images/`，记录为工作区相对路径，便于整体迁移。
- **引用模式**：图片保留在原位置，记录为绝对路径，节省磁盘空间（请勿移动或删除原文件夹）。
- 标注文档以图片路径的 **SHA-256** 命名；旧版 SHA-1 命名会在打开工作区时自动迁移。
- 数据采用**原子写入**并在读取时校验 schema 与结构，降低异常退出导致文件损坏的风险。
- 标注坐标以**原图像素**为准（0 起点）。
- 裁剪 / 标注另存的产物标记为 `derived`，仅作导出保存，不参与左侧图像列表。

---

## 支持的图片与视频格式

- **标注导入**：JPG / JPEG、PNG、GIF、BMP、TIFF、WebP；选择文件夹时递归扫描子目录，并穿透目录联结与符号链接。
- **图片格式转换**：输出 PNG、JPEG、GIF、BMP、TIFF、WebP（WebP 需要 ffmpeg）。
- **视频转图片**：支持 ffmpeg 可解析的常见容器，包括 MP4 / M4V / MOV / MKV / AVI / WebM / FLV / WMV / TS / MTS / M2TS / MPG / MPEG / 3GP / OGV / VOB 等；文件选择器还能显示全部文件，以兼容更多格式。

---

## 项目结构

```
cmd/easybz          # 程序入口与 Windows 资源
internal/app        # 应用生命周期与事件循环
internal/ui         # Gio 界面、画布与无头截图测试
internal/domain     # 标注 / 工程 / 图像领域模型
internal/session    # 工作区会话与统计
internal/store      # 工程与标注 JSON 持久化（原子写入、schema 校验）
internal/media      # 图片解码与格式识别
internal/formats    # COCO / YOLO / VOC / LabelMe 导入导出
internal/video      # 视频探测、抽帧与播放（依赖 ffmpeg / ffprobe）
internal/imageconv  # 图片格式转换（WebP 输出走 ffmpeg）
internal/config     # 用户配置
internal/version    # 版本号
assets/             # 内置字体、图标与场景图
tools/genicon       # 应用图标（ICO / ICNS / PNG）生成器
packaging/          # Linux .desktop 等打包文件
docs/images/        # README 截图
```

---

## 许可证与版权

© 2027-2037 Mr.WenC · Made for solo annotators · 完全本地运行。

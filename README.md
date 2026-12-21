# Easy标注（EasyBZ）

> 让标注快一点，再快一点。

Easy标注（EasyBZ）是一款**为个人打造、开箱即用的跨平台图像标注工具**。基于纯 Go + [Gio](https://gioui.org) 构建，**完全离线运行**——无需账号、无需联网，所有图片与标注数据都保存在本地工作区，随开随用、迁移便捷。

内置矩形框、旋转框、多边形、关键点与折线等常用工具，覆盖目标检测、实例分割与掩码标注等多种任务；键盘流快捷键搭配滚轮缩放与长按拖拽平移，标注高效而流畅。原生兼容 **YOLO / COCO / LabelMe / Pascal VOC**，导入即用、导出即训。

![欢迎页](docs/images/welcome.png)

---

## 下载可执行文件

从 [GitHub Releases](https://github.com/EasySI/EasyBZ/releases/latest) 下载预编译版本：

| 平台 | 文件 |
| --- | --- |
| Linux (x86-64) | [easybz-linux-amd64](https://github.com/EasySI/EasyBZ/releases/latest/download/easybz-linux-amd64) |
| Windows (x64) | [easybz-windows-amd64.exe](https://github.com/EasySI/EasyBZ/releases/latest/download/easybz-windows-amd64.exe) |
| Windows (ARM64) | [easybz-windows-arm64.exe](https://github.com/EasySI/EasyBZ/releases/latest/download/easybz-windows-arm64.exe) |

> macOS 版本需在 macOS 上自行构建；Linux 版本为动态链接，运行时需要 X11 / Wayland 与 OpenGL 图形栈。

---

## 特性一览

- **纯 Go · 轻量**：单一可执行文件，无运行时依赖（Linux 需 X11 / Wayland 图形栈）。
- **本地优先 · 隐私可控**：图片和标注只存本地工作区，不依赖网络或账号。
- **三平台**：Windows / Linux / macOS 通用。
- **多格式互通**：YOLO、COCO、LabelMe、Pascal VOC 双向导入导出。
- **多种标注工具**：矩形框、旋转框、多边形、关键点、折线、画笔掩码。
- **键盘流**：工具切换、翻页、标签、撤销重做、保存均可纯键盘完成。
- **图像工具**：裁剪另存、标注烙入另存、图片 Base64 Data URI。
- **标签管理**：自定义标签集，名称 / 快捷键 / 颜色一应俱全。

---

## 页面与功能

### 欢迎页

最近工作区列表、新建 / 打开工作区入口，以及「快速上手」的导入图片 / 快捷键等快捷卡片。

![欢迎页](docs/images/welcome.png)

### 新建工作区

填写工作区名称、保存位置、标注任务与标注类型，自定义标签集，并选择图片**复制到工作区**或**引用原位置**。创建时自动生成 `project.easybz` 与缩略图目录。

![新建工作区](docs/images/new-project.png)

### 标注工作台

左侧为图像列表，中部为可交互画布，右侧为标签 / 选中对象 / 图像信息面板，顶部为标题栏、菜单栏与工具栏。

![检测工作台](docs/images/workspace-detection.png)

<table>
<tr>
<td width="50%"><img src="docs/images/workspace-segmentation.png" alt="分割工作台"><br><sub>分割模式：多边形 / 掩码标注</sub></td>
<td width="50%"><img src="docs/images/workspace-mask-dark.png" alt="深色掩码模式"><br><sub>深色主题 + 掩码画笔</sub></td>
</tr>
</table>

工作台要点：

- **工具栏**：选择 / 矩形 / 多边形 / 关键点 / 折线 / 旋转框 / 画笔 / 橡皮，附带撤销、重做、缩放与十字线，以及「裁剪 / 导入 / 导出」按钮。
- **左侧图像列表**：搜索、按状态筛选（全部 / 未标注 / 进行中 / 已完成）、标注进度条。
- **画布**：拖拽绘制、单击逐点、双击 / 右键 / Enter 完成多边形、滚轮缩放、长按拖动平移。
- **右侧面板**：标签选择（按 1–9 快捷键）、选中对象属性、图像信息。

### 标签管理

统一维护标签集的名称、快捷键与颜色，支持新建、删除、导入 / 导出标签集。

![标签管理](docs/images/label-manager.png)

### 导入图片

选择一个包含图片的文件夹，子文件夹会被**递归扫描**；已导入过的图片自动跳过，不重复添加。若文件夹内包含 YOLO / COCO / LabelMe / VOC 标注文件，会连同标注一并导入。

![导入图片](docs/images/import.png)

### 导出标注

支持 **YOLO（.txt）**、**COCO（.json）**、**LabelMe（.json）**、**Pascal VOC（.xml）** 四种格式，可选择导出范围（仅已完成 / 已完成+进行中 / 全部 / 当前图片），并可勾选复制原图到输出目录。导出不会修改原始工作区数据。

![导出标注](docs/images/export.png)

### 图像工具

#### 裁剪并另存

在画布上拖动选择区域，确认后按**时间戳命名**（如 `202612081855520245.png`）保存到工作区 `images/` 目录，并弹框显示保存路径（可一键复制）。裁剪结果作为导出产物，**不会出现在左侧图像列表**。

![裁剪完成](docs/images/crop-saved.png)

#### 标注另存为图片

把当前图片的标注（框、多边形、点、折线等）**烙入原图**另存为全分辨率副本，同样按时间戳命名，标注区域以带填充的高对比色描绘，便于直接查看与分享。

#### 图片 Base64

为当前图片生成 `data:` URI（含原始大小与 Base64 字符数预览），一键复制，可直接用于 `<img src>` 或 CSS `background`。

![图片 Base64](docs/images/base64.png)

### 设置

常规（缩略图大小）、外观（浅色 / 深色 / 跟随系统）、存储与备份（配置文件与工作区路径）、快捷键入口、关于信息。偏好保存在本地配置文件，随工作区独立生效。

![设置](docs/images/settings.png)

### 快捷键

内置可搜索的快捷键总览，覆盖导航、工具、标签、编辑、文件与鼠标操作。

![快捷键](docs/images/shortcuts.png)

### AI 辅助（开发中）

当前版本仍需手动标注；未来版本计划在**本地**运行模型，图片不会上传到任何服务器。

![AI 辅助标注](docs/images/ai-assist.png)

### 关于

![关于](docs/images/about.png)

---

## 构建与运行

环境要求：

- **Go 1.25+**（`go.mod` 使用 Go 1.25.5）
- Linux 需要 X11 或 Wayland 图形栈

```bash
make run      # 直接运行（等价于 go run ./cmd/easybz）
make build    # 构建到 bin/easybz
make test     # 运行单元测试
make vet      # 静态检查
make fmt      # 格式化代码
```

---

## 数据存储

工作区目录结构：

```
<工作区>/
├── project.easybz     # 工程清单（名称、标签集、图片模式等）
├── images/            # 图片（复制模式）与导出产物（裁剪 / 标注另存）
├── annotations/       # 每张图片的标注文档 <sha1(path)[:16]>.json
├── masks/             # 掩码数据
├── thumbnails/        # 缩略图缓存
├── backups/           # 备份
├── exports/           # 导出输出
└── logs/              # 日志
```

- **复制模式**：图片统一复制进 `images/`，记录为工作区相对路径，便于整体迁移。
- **引用模式**：图片保留在原位置，记录为绝对路径，节省磁盘空间（请勿移动或删除原文件夹）。
- 标注文档采用原子写入，标注坐标以**原图像素**为准（0 起点）。
- 裁剪 / 标注另存的产物标记为 `derived`，仅作导出保存，不参与左侧图像列表。

---

## 图片格式

导入支持的图片格式：**JPG、PNG、BMP、WEBP**（内部同时识别 JPEG / GIF / TIFF）。

---

## 键盘快捷键

| 操作 | 快捷键 |
| --- | --- |
| 上一张 / 下一张图片 | `A` / `←` ，`D` / `→` |
| 选择 / 移动 | `V` |
| 矩形框 | `R` |
| 多边形 | `P` |
| 关键点 | `K` |
| 折线 | `L` |
| 旋转框 | `O` |
| 画笔 / 橡皮 | `B` / `E` |
| 按序号选择标签 | `1` … `9` |
| 撤销 / 重做 | `Ctrl+Z` / `Ctrl+Y`（或 `Ctrl+Shift+Z`） |
| 删除选中对象 | `Del` / `⌫` |
| 完成当前多边形 | 双击 / 右键 / `Enter` |
| 取消当前操作 | `Esc` |
| 立即保存 | `Ctrl+S` |
| 快捷键总览 | `F1` |

> 鼠标操作：拖拽绘制矩形；单击绘制多边形逐点；滚轮缩放画布；放大后长按拖动平移。

---

## 目录结构

```
cmd/easybz          # 程序入口
internal/app        # 应用生命周期与事件循环
internal/ui         # Gio 界面组件、画布与截图测试
internal/domain     # 标注 / 工程 / 图像领域模型
internal/session    # 工作区会话与增删改查
internal/store      # 工程与 JSON 持久化（原子写入）
internal/media      # 图片解码与格式识别
internal/formats    # COCO / YOLO / VOC / LabelMe 导入导出
internal/config     # 用户配置
internal/version    # 版本号
assets/fonts        # 内置字体（含 CJK）
docs/PRD.md         # 软件需求文档
docs/images/        # README 截图
```

---

## 许可证与版权

© 2027-2037 Mr.WenC · Made for solo annotators · 完全本地运行。

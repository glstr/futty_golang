# video 子领域概览

## 1. 子领域名称

视频资源管理

## 2. 功能说明

提供视频列表与单条视频的查询能力（当前基于文件目录扫描）。

- **GetVideoList**：扫描指定目录下所有 `.mp4` 文件，返回列表 (id/path/name)
- **GetVideo**：按 videoId 从扫描结果取单个视频信息
- **DefaultVideoService**：扫描路径硬编码：`/media/pi/glstr/download/download`，后缀 `.mp4`
- **sync.Once**：VideoService 单例懒加载

## 3. 外部边界

### 3.1 上游依赖

| 依赖项 | 提供方 | 说明 |
|-------|-------|------|
| 文件系统目录 | `/media/pi/glstr/download/download` | 视频文件所在目录 |
| utils.GetTargetFilesFromDir | utils/file_ope | 按后缀扫描目录 |

### 3.2 下游调用方

| 调用方 | 调用内容 | 说明 |
|-------|---------|------|
| handler.GetVideo | GET /snow/get_video | 单条视频 |
| handler.GetVideoList | GET /snow/get_video_list | 视频列表 |
| 前端相关页面（未来可扩展） | 视频浏览 | — |

## 4. 核心流程

1. GetVideoService() → sync.Once → DefaultVideoService
2. GetVideoList → GetTargetFilesFromDir 扫描 mp4 → 组装 VideoInfo{Id, Path}
3. GetVideo(id) → 再次扫描目录 → 根据 id 取对应 Path（id 超出返回 ErrNotFound）

⚠️ **注意**：每次调用都会重新扫描目录，没有缓存；videoId 通过数组下标映射，顺序变化会导致错位。

## 5. 数据模型

```go
type VideoInfo struct {
    Id   int64  `json:"id"`
    Path string `json:"path"`
    Name string `json:"name"`
}
```

## 6. 接口列表

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| GetVideo | GET | /snow/get_video | 获取单个视频信息 |
| GetVideoList | GET | /snow/get_video_list | 获取视频列表 |

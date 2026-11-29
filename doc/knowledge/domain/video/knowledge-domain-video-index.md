# knowledge-domain-video 索引

视频资源管理领域。

## 文档

- [overview.md](./overview.md) - 领域总体设计（功能/边界/核心流程）

## 关联代码

- `back_end/service/video/video.go` - VideoService/DefaultVideoService 实现（目录扫描）
- `back_end/application/httpserver/controller/handler/video/video.go` - GetVideo / GetVideoList Handler
- `back_end/application/httpserver/router.go` - /snow/get_video、/snow/get_video_list 路由
- `back_end/repo/media/video.go` - PostRepo（调试/通用资源存储）

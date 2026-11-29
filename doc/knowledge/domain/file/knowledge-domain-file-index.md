# knowledge-domain-file 索引

文件上传下载领域。

## 文档

- [overview.md](./overview.md) - 领域总体设计（功能/边界/核心流程）

## 关联代码

- `back_end/service/media/fileope.go` - FileService 接口 + DefaultFileService（空实现占位）
- `back_end/application/httpserver/controller/handler/media/file_server.go` - Upload/Download Handler
- `back_end/application/httpserver/router.go` - /snow/file/upload、/snow/file/download 路由

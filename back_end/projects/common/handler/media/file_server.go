package media

import (
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/common/service/media"
)

func dataDir() string {
	return svc.DataDir()
}

type UploadRequest struct {
	Container string `json:"container"`
	Key       string `json:"key"`
}

type UploadResponse struct {
	middleware.CommonResponse
	FileName string `json:"file_name"`
}

func Upload(c *gin.Context) {
	ctx := context.GetContext()
	var res UploadResponse
	res.CommonResponse.RequestId = ctx.Logid
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg =
			views.GetErrInfoFromErr(err)
		c.JSON(http.StatusOK, res)
		logger.Notice(ctx.LogBuffer.String())
		context.PutContext(ctx)
	}()

	container := c.PostForm("container")
	key := c.PostForm("key")
	dstPath := path.Join(dataDir(), container, key)
	dir := path.Dir(dstPath)
	err = os.MkdirAll(dir, os.ModePerm)
	if err != nil {
		ctx.LogBuffer.WriteLog("make_dir[failed] error_msg[%s]", err.Error())
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		ctx.LogBuffer.WriteLog("form_file[failed] error_msg[%s]", err.Error())
		return
	}

	ctx.LogBuffer.WriteLog("file_name[%s], dst_path[%s], dir[%s] ", file.Filename, dstPath, dir)
	err = c.SaveUploadedFile(file, dstPath)
	if err != nil {
		ctx.LogBuffer.WriteLog("save_file[failed] error_msg[%s]", err.Error())
		return
	}

	res.FileName = file.Filename
}

type DownloadReq struct {
	Container string `json:"container" binding:"required"`
	Key       string `json:"key" binding:"required"`
}

type DownloadRes struct {
	middleware.CommonResponse
}

func Download(c *gin.Context) {
	ctx := context.GetContext()
	var res DownloadRes
	res.CommonResponse.RequestId = ctx.Logid
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg =
			views.GetErrInfoFromErr(err)
		c.JSON(200, res)
		logger.Notice(ctx.LogBuffer.String())
		context.PutContext(ctx)
	}()

	var req DownloadReq
	if err = middleware.GetJsonParam(c, &req); err != nil {
		ctx.LogBuffer.WriteLog("get_param[failed] error_msg[%s]", err.Error())
		return
	}

	dst := path.Join(dataDir(), req.Container, req.Key)
	ctx.LogBuffer.WriteLog("dst[%s]", dst)
	c.File(dst)
}

func DownloadMedia(c *gin.Context) {
	container := c.Query("container")
	key := c.Query("key")
	opened, err := svc.OpenMedia(container, key, c.GetHeader("Range"))
	if err == svc.ErrMediaPathInvalid {
		c.Status(http.StatusBadRequest)
		return
	}
	if err == svc.ErrMediaNotFound {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		c.Status(http.StatusBadGateway)
		return
	}
	if opened.LocalPath != "" {
		if ct := mediaContentType(key); ct != "application/octet-stream" {
			c.Header("Content-Type", ct)
		}
		http.ServeFile(c.Writer, c.Request, opened.LocalPath)
		return
	}
	defer opened.Body.Close()
	contentType := opened.ContentType
	if contentType == "" || strings.HasPrefix(contentType, "application/octet-stream") {
		contentType = mediaContentType(key)
	}
	extra := map[string]string{"Accept-Ranges": "bytes"}
	if opened.ContentRange != "" {
		extra["Content-Range"] = opened.ContentRange
	}
	c.DataFromReader(opened.Status, opened.ContentLength, contentType, opened.Body, extra)
}

func mediaContentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".webm":
		return "video/webm"
	case ".mp3":
		return "audio/mpeg"
	case ".m4a", ".aac":
		return "audio/mp4"
	case ".wav":
		return "audio/wav"
	case ".ogg", ".oga":
		return "audio/ogg"
	case ".flac":
		return "audio/flac"
	case ".amr":
		return "audio/amr"
	default:
		return "application/octet-stream"
	}
}

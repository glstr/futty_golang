package media

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/common/service/media"
)

type SeaweedFSUploadResponse struct {
	middleware.CommonResponse
	Key string `json:"key"`
}

func SeaweedFSUpload(c *gin.Context) {
	ctx := context.GetContext()
	var res SeaweedFSUploadResponse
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
	if container == "" {
		container = "baby-growth"
	}
	key := c.PostForm("key")
	if key == "" {
		ctx.LogBuffer.WriteLog("seaweedfs_upload param empty key")
		err = views.ErrParamInvalid
		return
	}

	file, ferr := c.FormFile("file")
	if ferr != nil {
		ctx.LogBuffer.WriteLog("seaweedfs_upload form_file[failed] error_msg[%s]", ferr.Error())
		err = ferr
		return
	}

	src, oerr := file.Open()
	if oerr != nil {
		ctx.LogBuffer.WriteLog("seaweedfs_upload open[failed] error_msg[%s]", oerr.Error())
		err = oerr
		return
	}
	defer src.Close()

	fileBytes, rerr := io.ReadAll(src)
	if rerr != nil {
		ctx.LogBuffer.WriteLog("seaweedfs_upload read[failed] error_msg[%s]", rerr.Error())
		err = rerr
		return
	}

	contentType := file.Header.Get("Content-Type")
	res.Key, err = svc.SaveUploadedMedia(container, key, fileBytes, contentType)
	if err != nil {
		ctx.LogBuffer.WriteLog("media_upload[failed] error_msg[%s]", err.Error())
		return
	}
	ctx.LogBuffer.WriteLog("media_upload[success] key[%s] size[%d]", res.Key, len(fileBytes))
}

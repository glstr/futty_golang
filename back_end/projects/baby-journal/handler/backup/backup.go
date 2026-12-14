package backup

import (
	"github.com/glstr/futty_golang/back_end/infra/utils"
	"net/http"
	"os"
	"path"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/baby-journal/service/backup"
)

type backupStatusResponse struct {
	middleware.CommonResponse
	*svc.BackupStatus
}

func BackupExport(c *gin.Context) {
	ctx := context.GetContext()
	var res backupStatusResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	var req svc.BackupExportReq
	if jerr := middleware.GetJsonParam(c, &req); jerr != nil {
		err = views.ErrParamInvalid
		return
	}
	req.UserID = middleware.UserID(c)
	if !req.WithMedia {
		req.WithMedia = true
	}
	id, serr := svc.GetBackupService().StartExport(&req)
	if serr != nil {
		err = serr
		return
	}
	res.BackupStatus = &svc.BackupStatus{TaskID: id, Status: "pending"}
}

func BackupStatus(c *gin.Context) {
	ctx := context.GetContext()
	var res backupStatusResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	st, serr := svc.GetBackupService().Status(middleware.UserID(c), utils.BindQueryUint64(c, "task_id", 0))
	if serr != nil {
		err = serr
		return
	}
	res.BackupStatus = st
}

func BackupDownload(c *gin.Context) {
	p, err := svc.GetBackupService().ZipPath(middleware.UserID(c), utils.BindQueryUint64(c, "task_id", 0))
	if err != nil {
		c.JSON(200, middleware.CommonResponse{ErrorCode: http.StatusForbidden, ErrorMsg: err.Error()})
		return
	}
	c.FileAttachment(p, path.Base(p))
}

func BackupImport(c *gin.Context) {
	ctx := context.GetContext()
	var res backupStatusResponse
	res.RequestId = ctx.Logid
	var err error
	defer func() {
		res.ErrorCode, res.ErrorMsg = views.GetErrInfoFromErr(err)
		logger.Notice(ctx.LogBuffer.String())
		c.JSON(200, res)
		context.PutContext(ctx)
	}()
	babyID, _ := strconv.ParseUint(c.PostForm("baby_id"), 10, 64)
	file, ferr := c.FormFile("file")
	if ferr != nil || babyID == 0 {
		err = views.ErrParamInvalid
		return
	}
	dir := path.Join(utils.ResolveDataDir(), "backup")
	_ = os.MkdirAll(dir, 0o755)
	dst := path.Join(dir, "import_"+strconv.FormatUint(babyID, 10)+".zip")
	if serr := c.SaveUploadedFile(file, dst); serr != nil {
		err = serr
		return
	}
	st, serr := svc.GetBackupService().Import(middleware.UserID(c), babyID, dst)
	if serr != nil {
		err = serr
		if st != nil {
			res.BackupStatus = st
		}
		return
	}
	res.BackupStatus = st
}

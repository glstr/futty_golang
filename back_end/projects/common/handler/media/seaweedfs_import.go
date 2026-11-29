package media

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/views"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/common/service/media"
)

type SeaweedFSImportDirRequest struct {
	LocalDir    string   `json:"local_dir" binding:"required"`
	RemoteDir   string   `json:"remote_dir" binding:"required"`
	Recursive   *bool    `json:"recursive,omitempty"`
	DryRun      bool     `json:"dry_run,omitempty"`
	SkipExist   *bool    `json:"skip_exist,omitempty"`
	Flatten     bool     `json:"flatten,omitempty"`
	Concurrency int      `json:"concurrency,omitempty"`
	AllowedExts []string `json:"allowed_exts,omitempty"`
	OnlyImages  *bool    `json:"only_images,omitempty"`
}

type SeaweedFSImportDirErrorView struct {
	LocalPath  string `json:"local_path"`
	RemotePath string `json:"remote_path"`
	Code       int    `json:"code"`
	Msg        string `json:"msg"`
}

type SeaweedFSImportDirData struct {
	LocalDir     string                         `json:"local_dir"`
	RemoteDir    string                         `json:"remote_dir"`
	TotalScanned int                            `json:"total_scanned"`
	TotalImages  int                            `json:"total_images"`
	Imported     int                            `json:"imported"`
	Skipped      int                            `json:"skipped"`
	Failed       int                            `json:"failed"`
	Errors       []*SeaweedFSImportDirErrorView `json:"errors,omitempty"`
	ElapsedMs    int64                          `json:"elapsed_ms"`
	DryRun       bool                           `json:"dry_run"`
}

type SeaweedFSImportDirResponse struct {
	middleware.CommonResponse
	Data *SeaweedFSImportDirData `json:"data,omitempty"`
}

func SeaweedFSImportDir(c *gin.Context) {
	handleSeaweedFSImportDir(c, false)
}

func SeaweedFSImportDirDryRun(c *gin.Context) {
	handleSeaweedFSImportDir(c, true)
}

func handleSeaweedFSImportDir(c *gin.Context, forceDryRun bool) {
	ctx := context.GetContext()
	var res SeaweedFSImportDirResponse
	res.CommonResponse.RequestId = ctx.Logid
	var err error
	defer func() {
		res.CommonResponse.ErrorCode, res.CommonResponse.ErrorMsg =
			views.GetErrInfoFromErr(err)
		c.JSON(http.StatusOK, res)
		logger.Notice(ctx.LogBuffer.String())
		context.PutContext(ctx)
	}()

	var req SeaweedFSImportDirRequest
	if err = middleware.GetJsonParam(c, &req); err != nil {
		ctx.LogBuffer.WriteLog("get_param[failed] error_msg[%s]", err.Error())
		return
	}

	importRes, err := svc.ImportMediaDir(svc.MediaImportReq{
		LocalDir:    req.LocalDir,
		RemoteDir:   req.RemoteDir,
		Recursive:   req.Recursive,
		DryRun:      req.DryRun,
		SkipExist:   req.SkipExist,
		Flatten:     req.Flatten,
		Concurrency: req.Concurrency,
		AllowedExts: req.AllowedExts,
		OnlyImages:  req.OnlyImages,
	}, forceDryRun)
	if err != nil {
		ctx.LogBuffer.WriteLog("seaweedfs_import_dir[failed] local[%s] remote[%s] error_msg[%s]",
			req.LocalDir, req.RemoteDir, err.Error())
		return
	}
	ctx.LogBuffer.WriteLog("seaweedfs_import_dir[success] local[%s] remote[%s] scanned[%d] images[%d] imported[%d] skipped[%d] failed[%d] elapsed[%dms]",
		req.LocalDir, req.RemoteDir, importRes.TotalScanned, importRes.TotalImages, importRes.Imported,
		importRes.Skipped, importRes.Failed, importRes.ElapsedMs)
	res.Data = mapImportDirResult(importRes)
}

func mapImportDirResult(in *svc.MediaImportResult) *SeaweedFSImportDirData {
	if in == nil {
		return nil
	}
	out := &SeaweedFSImportDirData{
		LocalDir:     in.LocalDir,
		RemoteDir:    in.RemoteDir,
		TotalScanned: in.TotalScanned,
		TotalImages:  in.TotalImages,
		Imported:     in.Imported,
		Skipped:      in.Skipped,
		Failed:       in.Failed,
		ElapsedMs:    in.ElapsedMs,
		DryRun:       in.DryRun,
	}
	if len(in.Errors) == 0 {
		return out
	}
	out.Errors = make([]*SeaweedFSImportDirErrorView, 0, len(in.Errors))
	for _, e := range in.Errors {
		if e == nil {
			continue
		}
		out.Errors = append(out.Errors, &SeaweedFSImportDirErrorView{
			LocalPath:  e.LocalPath,
			RemotePath: e.RemotePath,
			Code:       e.Code,
			Msg:        e.Msg,
		})
	}
	return out
}

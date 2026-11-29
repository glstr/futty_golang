package codelayer

import (
	"strings"

	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

const (
	relAllow     = "allow"
	relSame      = "same"
	relViolation = "violation"

	layerEntry   = "入口"
	layerActions = "actions"
	layerApp     = "application"
	layerHandler = "handler"
	layerSide    = "旁路"
	layerService = "service"
	layerRepo    = "repo"
	layerCross   = "横切"
	layerPage    = "页面"
	layerComp    = "共享组件"
	layerConfig  = "配置"
	layerUtil    = "工具"
	layerType    = "类型"
	layerUnknown = "未归层"

	ginImport = "github.com/gin-gonic/gin"
	goModule  = "github.com/glstr/futty_golang/back_end"
)

// Scan 扫描当前仓库。lang 为 go 或 ts；ts 时 project 为 snow_world / drama_walker / drama_operations（gldrama 视为 drama_walker）。
func Scan(lang, project string) (*ScanResp, error) {
	root, err := utils.FindProjectRoot()
	if err != nil {
		return nil, err
	}
	return ScanRoot(root, lang, project)
}

// ScanRoot 对指定仓库根做同一次扫描，测试用。
func ScanRoot(root, lang, project string) (*ScanResp, error) {
	switch strings.TrimSpace(lang) {
	case "", "go":
		resp, err := scanGo(root)
		if err != nil {
			return nil, err
		}
		resp.Lang = "go"
		resp.Project = ""
		return resp, nil
	case "ts":
		if project == "" {
			project = "snow_world"
		}
		if project == "gldrama" {
			project = "drama_walker"
		}
		if project != "snow_world" && project != "drama_walker" && project != "drama_operations" {
			return nil, svcerr.ErrParamInvalid
		}
		resp, err := scanTS(root, project)
		if err != nil {
			return nil, err
		}
		resp.Lang = "ts"
		resp.Project = project
		return resp, nil
	default:
		return nil, svcerr.ErrParamInvalid
	}
}

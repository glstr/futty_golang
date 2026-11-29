package snow_world

import (
	"path/filepath"

	"github.com/gin-gonic/gin"
	hab "github.com/glstr/futty_golang/back_end/projects/data-display/handler/abtest"
	hdd "github.com/glstr/futty_golang/back_end/projects/data-display/handler/datadisplay"
	hbackup "github.com/glstr/futty_golang/back_end/projects/baby-journal/handler/backup"
	hchat "github.com/glstr/futty_golang/back_end/projects/common/handler/chat"
	hcmd "github.com/glstr/futty_golang/back_end/projects/common/handler/cmd"
	hcodelayer "github.com/glstr/futty_golang/back_end/projects/data-display/handler/codelayer"
	hdatacollect "github.com/glstr/futty_golang/back_end/projects/data-display/handler/datacollect"
	hintel "github.com/glstr/futty_golang/back_end/projects/frontier-intel/handler/intel"
	hsecondbrain "github.com/glstr/futty_golang/back_end/projects/ai-workbench/handler/secondbrain"
	htechinfo "github.com/glstr/futty_golang/back_end/projects/frontier-intel/handler/techinfo"
	hdebug "github.com/glstr/futty_golang/back_end/projects/common/handler/debug"
	hdelivery "github.com/glstr/futty_golang/back_end/projects/ai-workbench/handler/delivery"
	hexplore "github.com/glstr/futty_golang/back_end/projects/baby-journal/handler/explore"
	hgift "github.com/glstr/futty_golang/back_end/projects/baby-journal/handler/gift"
	hgrowth "github.com/glstr/futty_golang/back_end/projects/baby-journal/handler/growth"
	hidentity "github.com/glstr/futty_golang/back_end/projects/baby-journal/handler/identity"
	hmaterial "github.com/glstr/futty_golang/back_end/projects/data-display/handler/material"
	hmedia "github.com/glstr/futty_golang/back_end/projects/common/handler/media"
	hrecord "github.com/glstr/futty_golang/back_end/projects/baby-journal/handler/record"
	hrouter "github.com/glstr/futty_golang/back_end/projects/common/handler/router"
	hskill "github.com/glstr/futty_golang/back_end/projects/ai-workbench/handler/skill"
	hvideo "github.com/glstr/futty_golang/back_end/projects/common/handler/video"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

func LoadRouter(e *gin.Engine) error {
	dataDir := utils.ResolveDataDir()
	e.Static("/static/picture", filepath.Join(dataDir, "picture"))
	e.Static("/static/user_picture", "/Users/sweetie/Pictures/pic")

	e.POST("/snow/cmd", hcmd.Cmd)

	e.POST("/snow/file/upload", hmedia.Upload)
	e.POST("/snow/file/download", hmedia.Download)
	e.GET("/snow/file/download", hmedia.DownloadMedia)

	e.GET("/snow/get_video", hvideo.GetVideo)
	e.GET("/snow/get_video_list", hvideo.GetVideoList)
	e.GET("/snow/get_material_list", hmaterial.GetMaterialList)
	e.GET("/snow/get_picture_list", hmedia.GetLocalPictureList)
	e.POST("/snow/import_picture_metadata", hmedia.ImportLocalPictureMetadata)

	e.POST("/snow/seaweedfs/import_dir", hmedia.SeaweedFSImportDir)
	e.POST("/snow/seaweedfs/import_dir_dryrun", hmedia.SeaweedFSImportDirDryRun)
	e.POST("/snow/seaweedfs/upload", hmedia.SeaweedFSUpload)

	e.POST("/snow/debug", hdebug.DebugHandler)
	e.POST("/snow/chat", hchat.ChatHandler)

	e.POST("/snow/account/register", hidentity.AccountRegister)
	e.POST("/snow/account/login", hidentity.AccountLogin)

	auth := e.Group("/snow", middleware.RequireLogin)
	auth.POST("/account/logout", hidentity.AccountLogout)
	auth.GET("/account/me", hidentity.AccountMe)
	auth.POST("/journal/create", hidentity.JournalCreate)

	auth.POST("/family/invite", hidentity.FamilyInvite)
	auth.POST("/family/join", hidentity.FamilyJoin)
	auth.GET("/family/members", hidentity.FamilyMembers)
	auth.POST("/family/update_member", hidentity.FamilyUpdateMember)

	auth.POST("/baby/create", hidentity.BabyCreate)
	auth.POST("/baby/update", hidentity.BabyUpdate)
	auth.POST("/baby/delete", hidentity.BabyDelete)
	auth.GET("/baby/list", hidentity.BabyList)

	read := middleware.RequireBabyRole(identity.AccessRead)
	write := middleware.RequireBabyRole(identity.AccessWrite)
	owner := middleware.RequireBabyRole(identity.AccessOwner)

	auth.POST("/record/create", write, hrecord.RecordCreate)
	auth.POST("/record/update", hrecord.RecordUpdate)
	auth.POST("/record/delete", hrecord.RecordDelete)
	auth.GET("/record/list", read, hrecord.RecordList)
	auth.GET("/record/detail", hrecord.RecordDetail)
	auth.GET("/record/map_points", read, hrecord.RecordMapPoints)
	auth.GET("/record/reverse_geocode", hrecord.RecordReverseGeocode)

	auth.POST("/milestone/mark", write, hgrowth.MilestoneMark)
	auth.GET("/milestone/list", read, hgrowth.MilestoneList)
	auth.POST("/growth/add", write, hgrowth.GrowthAdd)
	auth.GET("/growth/curve", read, hgrowth.GrowthCurve)

	auth.GET("/gift/countdown", read, hgift.GiftCountdown)
	auth.POST("/gift/countdown/note", write, hgift.GiftCountdownNote)
	auth.POST("/gift/care/add", write, hgift.GiftCareAdd)
	auth.GET("/gift/care/list", read, hgift.GiftCareList)
	auth.GET("/gift/care/report", read, hgift.GiftCareReport)
	auth.POST("/gift/capsule/save", write, hgift.GiftCapsuleSave)
	auth.GET("/gift/capsule/list", read, hgift.GiftCapsuleList)
	auth.GET("/gift/capsule/edit", hgift.GiftCapsuleEdit)
	auth.GET("/gift/album", read, hgift.GiftAlbum)
	auth.POST("/gift/comment", hgift.GiftCommentAdd)
	auth.POST("/gift/comment/delete", hgift.GiftCommentDelete)
	auth.GET("/gift/comment/list", hgift.GiftCommentList)
	auth.POST("/gift/like", hgift.GiftLike)
	auth.GET("/gift/printbook", read, hgift.GiftPrintBook)

	auth.POST("/backup/export", owner, hbackup.BackupExport)
	auth.GET("/backup/status", hbackup.BackupStatus)
	auth.GET("/backup/download", hbackup.BackupDownload)
	auth.POST("/backup/import", owner, hbackup.BackupImport)

	auth.GET("/weekly", read, hexplore.WeeklyGet)
	auth.POST("/weekly/generate", write, hexplore.WeeklyGenerate)
	auth.POST("/weekly/save", write, hexplore.WeeklySave)
	auth.GET("/family/tree", owner, hexplore.TreeList)
	auth.POST("/family/tree", owner, hexplore.TreeAdd)
	auth.GET("/physical/list", read, hexplore.PhysicalList)
	auth.POST("/physical/add", write, hexplore.PhysicalAdd)

	open := e.Group("/snow", middleware.OptionalLogin)
	open.GET("/ab/layer/list", hab.LayerList)
	open.POST("/ab/layer/save", hab.LayerSave)
	open.POST("/ab/layer/delete", hab.LayerDelete)
	open.GET("/ab/experiment/list", hab.ExperimentList)
	open.GET("/ab/experiment/detail", hab.ExperimentDetail)
	open.POST("/ab/experiment/save", hab.ExperimentSave)
	open.POST("/ab/experiment/status", hab.ExperimentStatus)
	open.POST("/ab/experiment/delete", hab.ExperimentDelete)
	open.GET("/ab/whitelist/list", hab.WhitelistList)
	open.POST("/ab/whitelist/save", hab.WhitelistSave)
	open.POST("/ab/whitelist/delete", hab.WhitelistDelete)
	open.POST("/ab/assign", hab.Assign)
	open.POST("/ab/track", hab.Track)
	open.GET("/ab/report", hab.Report)
	open.POST("/ab/seed", hab.Seed)

	open.GET("/dd/list", hdd.List)
	open.POST("/dd/seed", hdd.Seed)
	open.POST("/dd/upload", hdd.Upload)
	open.GET("/dd/detail", hdd.Detail)
	open.GET("/dd/overview", hdd.Overview)
	open.GET("/dd/rows", hdd.Rows)
	open.GET("/dd/chart", hdd.Chart)
	open.GET("/dd/export", hdd.Export)
	open.POST("/dd/delete", hdd.Delete)

	open.GET("/delivery/list", hdelivery.DeliveryList)
	open.GET("/delivery/detail", hdelivery.DeliveryDetail)
	open.GET("/delivery/projects/stats", hdelivery.DeliveryStats)
	open.POST("/delivery/gate/run", hdelivery.DeliveryGateRun)
	open.GET("/code_layer/scan", hcodelayer.Scan)
	open.GET("/skill/list", hskill.SkillList)
	open.GET("/skill/detail", hskill.SkillDetail)
	open.POST("/skill/create", hskill.SkillCreate)
	open.POST("/skill/delete", hskill.SkillDelete)
	open.POST("/skill/validate", hskill.SkillValidate)
	open.POST("/skill/apply_hint", hskill.SkillApplyHint)
	open.GET("/skill/eval", hskill.SkillEvalGet)
	open.POST("/skill/eval/save", hskill.SkillEvalSave)
	open.POST("/skill/eval/seed", hskill.SkillEvalSeed)

	open.GET("/data_collect/records", hdatacollect.List)
	open.POST("/data_collect/record", hdatacollect.Create)
	open.PATCH("/data_collect/record/:id", hdatacollect.Update)
	open.DELETE("/data_collect/record/:id", hdatacollect.Delete)
	open.POST("/data_collect/run", hdatacollect.Run)
	open.PUT("/data_collect/schedule", hdatacollect.Schedule)
	open.GET("/data_collect/product_types", hdatacollect.ProductTypes)
	open.GET("/data_collect/open/drama_pack.json", hdatacollect.OpenDrama)
	open.GET("/data_collect/open/product_price_pack.json", hdatacollect.OpenPrices)

	open.GET("/tech_info/list", htechinfo.List)
	open.POST("/tech_info/run", htechinfo.Run)
	open.PUT("/tech_info/schedule", htechinfo.Schedule)
	open.GET("/tech_info/pending_summary", htechinfo.PendingSummary)
	open.PATCH("/tech_info/item/:id/summary", htechinfo.SetSummary)

	open.GET("/secondbrain/list", hsecondbrain.List)
	open.POST("/secondbrain/create", hsecondbrain.Create)
	open.PATCH("/secondbrain/:id", hsecondbrain.Patch)
	open.DELETE("/secondbrain/:id", hsecondbrain.Delete)
	open.POST("/secondbrain/share/:id", hsecondbrain.Share)
	open.GET("/secondbrain/share/:token", hsecondbrain.GetShare)

	open.GET("/intel/list", hintel.List)
	open.POST("/intel/rules", hintel.CreateRule)
	open.PATCH("/intel/rules/:id", hintel.UpdateRule)
	open.DELETE("/intel/rules/:id", hintel.DeleteRule)
	open.POST("/intel/run", hintel.Run)
	open.POST("/intel/set_pro", hintel.SetPro)

	e.POST("/snow/router/trace", hrouter.TraceRouterHandler)
	e.POST("/snow/router/get", hrouter.GetRouterInfoHandler)
	return nil
}

package snow_world

import (
	"path/filepath"

	"github.com/gin-gonic/gin"
	hab "github.com/glstr/futty_golang/back_end/projects/common/handler/abtest"
	had "github.com/glstr/futty_golang/back_end/projects/common/handler/adplatform"
	hdd "github.com/glstr/futty_golang/back_end/projects/common/handler/datadisplay"
	hbackup "github.com/glstr/futty_golang/back_end/projects/baby/handler/backup"
	hchat "github.com/glstr/futty_golang/back_end/projects/common/handler/chat"
	hcmd "github.com/glstr/futty_golang/back_end/projects/common/handler/cmd"
	hcodelayer "github.com/glstr/futty_golang/back_end/projects/codelayer/handler/codelayer"
	hdatacollect "github.com/glstr/futty_golang/back_end/projects/datacollect/handler/datacollect"
	hclipper "github.com/glstr/futty_golang/back_end/projects/clipper/handler/clipper"
	hcontract "github.com/glstr/futty_golang/back_end/projects/contract/handler/contract"
	hdevtool "github.com/glstr/futty_golang/back_end/projects/devtool/handler/devtool"
	hnewsletter "github.com/glstr/futty_golang/back_end/projects/newsletter/handler/newsletter"
	hairesume "github.com/glstr/futty_golang/back_end/projects/airesume/handler/airesume"
	hcourses "github.com/glstr/futty_golang/back_end/projects/courses/handler/courses"
	hintel "github.com/glstr/futty_golang/back_end/projects/intel/handler/intel"
	hsecondbrain "github.com/glstr/futty_golang/back_end/projects/secondbrain/handler/secondbrain"
	htemplates "github.com/glstr/futty_golang/back_end/projects/templates/handler/templates"
	hstoryjokes "github.com/glstr/futty_golang/back_end/projects/storyjokes/handler/storyjokes"
	htechinfo "github.com/glstr/futty_golang/back_end/projects/techinfo/handler/techinfo"
	hdebug "github.com/glstr/futty_golang/back_end/projects/common/handler/debug"
	hdelivery "github.com/glstr/futty_golang/back_end/projects/aicoding/handler/delivery"
	hdrama "github.com/glstr/futty_golang/back_end/projects/drama/handler/drama"
	hexplore "github.com/glstr/futty_golang/back_end/projects/baby/handler/explore"
	hblog "github.com/glstr/futty_golang/back_end/projects/blog/handler/blog"
	hformula "github.com/glstr/futty_golang/back_end/projects/formula/handler/formula"
	hgift "github.com/glstr/futty_golang/back_end/projects/baby/handler/gift"
	hgrowth "github.com/glstr/futty_golang/back_end/projects/baby/handler/growth"
	hidentity "github.com/glstr/futty_golang/back_end/projects/baby/handler/identity"
	himap "github.com/glstr/futty_golang/back_end/projects/imap/handler/imap"
	hmaterial "github.com/glstr/futty_golang/back_end/projects/common/handler/material"
	hmedia "github.com/glstr/futty_golang/back_end/projects/common/handler/media"
	hnovel "github.com/glstr/futty_golang/back_end/projects/novel/handler/novel"
	hproduct "github.com/glstr/futty_golang/back_end/projects/pay/handler/product"
	hportrait "github.com/glstr/futty_golang/back_end/projects/common/handler/portrait"
	hrecommend "github.com/glstr/futty_golang/back_end/projects/common/handler/recommend"
	hrecord "github.com/glstr/futty_golang/back_end/projects/baby/handler/record"
	hrouter "github.com/glstr/futty_golang/back_end/projects/common/handler/router"
	hskill "github.com/glstr/futty_golang/back_end/projects/skill/handler/skill"
	hvideo "github.com/glstr/futty_golang/back_end/projects/common/handler/video"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/projects/baby/service/identity"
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

	auth.POST("/blog/save", hblog.BlogSave)
	auth.POST("/blog/publish", hblog.BlogPublish)
	auth.POST("/blog/unpublish", hblog.BlogUnpublish)
	auth.POST("/blog/delete", hblog.BlogDelete)
	auth.GET("/blog/revisions", hblog.BlogRevisions)
	auth.POST("/blog/restore", hblog.BlogRestore)
	auth.GET("/blog/stats", hblog.BlogStats)

	open := e.Group("/snow", middleware.OptionalLogin)
	open.POST("/imap/room/create", himap.RoomCreate)
	open.POST("/imap/room/join", himap.RoomJoin)
	open.GET("/imap/room/state", himap.RoomState)
	open.POST("/imap/room/leave", himap.RoomLeave)
	open.POST("/imap/room/sync", himap.RoomSync)
	open.GET("/imap/route", himap.Route)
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

	open.GET("/ad/account/list", had.NetworkList)
	open.POST("/ad/account/save", had.AccountSave)
	open.POST("/ad/account/delete", had.AccountDelete)
	open.POST("/ad/revenue/sync", had.RevenueSync)
	open.POST("/ad/revenue/sample", had.RevenueSample)
	open.GET("/ad/revenue/summary", had.RevenueSummary)
	open.GET("/formula/list", hformula.FormulaList)
	open.GET("/formula/detail", hformula.FormulaDetail)
	open.POST("/formula/create", hformula.FormulaCreate)
	open.POST("/formula/update", hformula.FormulaUpdate)
	open.POST("/formula/delete", hformula.FormulaDelete)
	open.POST("/formula/preview", hformula.FormulaPreview)

	open.GET("/blog/list", hblog.BlogList)
	open.GET("/blog/detail", hblog.BlogDetail)
	open.POST("/blog/view", hblog.BlogView)
	open.GET("/blog/reading_history", hblog.BlogReadingHistoryGet)
	open.POST("/blog/reading_history", hblog.BlogReadingHistoryPost)
	open.GET("/product/list", hproduct.ProductList)
	open.POST("/product/create", hproduct.ProductCreate)
	open.POST("/product/update", hproduct.ProductUpdate)
	open.POST("/product/delete", hproduct.ProductDelete)
	open.POST("/product/paywall", hproduct.ProductPaywall)
	open.GET("/stripe/callback/list", hproduct.StripeCallbackList)
	open.GET("/novel/list", hnovel.NovelList)
	open.POST("/novel/create", hnovel.NovelCreate)
	open.GET("/novel/detail", hnovel.NovelDetail)
	open.POST("/novel/save", hnovel.NovelSave)
	open.POST("/novel/delete", hnovel.NovelDelete)
	open.POST("/novel/ensure_demo", hnovel.NovelEnsureDemo)
	open.POST("/novel/playstate", hnovel.NovelPlayState)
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

	open.GET("/drama/project/list", hdrama.ProjectList)
	open.POST("/drama/project/create", hdrama.ProjectCreate)
	open.GET("/drama/project/detail", hdrama.ProjectDetail)
	open.POST("/drama/project/advance", hdrama.ProjectAdvance)
	open.POST("/drama/project/queue/pause", hdrama.QueuePause)
	open.POST("/drama/project/queue/resume", hdrama.QueueResume)
	open.POST("/drama/script/generate", hdrama.ScriptGenerate)
	open.POST("/drama/script/save", hdrama.ScriptSave)
	open.POST("/drama/asset/upsert", hdrama.AssetUpsert)
	open.POST("/drama/episode/storyboard", hdrama.Storyboard)
	open.POST("/drama/shot/action", hdrama.ShotAction)
	open.POST("/drama/compose/run", hdrama.Compose)
	open.POST("/drama/qa/submit", hdrama.QASubmit)

	open.GET("/portrait/users", hportrait.Users)
	open.GET("/portrait/user", hportrait.User)
	open.POST("/portrait/event", hportrait.Event)
	open.POST("/portrait/tag", hportrait.Tag)
	open.GET("/portrait/segments", hportrait.Segments)
	open.POST("/portrait/segment/save", hportrait.SaveSegment)
	open.POST("/portrait/segment/delete", hportrait.DeleteSegment)
	open.GET("/portrait/segment", hportrait.Segment)
	open.POST("/portrait/reset", hportrait.Reset)

	open.GET("/recommend/users", hrecommend.Users)
	open.GET("/recommend/items", hrecommend.Items)
	open.POST("/recommend/item/save", hrecommend.SaveItem)
	open.POST("/recommend/item/status", hrecommend.SetStatus)
	open.POST("/recommend/feed", hrecommend.Feed)
	open.POST("/recommend/event", hrecommend.Record)
	open.GET("/recommend/profile", hrecommend.Profile)
	open.GET("/recommend/activity", hrecommend.Activity)
	open.GET("/recommend/weights", hrecommend.GetWeights)
	open.POST("/recommend/weights", hrecommend.SetWeights)
	open.GET("/recommend/pins", hrecommend.Pins)
	open.POST("/recommend/pin", hrecommend.SetPin)
	open.GET("/recommend/blacklist", hrecommend.Blacklist)
	open.POST("/recommend/blacklist", hrecommend.SetBlack)
	open.GET("/recommend/metrics", hrecommend.Metrics)
	open.GET("/recommend/replay", hrecommend.Replay)
	open.POST("/recommend/reset", hrecommend.Reset)
	open.GET("/drama/provider/config", hdrama.ProviderConfigGet)
	open.POST("/drama/provider/config", hdrama.ProviderConfigSave)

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
	open.GET("/story_jokes/list", hstoryjokes.List)
	open.POST("/story_jokes/run", hstoryjokes.Run)
	open.PUT("/story_jokes/schedule", hstoryjokes.Schedule)

	open.GET("/contract/workspace", hcontract.Workspace)
	open.GET("/contract/list", hcontract.List)
	open.POST("/contract/create", hcontract.Create)
	open.PATCH("/contract/:id", hcontract.Update)
	open.DELETE("/contract/:id", hcontract.Delete)
	open.GET("/contract/export", hcontract.Export)
	open.POST("/contract/import", hcontract.Import)
	open.POST("/contract/set_pro", hcontract.SetPro)

	open.GET("/clipper/list", hclipper.List)
	open.POST("/clipper/create", hclipper.Create)
	open.DELETE("/clipper/:id", hclipper.Delete)
	open.POST("/clipper/set_pro", hclipper.SetPro)

	open.POST("/devtool/convert", hdevtool.Convert)
	open.GET("/devtool/usage", hdevtool.Usage)
	open.POST("/devtool/key", hdevtool.EnsureKey)

	open.GET("/templates/list", htemplates.List)
	open.GET("/templates/detail/:id", htemplates.Detail)
	open.POST("/templates/unlock", htemplates.Unlock)
	open.GET("/templates/download/:id", htemplates.Download)

	open.GET("/secondbrain/list", hsecondbrain.List)
	open.POST("/secondbrain/create", hsecondbrain.Create)
	open.PATCH("/secondbrain/:id", hsecondbrain.Patch)
	open.DELETE("/secondbrain/:id", hsecondbrain.Delete)
	open.POST("/secondbrain/share/:id", hsecondbrain.Share)
	open.GET("/secondbrain/share/:token", hsecondbrain.GetShare)

	open.GET("/newsletter/list", hnewsletter.List)
	open.GET("/newsletter/detail", hnewsletter.Detail)
	open.POST("/newsletter/save", hnewsletter.Save)
	open.POST("/newsletter/publish", hnewsletter.Publish)
	open.POST("/newsletter/subscribe", hnewsletter.Subscribe)
	open.GET("/newsletter/rss.xml", hnewsletter.RSS)

	open.GET("/ai_resume/workspace", hairesume.Workspace)
	open.POST("/ai_resume/rewrite", hairesume.Rewrite)
	open.POST("/ai_resume/set_pro", hairesume.SetPro)
	open.POST("/ai_resume/buy_credits", hairesume.BuyCredits)

	open.GET("/courses/list", hcourses.List)
	open.GET("/courses/detail/:id", hcourses.Detail)
	open.POST("/courses/mark_lesson", hcourses.MarkLesson)
	open.POST("/courses/set_pro", hcourses.SetPro)

	open.GET("/intel/list", hintel.List)
	open.POST("/intel/rules", hintel.CreateRule)
	open.PATCH("/intel/rules/:id", hintel.UpdateRule)
	open.DELETE("/intel/rules/:id", hintel.DeleteRule)
	open.POST("/intel/run", hintel.Run)
	open.POST("/intel/set_pro", hintel.SetPro)

	e.GET("/snow/paywall/list", hproduct.PaywallList)
	e.GET("/snow/pay/providers", hproduct.PayProviders)
	e.POST("/snow/pay/checkout", hproduct.PayCheckout)
	e.POST("/snow/pay/confirm_mock", hproduct.PayConfirmMock)
	e.GET("/snow/pay/order", hproduct.PayOrder)
	e.POST("/snow/stripe/webhook", hproduct.StripeWebhook)
	e.POST("/snow/paypal/webhook", hproduct.PayPalWebhook)
	e.POST("/snow/apple/webhook", hproduct.AppleWebhook)
	e.POST("/snow/google/webhook", hproduct.GoogleWebhook)

	e.POST("/snow/router/trace", hrouter.TraceRouterHandler)
	e.POST("/snow/router/get", hrouter.GetRouterInfoHandler)
	return nil
}

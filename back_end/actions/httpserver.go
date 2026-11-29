package actions

import (
	"net/http"

	"github.com/glstr/futty_golang/back_end/application/snow_world"
	"github.com/glstr/futty_golang/back_end/infra/global"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	"github.com/glstr/futty_golang/back_end/infra/db/seaweedfs"
	svcab "github.com/glstr/futty_golang/back_end/projects/common/service/abtest"
	svcad "github.com/glstr/futty_golang/back_end/projects/common/service/adplatform"
	svcdd "github.com/glstr/futty_golang/back_end/projects/common/service/datadisplay"
	svcbackup "github.com/glstr/futty_golang/back_end/projects/baby/service/backup"
	svcexplore "github.com/glstr/futty_golang/back_end/projects/baby/service/explore"
	svcblog "github.com/glstr/futty_golang/back_end/projects/blog/service/blog"
	svcformula "github.com/glstr/futty_golang/back_end/projects/formula/service/formula"
	svcgift "github.com/glstr/futty_golang/back_end/projects/baby/service/gift"
	svcgrowth "github.com/glstr/futty_golang/back_end/projects/baby/service/growth"
	svcidentity "github.com/glstr/futty_golang/back_end/projects/baby/service/identity"
	svcmedia "github.com/glstr/futty_golang/back_end/projects/common/service/media"
	svcproduct "github.com/glstr/futty_golang/back_end/projects/pay/service/product"
	svcrecord "github.com/glstr/futty_golang/back_end/projects/baby/service/record"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

var (
	map2InitFunc = map[string]func() error{
		"conf":   initConf,
		"log":    initLog,
		"client": initClientResource,
		"pprof":  initPprof,
		"schema": initDBSchema,
	}
)

func initConf() error {
	confPath := utils.ResolveConfPath()
	return global.GConfig.Load(confPath)
}

func initLog() error {
	logPath := global.GConfig.LogConf.LogPath
	option := &logger.LogOption{
		LogPath: logPath,
	}
	return logger.InitLogger(option)
}

func initClientResource() error {
	if err := global.GCliResource.Init(&global.GConfig); err != nil {
		return err
	}
	fsConf := global.GConfig.SeaweedFSConf
	if fsConf.FilerURL == "" {
		return nil
	}
	if err := seaweedfs.Init(&seaweedfs.SeaweedFSConfig{
		FilerURL:  fsConf.FilerURL,
		MasterURL: fsConf.MasterURL,
	}); err != nil {
		logger.Warn("init seaweedfs client failed: %v (skip, local media fallback)", err)
	}
	return nil
}

func initPprof() error {
	go func() {
		err := http.ListenAndServe(":8764", nil)
		if err != nil {
			logger.Warn("initPprof ListenAndServe :8764 failed: %v (skip, HTTP server still OK)", err)
		}
	}()
	return nil
}

func initDBSchema() error {
	if global.GCliResource.SqlDB == nil {
		logger.Warn("initDBSchema skip: SqlDB not initialized (MySQL may not be configured)")
		return nil
	}
	if err := svcmedia.GetLocalPictureService().InitSchema(); err != nil {
		logger.Warn("initDBSchema CreateTable local_picture_metadata failed: %v (skip, HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema local_picture_metadata ensured")
	}
	if err := svcidentity.GetBabyService().InitSchema(); err != nil {
		logger.Warn("initDBSchema CreateTable baby_profile failed: %v (skip, HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema baby_profile ensured")
	}
	if err := svcrecord.GetRecordService().InitSchema(); err != nil {
		logger.Warn("initDBSchema CreateTable record/record_media failed: %v (HTTP server still OK, but record APIs may return 500 until tables are created)", err)
	} else {
		logger.Notice("initDBSchema record/record_media ensured")
	}
	if err := svcidentity.GetAccountService().InitSchema(); err != nil {
		logger.Warn("initDBSchema CreateTable user_account failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema user_account ensured")
	}
	if err := svcidentity.GetJournalService().InitSchema(); err != nil {
		logger.Warn("initDBSchema CreateTable journal failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema journal ensured")
	}
	if err := svcidentity.GetFamilyService().InitSchema(); err != nil {
		logger.Warn("initDBSchema CreateTable family failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema family ensured")
	}
	if err := svcgrowth.GetMilestoneService().InitSchema(); err != nil {
		logger.Warn("initDBSchema milestone failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema milestone ensured")
	}
	if err := svcgrowth.GetGrowthService().InitSchema(); err != nil {
		logger.Warn("initDBSchema growth failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema growth ensured")
	}
	if err := svcgift.GetGiftService().InitSchema(); err != nil {
		logger.Warn("initDBSchema gift failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema gift ensured")
	}
	if err := svcbackup.GetBackupService().InitSchema(); err != nil {
		logger.Warn("initDBSchema backup failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema backup ensured")
	}
	if err := svcexplore.GetExploreService().InitSchema(); err != nil {
		logger.Warn("initDBSchema explore failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema explore ensured")
	}
	if err := svcproduct.GetProductService().InitSchema(); err != nil {
		logger.Warn("initDBSchema product failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema product/pay_order ensured")
	}
	if err := svcformula.GetFormulaService().InitSchema(); err != nil {
		logger.Warn("initDBSchema wall_formula failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema wall_formula ensured")
	}
	if err := svcblog.GetBlogService().InitSchema(); err != nil {
		logger.Warn("initDBSchema blog tables failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema blog tables ensured")
	}
	if err := svcad.GetService().InitSchema(); err != nil {
		logger.Warn("initDBSchema adplatform failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema ad_network_account/ad_revenue_daily ensured")
	}
	if err := svcab.GetService().InitSchema(); err != nil {
		logger.Warn("initDBSchema abtest failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema ab_layer/ab_experiment/ab_whitelist/ab_event ensured")
		if _, serr := svcab.GetService().Seed(); serr != nil {
			logger.Warn("abtest seed failed: %v", serr)
		}
	}
	if err := svcdd.GetService().InitSchema(); err != nil {
		logger.Warn("initDBSchema datadisplay failed: %v (HTTP server still OK)", err)
	} else {
		logger.Notice("initDBSchema dd_dataset ensured")
		if _, serr := svcdd.GetService().Seed(); serr != nil {
			logger.Warn("datadisplay seed failed: %v", serr)
		}
	}
	return nil
}

func initModule() error {
	order := []string{"conf", "log", "client", "schema", "pprof"}
	for _, k := range order {
		initFunc, ok := map2InitFunc[k]
		if !ok {
			continue
		}
		err := initFunc()
		if err != nil {
			return err
		}
	}
	return nil
}

func StartHttpServer() error {
	err := initModule()
	if err != nil {
		panic(err)
	}

	logger.Notice("start http service")
	err = snow_world.StartHttpServer()
	if err != nil {
		panic(err)
	}
	return nil
}

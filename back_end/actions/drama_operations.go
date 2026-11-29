package actions

import (
	"github.com/glstr/futty_golang/back_end/application/drama_operations"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svcad "github.com/glstr/futty_golang/back_end/projects/drama_operations/service/ad"
	svcproduct "github.com/glstr/futty_golang/back_end/projects/drama_operations/service/product"
	"github.com/urfave/cli/v2"
)

func ActionDramaOperations(ctx *cli.Context) error {
	for _, k := range []string{"conf", "log", "client"} {
		if fn, ok := map2InitFunc[k]; ok {
			if err := fn(); err != nil {
				panic(err)
			}
		}
	}
	if err := svcproduct.GetProductService().InitSchema(); err != nil {
		logger.Warn("initDBSchema product failed: %v (drama_operations still starting)", err)
	} else {
		logger.Notice("initDBSchema product/pay_order ensured")
	}
	if err := svcad.GetService().InitSchema(); err != nil {
		logger.Warn("initDBSchema ad failed: %v (drama_operations still starting)", err)
	} else {
		logger.Notice("initDBSchema ad_network_account/ad_revenue_daily ensured")
	}
	logger.Notice("start drama_operations service")
	if err := drama_operations.Start(); err != nil {
		panic(err)
	}
	return nil
}

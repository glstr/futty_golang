package actions

import (
	"github.com/glstr/futty_golang/back_end/application/drama_seller"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	"github.com/urfave/cli/v2"
)

// ActionDramaSeller 独立进程占位：暂无业务路由。
func ActionDramaSeller(ctx *cli.Context) error {
	for _, k := range []string{"conf", "log"} {
		if fn, ok := map2InitFunc[k]; ok {
			if err := fn(); err != nil {
				panic(err)
			}
		}
	}
	logger.Notice("start drama_seller service")
	if err := drama_seller.Start(); err != nil {
		panic(err)
	}
	return nil
}

package actions

import (
	"github.com/glstr/futty_golang/back_end/application/drama_maker"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	"github.com/urfave/cli/v2"
)

// ActionDramaMaker 独立进程：短剧台 / 小说 / 地图 / 笑话抓取。
func ActionDramaMaker(ctx *cli.Context) error {
	for _, k := range []string{"conf", "log"} {
		if fn, ok := map2InitFunc[k]; ok {
			if err := fn(); err != nil {
				panic(err)
			}
		}
	}
	logger.Notice("start drama_maker service")
	if err := drama_maker.Start(); err != nil {
		panic(err)
	}
	return nil
}

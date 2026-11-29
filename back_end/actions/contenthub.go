package actions

import (
	"github.com/glstr/futty_golang/back_end/application/contenthub"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	"github.com/urfave/cli/v2"
)

// ActionContentHub 轻量启动：只加载 conf+log，不占 pprof/MySQL，与 snow httpserver 解耦。
func ActionContentHub(ctx *cli.Context) error {
	for _, k := range []string{"conf", "log"} {
		if fn, ok := map2InitFunc[k]; ok {
			if err := fn(); err != nil {
				panic(err)
			}
		}
	}
	logger.Notice("start contenthub service")
	if err := contenthub.Start(); err != nil {
		panic(err)
	}
	return nil
}

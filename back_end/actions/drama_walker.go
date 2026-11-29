package actions

import (
	"github.com/glstr/futty_golang/back_end/application/drama_walker"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	"github.com/urfave/cli/v2"
)

func ActionDramaWalker(ctx *cli.Context) error {
	for _, k := range []string{"conf", "log", "client"} {
		if fn, ok := map2InitFunc[k]; ok {
			if err := fn(); err != nil {
				panic(err)
			}
		}
	}
	logger.Notice("start drama_walker service")
	if err := drama_walker.Start(); err != nil {
		panic(err)
	}
	return nil
}

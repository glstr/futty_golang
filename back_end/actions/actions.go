package actions

import (
	"github.com/glstr/futty_golang/back_end/infra/logger"
	"github.com/urfave/cli/v2"
)

func ActionHttpServer(ctx *cli.Context) error {
	if err := initModule(); err != nil {
		panic(err)
	}
	logger.Notice("start http service")
	if err := StartHttpServer(); err != nil {
		panic(err)
	}

	return nil
}

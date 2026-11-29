package main

import (
	_ "net/http/pprof"

	"os"

	"github.com/glstr/futty_golang/back_end/actions"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:   "snow",
		Usage:  "run services",
		Action: actions.ActionHttpServer,
		Commands: []*cli.Command{
			{
				Name:   "httpserver",
				Usage:  "start http server",
				Action: actions.ActionHttpServer,
			},
			{
				Name:    "init-mysql-schema",
				Aliases: []string{"initschema"},
				Usage:   "initialize MySQL tables (CREATE TABLE IF NOT EXISTS)",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "conf", Aliases: []string{"c"}, Usage: "path to snow.conf"},
					&cli.StringFlag{Name: "dump-sql", Usage: "dump CREATE TABLE DDLs to this .sql file (no DB)"},
					&cli.StringFlag{Name: "only", Usage: "comma-separated schema/table names; empty=all"},
					&cli.BoolFlag{Name: "verbose", Aliases: []string{"v"}, Usage: "verbose output"},
					&cli.BoolFlag{Name: "dry", Usage: "print steps without executing"},
				},
				Action: actions.ActionInitMysqlSchema,
			},
			{
				Name:   "contenthub",
				Usage:  "start Content Hub API (video/novel catalog, :8883)",
				Action: actions.ActionContentHub,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		panic(err)
	}
}

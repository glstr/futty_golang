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
				Name:   "drama_walker",
				Usage:  "start drama_walker user API (:8883)",
				Action: actions.ActionDramaWalker,
			},
			{
				Name:   "drama_operations",
				Usage:  "start drama_operations config API (:8886)",
				Action: actions.ActionDramaOperations,
			},
			{
				Name:   "drama_maker",
				Usage:  "start drama_maker API (drama/novel/imap/story_jokes, :8884)",
				Action: actions.ActionDramaMaker,
			},
			{
				Name:   "drama_seller",
				Usage:  "start drama_seller API (placeholder, :8885)",
				Action: actions.ActionDramaSeller,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		panic(err)
	}
}

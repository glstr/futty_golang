package actions

import (
	"github.com/glstr/futty_golang/back_end/application/initschema"
	"github.com/urfave/cli/v2"
)

// ActionInitMysqlSchema 由 `snow init-mysql-schema` 触发。
// 后续 Go 脚本工具同样：logic 放 application/<name>，这里只解析 flag 并调用 Run。
func ActionInitMysqlSchema(ctx *cli.Context) error {
	return initschema.Run(initschema.Options{
		ConfPath: ctx.String("conf"),
		DumpSQL:  ctx.String("dump-sql"),
		Only:     ctx.String("only"),
		Verbose:  ctx.Bool("verbose"),
		DryRun:   ctx.Bool("dry"),
	})
}

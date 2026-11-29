package initschema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/glstr/futty_golang/back_end/infra/global"
	rab "github.com/glstr/futty_golang/back_end/projects/common/repo/abtest"
	rad "github.com/glstr/futty_golang/back_end/projects/common/repo/adplatform"
	rdd "github.com/glstr/futty_golang/back_end/projects/common/repo/datadisplay"
	rblog "github.com/glstr/futty_golang/back_end/projects/blog/repo/blog"
	rformula "github.com/glstr/futty_golang/back_end/projects/formula/repo/formula"
	rdata "github.com/glstr/futty_golang/back_end/projects/baby/repo/identity"
	rmedia "github.com/glstr/futty_golang/back_end/projects/common/repo/media"
	rproduct "github.com/glstr/futty_golang/back_end/projects/pay/repo/product"
	rrecord "github.com/glstr/futty_golang/back_end/projects/baby/repo/record"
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

type Options struct {
	ConfPath string
	DumpSQL  string
	Only     string
	Verbose  bool
	DryRun   bool
}

var tableDDLs = []struct {
	name string
	sql  string
}{
	{rmedia.LocalPictureTableName, rmedia.CreateLocalPictureTableDDL()},
	{rdata.BabyProfileTableName, rdata.CreateBabyProfileTableDDL()},
	{rrecord.RecordTableName, rrecord.CreateRecordTableDDL()},
	{rrecord.RecordMediaTableName, rrecord.CreateRecordMediaTableDDL()},
	{rrecord.TagDefinitionTableName, rrecord.CreateTagDefinitionTableDDL()},
	{rrecord.RecordTagTableName, rrecord.CreateRecordTagTableDDL()},
	{"product", rproduct.CreateProductTableDDL()},
	{"pay_order", rproduct.CreatePayOrderTableDDL()},
	{"pay_subscription", rproduct.CreatePaySubscriptionTableDDL()},
	{"stripe_event", rproduct.CreateStripeEventTableDDL()},
	{rformula.WallFormulaTableName, rformula.CreateWallFormulaTableDDL()},
	{rblog.BlogPostTableName, rblog.CreateBlogPostTableDDL()},
	{rblog.BlogPostRevisionTableName, rblog.CreateBlogPostRevisionTableDDL()},
	{rblog.BlogReadingHistoryTableName, rblog.CreateBlogReadingHistoryTableDDL()},
	{rblog.BlogViewDailyTableName, rblog.CreateBlogViewDailyTableDDL()},
	{rblog.BlogViewFingerprintTableName, rblog.CreateBlogViewFingerprintTableDDL()},
	{rad.AccountTable, rad.CreateAccountTableDDL()},
	{rad.RevenueTable, rad.CreateRevenueTableDDL()},
	{rab.LayerTable, rab.CreateLayerTableDDL()},
	{rab.ExperimentTable, rab.CreateExperimentTableDDL()},
	{rab.WhitelistTable, rab.CreateWhitelistTableDDL()},
	{rab.EventTable, rab.CreateEventTableDDL()},
	{rdd.DatasetTable, rdd.CreateDatasetTableDDL()},
}

func Run(opt Options) error {
	if opt.DumpSQL != "" {
		if err := dumpSQLFile(opt.DumpSQL, opt.Only, opt.Verbose); err != nil {
			return fmt.Errorf("dump-sql: %w", err)
		}
		fmt.Printf("✅ DDLs dumped to %s\n", opt.DumpSQL)
		return nil
	}

	confPath := opt.ConfPath
	if confPath == "" {
		confPath = utils.ResolveConfPath()
	}
	if err := global.GConfig.Load(confPath); err != nil {
		return fmt.Errorf("load config[%s]: %w", confPath, err)
	}
	fmt.Printf("📦 Load config from %s, db_host=%s db_name=%s\n",
		confPath, global.GConfig.SqlConf.Host, global.GConfig.SqlConf.DBName)

	if !opt.DryRun {
		if err := global.GCliResource.Init(&global.GConfig); err != nil {
			return fmt.Errorf("init mysql client: %w", err)
		}
		defer func() {
			if global.GCliResource.SqlDB != nil {
				_ = global.GCliResource.SqlDB.Close()
			}
		}()
	}

	schemas := []struct {
		name   string
		create func() error
	}{
		{"LocalPictureService", func() error { return svcmedia.GetLocalPictureService().InitSchema() }},
		{"BabyService", func() error { return svcidentity.GetBabyService().InitSchema() }},
		{"RecordService", func() error { return svcrecord.GetRecordService().InitSchema() }},
		{"AccountService", func() error { return svcidentity.GetAccountService().InitSchema() }},
		{"JournalService", func() error { return svcidentity.GetJournalService().InitSchema() }},
		{"FamilyService", func() error { return svcidentity.GetFamilyService().InitSchema() }},
		{"MilestoneService", func() error { return svcgrowth.GetMilestoneService().InitSchema() }},
		{"GrowthService", func() error { return svcgrowth.GetGrowthService().InitSchema() }},
		{"GiftService", func() error { return svcgift.GetGiftService().InitSchema() }},
		{"BackupService", func() error { return svcbackup.GetBackupService().InitSchema() }},
		{"ExploreService", func() error { return svcexplore.GetExploreService().InitSchema() }},
		{"ProductService", func() error { return svcproduct.GetProductService().InitSchema() }},
		{"FormulaService", func() error { return svcformula.GetFormulaService().InitSchema() }},
		{"BlogService", func() error { return svcblog.GetBlogService().InitSchema() }},
		{"AdService", func() error { return svcad.GetService().InitSchema() }},
		{"AbService", func() error { return svcab.GetService().InitSchema() }},
		{"DataDisplayService", func() error { return svcdd.GetService().InitSchema() }},
	}

	onlySet := parseOnly(opt.Only)
	runCount := 0
	for _, s := range schemas {
		if opt.Verbose || opt.DryRun {
			fmt.Printf("\n--- %s ---\n", s.name)
		}
		if !matchOnly(s.name, onlySet) {
			if opt.Verbose {
				fmt.Printf("   skip: not in --only list\n")
			}
			continue
		}
		if opt.DryRun {
			fmt.Printf("   [dry-run] would call %s.InitSchema()\n", s.name)
			runCount++
			continue
		}
		if err := s.create(); err != nil {
			return fmt.Errorf("%s InitSchema: %w", s.name, err)
		}
		fmt.Printf("✅ %s InitSchema ok\n", s.name)
		runCount++
	}

	fmt.Printf("\n🎉 All done. %d schemas initialized successfully.\n", runCount)
	return nil
}

func parseOnly(s string) map[string]struct{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	m := map[string]struct{}{}
	for _, part := range strings.Split(s, ",") {
		cur := strings.TrimSpace(part)
		if cur != "" {
			m[cur] = struct{}{}
		}
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

func matchOnly(name string, onlySet map[string]struct{}) bool {
	if onlySet == nil {
		return true
	}
	if _, ok := onlySet[name]; ok {
		return true
	}
	for k := range onlySet {
		if k == "baby" && name == "BabyService" {
			return true
		}
		if k == "picture" && name == "LocalPictureService" {
			return true
		}
		if k == "ad" && name == "AdService" {
			return true
		}
		if k == "ab" && name == "AbService" {
			return true
		}
		if (k == "dd" || k == "datadisplay") && name == "DataDisplayService" {
			return true
		}
	}
	return false
}

func dumpSQLFile(path string, onlyTables string, verbose bool) error {
	onlySet := parseOnly(onlyTables)
	var lines []string
	lines = append(lines, "-- snow project DDL dump: CREATE TABLE IF NOT EXISTS")
	lines = append(lines, "-- use utf8mb3, soft-delete via (status, deleted_at)")
	lines = append(lines, "-- power by github.com/glstr/futty_golang")
	lines = append(lines, "SET NAMES utf8mb3;")
	lines = append(lines, "")
	for _, t := range tableDDLs {
		if onlySet != nil {
			if _, ok := onlySet[t.name]; !ok {
				containAlias := false
				for k := range onlySet {
					if k == "baby" && t.name == rdata.BabyProfileTableName {
						containAlias = true
						break
					}
					if (k == "picture" || k == "local_picture") && t.name == rmedia.LocalPictureTableName {
						containAlias = true
						break
					}
					if k == "ad" && (t.name == rad.AccountTable || t.name == rad.RevenueTable) {
						containAlias = true
						break
					}
					if k == "ab" && (t.name == rab.LayerTable || t.name == rab.ExperimentTable ||
						t.name == rab.WhitelistTable || t.name == rab.EventTable) {
						containAlias = true
						break
					}
					if (k == "dd" || k == "datadisplay") && t.name == rdd.DatasetTable {
						containAlias = true
						break
					}
				}
				if !containAlias {
					continue
				}
			}
		}
		if verbose {
			fmt.Printf("-- %s\n%s\n", t.name, t.sql)
		}
		lines = append(lines, fmt.Sprintf("-- Table: %s", t.name))
		lines = append(lines, t.sql)
		lines = append(lines, "")
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

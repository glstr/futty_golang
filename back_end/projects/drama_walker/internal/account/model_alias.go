package account

import (
	contentmodel "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo/model"
	growthmodel "github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/repo/model"
	moneymodel "github.com/glstr/futty_golang/back_end/projects/drama_walker/monetize/repo/model"
	usermodel "github.com/glstr/futty_golang/back_end/projects/drama_walker/user/repo/model"
)

type Device = usermodel.Device
type User = usermodel.User
type Session = usermodel.Session
type History = usermodel.History
type Favorite = usermodel.Favorite

type Wallet = moneymodel.Wallet
type Ledger = moneymodel.Ledger
type VIP = moneymodel.VIP
type Unlock = moneymodel.Unlock
type Order = moneymodel.Order
type CampaignConfig = moneymodel.CampaignConfig
type Sku = moneymodel.Sku

type Checkin = growthmodel.Checkin
type TaskProgress = growthmodel.TaskProgress
type TaskDef = growthmodel.TaskDef

type HomeModule = contentmodel.HomeModule
type BannerConfig = contentmodel.BannerConfig
type TabConfig = contentmodel.TabConfig

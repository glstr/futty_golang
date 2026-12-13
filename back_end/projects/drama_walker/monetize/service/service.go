package service

import (
	contentconst "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/const"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/internal/account"
)

type Ledger = account.Ledger
type Sku = account.Sku
type Campaign = account.Campaign
type CampaignConfig = account.CampaignConfig
type RemainingPackQuote = account.RemainingPackQuote
type Order = account.Order

var (
	ErrParamInvalid  = contentconst.ErrParamInvalid
	ErrUnauthorized  = contentconst.ErrUnauthorized
	ErrForbidden     = contentconst.ErrForbidden
	ErrNotFound      = contentconst.ErrNotFound
	ErrBadType       = contentconst.ErrBadType
	ErrConflict      = contentconst.ErrConflict
	ErrInsufficient  = contentconst.ErrInsufficient
	ErrAlreadyDone   = contentconst.ErrAlreadyDone
	ErrDailyLimit    = contentconst.ErrDailyLimit
	ErrNeedLogin     = contentconst.ErrNeedLogin
	ErrWrongPassword = contentconst.ErrWrongPassword
	ErrUserExists    = contentconst.ErrUserExists
)

// WalletService 处理余额、会员和单集/打包解锁。
type WalletService struct{}

func GetWalletService() *WalletService { return walletSvc }

var walletSvc = &WalletService{}

func (s *WalletService) WalletBalance(userID uint64) (int, error) {
	return account.GetService().WalletBalance(userID)
}

func (s *WalletService) WalletLedger(userID uint64) ([]Ledger, error) {
	return account.GetService().WalletLedger(userID)
}

func (s *WalletService) VIPStatus(userID uint64) (bool, int64, error) {
	return account.GetService().VIPStatus(userID)
}

func (s *WalletService) UnlockCoin(userID uint64, contentType, contentID, unitID string) (int, error) {
	return account.GetService().UnlockCoin(userID, contentType, contentID, unitID)
}

func (s *WalletService) RemainingPackQuote(userID uint64, contentType, contentID string) (*RemainingPackQuote, error) {
	return account.GetService().RemainingPackQuote(userID, contentType, contentID)
}

func (s *WalletService) UnlockRemainingPack(userID uint64, contentType, contentID string) (int, int, int, error) {
	return account.GetService().UnlockRemainingPack(userID, contentType, contentID)
}

// OrderService 处理下单和到账。
type OrderService struct{}

func GetOrderService() *OrderService { return orderSvc }

var orderSvc = &OrderService{}

func (s *OrderService) Checkout(userID uint64, skuID string) (*Order, string, bool, error) {
	return account.GetService().Checkout(userID, skuID)
}

func (s *OrderService) ConfirmMock(userID uint64, orderID string) error {
	return account.GetService().ConfirmMock(userID, orderID)
}

func (s *OrderService) GetSKUs() []Sku {
	return account.GetService().GetSKUs()
}

func (s *OrderService) SaveSKUs(skus []Sku) error {
	return account.GetService().SaveSKUs(skus)
}

// PaywallStrategy 组合在售 SKU 与活动规则。
type PaywallStrategy struct{}

func GetPaywallStrategy() *PaywallStrategy { return paywallStrategy }

var paywallStrategy = &PaywallStrategy{}

func (s *PaywallStrategy) PaywallFor(userID uint64) []Sku {
	return account.GetService().PaywallFor(userID)
}

func (s *PaywallStrategy) CampaignList() []Campaign {
	return account.GetService().CampaignList()
}

func (s *PaywallStrategy) GetCampaignConfigs() []CampaignConfig {
	return account.GetService().GetCampaignConfigs()
}

func (s *PaywallStrategy) SaveCampaignConfigs(list []CampaignConfig) error {
	return account.GetService().SaveCampaignConfigs(list)
}

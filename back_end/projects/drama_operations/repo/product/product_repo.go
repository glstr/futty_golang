package product

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

const (
	ProductKindOnce = uint8(1)
	ProductKindSub  = uint8(2)

	IntervalNone  = uint8(0)
	IntervalMonth = uint8(1)
	IntervalYear  = uint8(2)
	IntervalDay   = uint8(3)

	OrderCreated  = uint8(1)
	OrderPaid     = uint8(2)
	OrderCanceled = uint8(3)
	OrderFailed   = uint8(4)

	CallbackApplied   = uint8(1)
	CallbackDuplicate = uint8(2)
	CallbackFailed    = uint8(3)
	CallbackRejected  = uint8(4)
)

type Product struct {
	ID                 uint64 `json:"id"`
	Kind               uint8  `json:"kind"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	AmountCents        uint32 `json:"amount_cents"`
	Currency           string `json:"currency"`
	IntervalUnit       uint8  `json:"interval"`
	OnPaywall          uint8  `json:"-"`
	SortIndex          int    `json:"sort_index"`
	StripeProductID    string `json:"stripe_product_id,omitempty"`
	StripePriceID      string `json:"stripe_price_id,omitempty"`
	IntroAmountCents   uint32 `json:"intro_amount_cents"`
	IntroPeriods       uint16 `json:"intro_periods"`
	StripeCouponID     string `json:"-"`
	StripeIntroPriceID string `json:"-"`
	CreatedBy          uint64 `json:"-"`
	CreatedAt          uint64 `json:"-"`
	UpdatedAt          uint64 `json:"-"`
	DeletedAt          uint64 `json:"-"`
}

type PayOrder struct {
	ID                   uint64
	ProductID            uint64
	Kind                 uint8
	AmountCents          uint32
	Currency             string
	CheckoutSessionID    string
	Status               uint8
	StripeCustomerID     string
	StripeSubscriptionID string
	ProductName          string
	IntroPeriods         uint16
	IntervalUnit         uint8
	IntroPriceID         string
	RegularPriceID       string
	CreatedAt            uint64
	UpdatedAt            uint64
}

type PaySubscription struct {
	ID                   uint64
	ProductID            uint64
	StripeSubscriptionID string
	StripeCustomerID     string
	Status               string
	CreatedAt            uint64
	UpdatedAt            uint64
}

type StripeCallback struct {
	ID          uint64
	EventID     string
	EventType   string
	Payload     string
	ApplyStatus uint8
	ErrorMsg    string
	CreatedAt   uint64
}

type ProductRepo interface {
	CreateTables() error
	InsertProduct(p *Product) (uint64, error)
	SaveProduct(p *Product) error
	GetProduct(id uint64) (*Product, error)
	GetByStripeProductID(stripeProductID string) (*Product, error)
	ListAdmin() ([]*Product, error)
	ListPaywall() ([]*Product, error)
	InsertOrder(o *PayOrder) error
	GetOrderBySession(sessionID string) (*PayOrder, error)
	SaveOrder(o *PayOrder) error
	UpsertSubscription(s *PaySubscription) error
	UpdateSubscriptionStatus(stripeSubID, status, customerID string, now uint64) error
	InsertEvent(eventID, eventType string, at uint64) (bool, error)
	DeleteEvent(eventID string) error
	InsertCallback(c *StripeCallback) (uint64, error)
	UpdateCallback(id uint64, status uint8, errMsg string) error
	ListCallbacks(limit int) ([]*StripeCallback, error)
}

const createProductTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`product`" + ` (
    ` + "`id`" + `                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`kind`" + `               TINYINT UNSIGNED NOT NULL COMMENT '1单次 2订阅',
    ` + "`name`" + `               VARCHAR(80) NOT NULL,
    ` + "`description`" + `        VARCHAR(500) NOT NULL DEFAULT '',
    ` + "`amount_cents`" + `       INT UNSIGNED NOT NULL,
    ` + "`currency`" + `           CHAR(3) NOT NULL DEFAULT 'usd',
    ` + "`interval_unit`" + `      TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0无 1月 2年 3日',
    ` + "`on_paywall`" + `         TINYINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`sort_index`" + `         INT NOT NULL DEFAULT 0,
    ` + "`stripe_product_id`" + `  VARCHAR(64) NULL,
    ` + "`stripe_price_id`" + `    VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`intro_amount_cents`" + ` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '前N期优惠价，0可表示免费',
    ` + "`intro_periods`" + `      SMALLINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '0=无优惠',
    ` + "`stripe_coupon_id`" + `   VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`stripe_intro_price_id`" + ` VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`created_by`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`created_at`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `         BIGINT UNSIGNED NOT NULL,
    ` + "`deleted_at`" + `         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_stripe_product`" + ` (` + "`stripe_product_id`" + `),
    KEY ` + "`idx_paywall`" + ` (` + "`on_paywall`" + `, ` + "`sort_index`" + `, ` + "`id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 商品';
`

const createPayOrderTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`pay_order`" + ` (
    ` + "`id`" + `                      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`product_id`" + `              BIGINT UNSIGNED NOT NULL,
    ` + "`kind`" + `                    TINYINT UNSIGNED NOT NULL,
    ` + "`amount_cents`" + `            INT UNSIGNED NOT NULL,
    ` + "`currency`" + `                CHAR(3) NOT NULL,
    ` + "`checkout_session_id`" + `     VARCHAR(128) NOT NULL,
    ` + "`status`" + `                  TINYINT UNSIGNED NOT NULL COMMENT '1创建 2已支付 3取消 4失败',
    ` + "`stripe_customer_id`" + `      VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`stripe_subscription_id`" + `  VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`product_name`" + `            VARCHAR(80) NOT NULL DEFAULT '',
    ` + "`intro_periods`" + `           SMALLINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`interval_unit`" + `           TINYINT UNSIGNED NOT NULL DEFAULT 0,
    ` + "`stripe_intro_price_id`" + `   VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`stripe_regular_price_id`" + ` VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`created_at`" + `              BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `              BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_checkout_session`" + ` (` + "`checkout_session_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 Checkout 订单';
`

const createPaySubscriptionTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`pay_subscription`" + ` (
    ` + "`id`" + `                      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`product_id`" + `              BIGINT UNSIGNED NOT NULL,
    ` + "`stripe_subscription_id`" + `  VARCHAR(64) NOT NULL,
    ` + "`stripe_customer_id`" + `      VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`status`" + `                  VARCHAR(32) NOT NULL,
    ` + "`created_at`" + `              BIGINT UNSIGNED NOT NULL,
    ` + "`updated_at`" + `              BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    UNIQUE KEY ` + "`uk_stripe_sub`" + ` (` + "`stripe_subscription_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 订阅状态';
`

const createStripeEventTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`stripe_event`" + ` (
    ` + "`event_id`" + `    VARCHAR(64) NOT NULL,
    ` + "`event_type`" + `  VARCHAR(64) NOT NULL,
    ` + "`created_at`" + `  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`event_id`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 Webhook 去重';
`

const createStripeCallbackTableDDL = `
CREATE TABLE IF NOT EXISTS ` + "`stripe_callback`" + ` (
    ` + "`id`" + `            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ` + "`event_id`" + `      VARCHAR(64) NOT NULL DEFAULT '',
    ` + "`event_type`" + `    VARCHAR(80) NOT NULL DEFAULT '',
    ` + "`payload`" + `       MEDIUMTEXT NOT NULL,
    ` + "`apply_status`" + `  TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1已处理 2重复 3失败 4签名无效',
    ` + "`error_msg`" + `     VARCHAR(255) NOT NULL DEFAULT '',
    ` + "`created_at`" + `    BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (` + "`id`" + `),
    KEY ` + "`idx_created`" + ` (` + "`created_at`" + `)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RD006 Webhook 回调记录';
`

func CreateProductTableDDL() string         { return createProductTableDDL }
func CreatePayOrderTableDDL() string        { return createPayOrderTableDDL }
func CreatePaySubscriptionTableDDL() string { return createPaySubscriptionTableDDL }
func CreateStripeEventTableDDL() string     { return createStripeEventTableDDL }

type ProductRepoSql struct {
	db *sql.DB
}

func NewProductRepoSql(db *sql.DB) *ProductRepoSql {
	return &ProductRepoSql{db: db}
}

func (r *ProductRepoSql) ok() bool { return r != nil && r.db != nil }

func (r *ProductRepoSql) CreateTables() error {
	if !r.ok() {
		return fmt.Errorf("product repo db nil")
	}
	for _, ddl := range []string{createProductTableDDL, createPayOrderTableDDL, createPaySubscriptionTableDDL, createStripeEventTableDDL, createStripeCallbackTableDDL} {
		if _, err := r.db.Exec(ddl); err != nil {
			return err
		}
	}
	alters := []string{
		"ALTER TABLE `product` ADD COLUMN `intro_amount_cents` INT UNSIGNED NOT NULL DEFAULT 0",
		"ALTER TABLE `product` ADD COLUMN `intro_periods` SMALLINT UNSIGNED NOT NULL DEFAULT 0",
		"ALTER TABLE `product` ADD COLUMN `stripe_coupon_id` VARCHAR(64) NOT NULL DEFAULT ''",
		"ALTER TABLE `product` ADD COLUMN `stripe_intro_price_id` VARCHAR(64) NOT NULL DEFAULT ''",
		"ALTER TABLE `product` MODIFY COLUMN `intro_periods` SMALLINT UNSIGNED NOT NULL DEFAULT 0",
		"ALTER TABLE `pay_order` ADD COLUMN `intro_periods` SMALLINT UNSIGNED NOT NULL DEFAULT 0",
		"ALTER TABLE `pay_order` ADD COLUMN `interval_unit` TINYINT UNSIGNED NOT NULL DEFAULT 0",
		"ALTER TABLE `pay_order` ADD COLUMN `stripe_intro_price_id` VARCHAR(64) NOT NULL DEFAULT ''",
		"ALTER TABLE `pay_order` ADD COLUMN `stripe_regular_price_id` VARCHAR(64) NOT NULL DEFAULT ''",
	}
	for _, q := range alters {
		if _, err := r.db.Exec(q); err != nil {
			var me *mysql.MySQLError
			if errors.As(err, &me) && me.Number == 1060 {
				continue
			}
			return err
		}
	}
	return nil
}

func (r *ProductRepoSql) InsertProduct(p *Product) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("product repo db nil")
	}
	var stripePID interface{}
	if p.StripeProductID != "" {
		stripePID = p.StripeProductID
	}
	res, err := r.db.Exec(
		"INSERT INTO `product` (`kind`,`name`,`description`,`amount_cents`,`currency`,`interval_unit`,`on_paywall`,`sort_index`,`stripe_product_id`,`stripe_price_id`,`intro_amount_cents`,`intro_periods`,`stripe_coupon_id`,`stripe_intro_price_id`,`created_by`,`created_at`,`updated_at`,`deleted_at`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,0)",
		p.Kind, p.Name, p.Description, p.AmountCents, p.Currency, p.IntervalUnit, p.OnPaywall, p.SortIndex, stripePID, p.StripePriceID, p.IntroAmountCents, p.IntroPeriods, p.StripeCouponID, p.StripeIntroPriceID, p.CreatedBy, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil || id <= 0 {
		return 0, err
	}
	return uint64(id), nil
}

func (r *ProductRepoSql) SaveProduct(p *Product) error {
	if !r.ok() {
		return fmt.Errorf("product repo db nil")
	}
	var stripePID interface{}
	if p.StripeProductID != "" {
		stripePID = p.StripeProductID
	}
	res, err := r.db.Exec(
		"UPDATE `product` SET `name`=?,`description`=?,`amount_cents`=?,`interval_unit`=?,`on_paywall`=?,`sort_index`=?,`stripe_product_id`=?,`stripe_price_id`=?,`intro_amount_cents`=?,`intro_periods`=?,`stripe_coupon_id`=?,`stripe_intro_price_id`=?,`updated_at`=?,`deleted_at`=? WHERE `id`=?",
		p.Name, p.Description, p.AmountCents, p.IntervalUnit, p.OnPaywall, p.SortIndex, stripePID, p.StripePriceID, p.IntroAmountCents, p.IntroPeriods, p.StripeCouponID, p.StripeIntroPriceID, p.UpdatedAt, p.DeletedAt, p.ID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func scanProduct(row interface{ Scan(...any) error }) (*Product, error) {
	var p Product
	var stripePID sql.NullString
	err := row.Scan(&p.ID, &p.Kind, &p.Name, &p.Description, &p.AmountCents, &p.Currency, &p.IntervalUnit, &p.OnPaywall, &p.SortIndex, &stripePID, &p.StripePriceID, &p.IntroAmountCents, &p.IntroPeriods, &p.StripeCouponID, &p.StripeIntroPriceID, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt)
	if err != nil {
		return nil, err
	}
	if stripePID.Valid {
		p.StripeProductID = stripePID.String
	}
	return &p, nil
}

const productCols = "`id`,`kind`,`name`,`description`,`amount_cents`,`currency`,`interval_unit`,`on_paywall`,`sort_index`,`stripe_product_id`,`stripe_price_id`,`intro_amount_cents`,`intro_periods`,`stripe_coupon_id`,`stripe_intro_price_id`,`created_by`,`created_at`,`updated_at`,`deleted_at`"

func (r *ProductRepoSql) GetProduct(id uint64) (*Product, error) {
	if !r.ok() {
		return nil, fmt.Errorf("product repo db nil")
	}
	p, err := scanProduct(r.db.QueryRow("SELECT "+productCols+" FROM `product` WHERE `id`=? LIMIT 1", id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (r *ProductRepoSql) GetByStripeProductID(stripeProductID string) (*Product, error) {
	if stripeProductID == "" {
		return nil, nil
	}
	if !r.ok() {
		return nil, fmt.Errorf("product repo db nil")
	}
	p, err := scanProduct(r.db.QueryRow("SELECT "+productCols+" FROM `product` WHERE `stripe_product_id`=? AND `deleted_at`=0 LIMIT 1", stripeProductID))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (r *ProductRepoSql) list(q string, args ...any) ([]*Product, error) {
	if !r.ok() {
		return nil, fmt.Errorf("product repo db nil")
	}
	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ProductRepoSql) ListAdmin() ([]*Product, error) {
	return r.list("SELECT " + productCols + " FROM `product` WHERE `deleted_at`=0 ORDER BY `id` DESC")
}

func (r *ProductRepoSql) ListPaywall() ([]*Product, error) {
	return r.list("SELECT " + productCols + " FROM `product` WHERE `deleted_at`=0 AND `on_paywall`=1 ORDER BY `sort_index` ASC, `id` ASC")
}

func (r *ProductRepoSql) InsertOrder(o *PayOrder) error {
	if !r.ok() {
		return fmt.Errorf("product repo db nil")
	}
	res, err := r.db.Exec(
		"INSERT INTO `pay_order` (`product_id`,`kind`,`amount_cents`,`currency`,`checkout_session_id`,`status`,`stripe_customer_id`,`stripe_subscription_id`,`product_name`,`intro_periods`,`interval_unit`,`stripe_intro_price_id`,`stripe_regular_price_id`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
		o.ProductID, o.Kind, o.AmountCents, o.Currency, o.CheckoutSessionID, o.Status, o.StripeCustomerID, o.StripeSubscriptionID, o.ProductName, o.IntroPeriods, o.IntervalUnit, o.IntroPriceID, o.RegularPriceID, o.CreatedAt, o.UpdatedAt,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil || id <= 0 {
		return err
	}
	o.ID = uint64(id)
	return nil
}

func (r *ProductRepoSql) GetOrderBySession(sessionID string) (*PayOrder, error) {
	if !r.ok() {
		return nil, fmt.Errorf("product repo db nil")
	}
	var o PayOrder
	err := r.db.QueryRow(
		"SELECT `id`,`product_id`,`kind`,`amount_cents`,`currency`,`checkout_session_id`,`status`,`stripe_customer_id`,`stripe_subscription_id`,`product_name`,`intro_periods`,`interval_unit`,`stripe_intro_price_id`,`stripe_regular_price_id`,`created_at`,`updated_at` FROM `pay_order` WHERE `checkout_session_id`=? LIMIT 1",
		sessionID,
	).Scan(&o.ID, &o.ProductID, &o.Kind, &o.AmountCents, &o.Currency, &o.CheckoutSessionID, &o.Status, &o.StripeCustomerID, &o.StripeSubscriptionID, &o.ProductName, &o.IntroPeriods, &o.IntervalUnit, &o.IntroPriceID, &o.RegularPriceID, &o.CreatedAt, &o.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *ProductRepoSql) SaveOrder(o *PayOrder) error {
	if !r.ok() {
		return fmt.Errorf("product repo db nil")
	}
	_, err := r.db.Exec(
		"UPDATE `pay_order` SET `status`=?,`stripe_customer_id`=?,`stripe_subscription_id`=?,`updated_at`=? WHERE `id`=?",
		o.Status, o.StripeCustomerID, o.StripeSubscriptionID, o.UpdatedAt, o.ID,
	)
	return err
}

func (r *ProductRepoSql) UpsertSubscription(s *PaySubscription) error {
	if !r.ok() {
		return fmt.Errorf("product repo db nil")
	}
	_, err := r.db.Exec(
		"INSERT INTO `pay_subscription` (`product_id`,`stripe_subscription_id`,`stripe_customer_id`,`status`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?) ON DUPLICATE KEY UPDATE `status`=VALUES(`status`), `stripe_customer_id`=IF(VALUES(`stripe_customer_id`)='', `stripe_customer_id`, VALUES(`stripe_customer_id`)), `product_id`=IF(VALUES(`product_id`)=0, `product_id`, VALUES(`product_id`)), `updated_at`=VALUES(`updated_at`)",
		s.ProductID, s.StripeSubscriptionID, s.StripeCustomerID, s.Status, s.CreatedAt, s.UpdatedAt,
	)
	return err
}

func (r *ProductRepoSql) UpdateSubscriptionStatus(stripeSubID, status, customerID string, now uint64) error {
	if stripeSubID == "" || !r.ok() {
		return nil
	}
	var cur string
	err := r.db.QueryRow("SELECT `status` FROM `pay_subscription` WHERE `stripe_subscription_id`=? LIMIT 1", stripeSubID).Scan(&cur)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if cur == "canceled" && status == "past_due" {
		return nil
	}
	_, err = r.db.Exec(
		"UPDATE `pay_subscription` SET `status`=?, `stripe_customer_id`=IF(?='', `stripe_customer_id`, ?), `updated_at`=? WHERE `stripe_subscription_id`=?",
		status, customerID, customerID, now, stripeSubID,
	)
	return err
}

func (r *ProductRepoSql) InsertEvent(eventID, eventType string, at uint64) (bool, error) {
	if !r.ok() {
		return false, fmt.Errorf("product repo db nil")
	}
	_, err := r.db.Exec("INSERT INTO `stripe_event` (`event_id`,`event_type`,`created_at`) VALUES (?,?,?)", eventID, eventType, at)
	if err == nil {
		return true, nil
	}
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1062 {
		return false, nil
	}
	return false, err
}

func (r *ProductRepoSql) DeleteEvent(eventID string) error {
	if !r.ok() || eventID == "" {
		return nil
	}
	_, err := r.db.Exec("DELETE FROM `stripe_event` WHERE `event_id`=?", eventID)
	return err
}

func (r *ProductRepoSql) InsertCallback(c *StripeCallback) (uint64, error) {
	if !r.ok() {
		return 0, fmt.Errorf("product repo db nil")
	}
	res, err := r.db.Exec(
		"INSERT INTO `stripe_callback` (`event_id`,`event_type`,`payload`,`apply_status`,`error_msg`,`created_at`) VALUES (?,?,?,?,?,?)",
		c.EventID, c.EventType, c.Payload, c.ApplyStatus, c.ErrorMsg, c.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil || id <= 0 {
		return 0, err
	}
	c.ID = uint64(id)
	return c.ID, nil
}

func (r *ProductRepoSql) UpdateCallback(id uint64, status uint8, errMsg string) error {
	if !r.ok() || id == 0 {
		return nil
	}
	_, err := r.db.Exec("UPDATE `stripe_callback` SET `apply_status`=?,`error_msg`=? WHERE `id`=?", status, errMsg, id)
	return err
}

func (r *ProductRepoSql) ListCallbacks(limit int) ([]*StripeCallback, error) {
	if !r.ok() {
		return nil, fmt.Errorf("product repo db nil")
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.Query("SELECT `id`,`event_id`,`event_type`,`payload`,`apply_status`,`error_msg`,`created_at` FROM `stripe_callback` ORDER BY `id` DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*StripeCallback, 0)
	for rows.Next() {
		var c StripeCallback
		if err := rows.Scan(&c.ID, &c.EventID, &c.EventType, &c.Payload, &c.ApplyStatus, &c.ErrorMsg, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

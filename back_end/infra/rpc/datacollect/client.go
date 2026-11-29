package datacollect

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Source struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type DramaApp struct {
	AppName string   `json:"app_name"`
	Period  string   `json:"period"`
	Revenue *float64 `json:"revenue"`
	ROI     *float64 `json:"roi"`
	LTV     *float64 `json:"ltv"`
	ARPU    *float64 `json:"arpu"`
	Note    string   `json:"note"`
}

type DramaMarket struct {
	Period      string   `json:"period"`
	CoverageYi  *float64 `json:"coverage_yi"`
	MauYi       *float64 `json:"mau_yi"`
	RevenueYi   *float64 `json:"revenue_yi"`
	Note        string   `json:"note"`
}

type DramaPack struct {
	Sources []Source      `json:"sources"`
	Apps    []DramaApp    `json:"apps"`
	Markets []DramaMarket `json:"markets"`
}

type StockBar struct {
	Date  string  `json:"Date"`
	Close float64 `json:"Close"`
}

type StockPack struct {
	Symbol string     `json:"symbol"`
	Prices []StockBar `json:"prices"`
}

type DummyProduct struct {
	ID    int     `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
}

type DummyList struct {
	Products []DummyProduct `json:"products"`
}

type PriceRow struct {
	Type     string  `json:"type"`
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Platform string  `json:"platform"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
}

type PricePack struct {
	Rows []PriceRow `json:"rows"`
}

type Client struct {
	HTTP       *http.Client
	DramaPath  string
	PricePath  string
	StockURL   string
	ProductURL string
}

func NewClient(dramaPath, pricePath string) *Client {
	return &Client{
		HTTP:       &http.Client{Timeout: 20 * time.Second},
		DramaPath:  dramaPath,
		PricePath:  pricePath,
		StockURL:   "https://www.fin-node.net/api/AAPL.json",
		ProductURL: "https://dummyjson.com/products/category/",
	}
}

func (c *Client) FetchDrama() (DramaPack, error) {
	var pack DramaPack
	b, err := os.ReadFile(c.DramaPath)
	if err != nil {
		return pack, fmt.Errorf("读取短剧数据包失败")
	}
	if err = json.Unmarshal(b, &pack); err != nil {
		return pack, fmt.Errorf("短剧数据包无法解析")
	}
	return pack, nil
}

func (c *Client) FetchStock() (StockPack, error) {
	var pack StockPack
	b, err := c.get(c.StockURL)
	if err != nil {
		return pack, err
	}
	if err = json.Unmarshal(b, &pack); err != nil {
		return pack, fmt.Errorf("股票数据无法解析")
	}
	return pack, nil
}

func (c *Client) FetchDummy(category string) ([]PriceRow, error) {
	b, err := c.get(c.ProductURL + category)
	if err != nil {
		return nil, fmt.Errorf("DummyJSON：%s", err.Error())
	}
	var list DummyList
	if err = json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("DummyJSON 无法解析")
	}
	rows := make([]PriceRow, 0, len(list.Products))
	for _, p := range list.Products {
		rows = append(rows, PriceRow{
			Type: category, ID: fmt.Sprint(p.ID), Title: p.Title,
			Platform: "DummyJSON", Price: p.Price, Currency: "USD",
		})
	}
	return rows, nil
}

func (c *Client) FetchPricePack() (PricePack, error) {
	var pack PricePack
	b, err := os.ReadFile(c.PricePath)
	if err != nil {
		return pack, fmt.Errorf("读取商品价格包失败")
	}
	if err = json.Unmarshal(b, &pack); err != nil {
		return pack, fmt.Errorf("商品价格包无法解析")
	}
	return pack, nil
}

func (c *Client) get(url string) ([]byte, error) {
	resp, err := c.HTTP.Get(url)
	if err != nil {
		return nil, fmt.Errorf("下载失败")
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("下载失败")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("下载失败（HTTP %d）", resp.StatusCode)
	}
	return b, nil
}

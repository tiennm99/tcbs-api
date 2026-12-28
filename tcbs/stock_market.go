package tcbs

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// GetStockPrices retrieves stock ticker information and pricing. It returns
// the rows of the {data: [...]} envelope.
func (c *Client) GetStockPrices(ctx context.Context, tickers []string) ([]MarketStockInfo, error) {
	query := url.Values{}
	query.Set("tickers", strings.Join(tickers, ","))

	var resp MarketStockInfoResponse
	err := c.get(ctx, "/tartarus/v1/tickerCommons", query, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetForeignRoom retrieves foreign investor room and a market snapshot for a
// stock basket: 1 HOSE, 2 VN30, 3 HNX, 4 HNX30, 5 UPCOM, 10 Midcap, 11 VN100,
// 12 VNAllShare, 13 VNSmallCap, 14 VNXAllShare, 15 VN50, 16 VNSI.
func (c *Client) GetForeignRoom(ctx context.Context, index int) ([]ForeignRoomInfo, error) {
	query := url.Values{}
	query.Set("index", fmt.Sprintf("%d", index))

	var resp ForeignRoomResponse
	err := c.get(ctx, "/tartarus/v1/tickerSnaps", query, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetPutThroughInfo retrieves put-through advertisements and matches for an
// exchange: 1 HOSE, 2 HNX, 3 UPCOM.
func (c *Client) GetPutThroughInfo(ctx context.Context, floor int) (*PutThroughResponse, error) {
	query := url.Values{}
	query.Set("floor", fmt.Sprintf("%d", floor))

	var resp PutThroughResponse
	err := c.get(ctx, "/tartarus/v1/putThroughSnaps", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// IntradayHistoryParams holds parameters for GetIntradayHistory.
type IntradayHistoryParams struct {
	Ticker string
	Page   int
	Size   int
}

// GetIntradayHistory retrieves intraday price matching history for a ticker.
func (c *Client) GetIntradayHistory(ctx context.Context, params IntradayHistoryParams) (*IntradayHistoryResponse, error) {
	query := url.Values{}
	query.Set("page", fmt.Sprintf("%d", params.Page))
	query.Set("size", fmt.Sprintf("%d", params.Size))

	var resp IntradayHistoryResponse
	err := c.get(ctx, fmt.Sprintf("/nyx/v1/intraday/%s/his/paging", params.Ticker), query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSupplyDemand retrieves the daily supply and demand data for a ticker.
// investorType is one of: "sheep", "wolf", "shark", "all".
func (c *Client) GetSupplyDemand(ctx context.Context, ticker, investorType string) (*SupplyDemand15mResponse, error) {
	query := url.Values{}
	if investorType != "" {
		query.Set("type", investorType)
	}

	var resp SupplyDemand15mResponse
	err := c.get(ctx, fmt.Sprintf("/nyx/v1/intraday/%s/bsa", ticker), query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSupplyDemandExt retrieves intraday supply and demand data for a ticker.
// timeWindow is the interval in minutes, 15 or 60.
func (c *Client) GetSupplyDemandExt(ctx context.Context, ticker string, timeWindow int, investorType string) (*SupplyDemand15mResponse, error) {
	query := url.Values{}
	query.Set("timeWindow", fmt.Sprintf("%d", timeWindow))
	query.Set("tWindow", "15") // the only value TCBS documents
	if investorType != "" {
		query.Set("type", investorType)
	}

	var resp SupplyDemand15mResponse
	err := c.get(ctx, fmt.Sprintf("/nyx/v1/intraday/%s/bsa-ext", ticker), query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSupplyDemandMonth retrieves monthly supply and demand data for a ticker.
func (c *Client) GetSupplyDemandMonth(ctx context.Context, ticker, investorType string) (*SupplyDemandResponse, error) {
	query := url.Values{}
	if investorType != "" {
		query.Set("type", investorType)
	}

	var resp SupplyDemandResponse
	err := c.get(ctx, fmt.Sprintf("/nyx/v1/intraday/%s/bsa-month", ticker), query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

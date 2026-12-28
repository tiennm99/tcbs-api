package tcbs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// GetDerivativeCashStatus retrieves derivative cash and margin overview.
func (c *Client) GetDerivativeCashStatus(ctx context.Context, accountID, subAccountID, getType string) (*DerivativeResponse[*TotalCashDerivativeResponse], error) {
	query := url.Values{}
	query.Set("accountId", accountID)
	query.Set("subAccountId", subAccountID)
	query.Set("getType", getType)

	var resp DerivativeResponse[*TotalCashDerivativeResponse]
	err := c.get(ctx, "/khronos/v1/account/status", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DerivativePositionCloseParams holds parameters for GetDerivativeClosedPositions.
type DerivativePositionCloseParams struct {
	AccountID    string
	SubAccountID string
	Symbol       string // optional
	PageNo       int
	PageSize     int
}

// GetDerivativeClosedPositions retrieves closed derivative positions.
func (c *Client) GetDerivativeClosedPositions(ctx context.Context, params DerivativePositionCloseParams) (*DerivativeResponse[[]AssetPositionCloseDerivativeResponse], error) {
	query := url.Values{}
	query.Set("accountId", params.AccountID)
	query.Set("subAccountId", params.SubAccountID)
	if params.Symbol != "" {
		query.Set("symbol", params.Symbol)
	}
	query.Set("pageNo", fmt.Sprintf("%d", params.PageNo))
	query.Set("pageSize", fmt.Sprintf("%d", params.PageSize))

	var resp DerivativeResponse[[]AssetPositionCloseDerivativeResponse]
	err := c.get(ctx, "/khronos/v1/account/portfolio/position/close", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetDerivativeOpenPositions retrieves the totals and the open derivative
// positions, which are in Data.DetailData.
func (c *Client) GetDerivativeOpenPositions(ctx context.Context, accountID, subAccountID string) (*DerivativeResponse[*OpenPositionsDerivativeResponse], error) {
	query := url.Values{}
	query.Set("accountId", accountID)
	query.Set("subAccountId", subAccountID)

	var resp DerivativeResponse[*OpenPositionsDerivativeResponse]
	err := c.get(ctx, "/khronos/v1/account/portfolio/status", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DerivativeOrdersParams holds parameters for GetDerivativeNormalOrders.
type DerivativeOrdersParams struct {
	PageNo    int
	PageSize  int
	AccountID string
	Symbol    string // e.g. "ALL,ALL" or "41I1GB000,B"
	RefID     string // optional
	OrderType string // "" for all, "3" arbitrage, "4" SL/TP, "5" force close, "6" normal
	Status    string // "0" all, "1" pending, "2" matched
}

// GetDerivativeNormalOrders retrieves normal derivative orders.
func (c *Client) GetDerivativeNormalOrders(ctx context.Context, params DerivativeOrdersParams) (*DerivativeResponse[[]DerivativeNormalOrderResponse], error) {
	query := url.Values{}
	query.Set("pageNo", fmt.Sprintf("%d", params.PageNo))
	query.Set("pageSize", fmt.Sprintf("%d", params.PageSize))
	query.Set("accountId", params.AccountID)
	query.Set("symbol", params.Symbol)
	if params.RefID != "" {
		query.Set("refId", params.RefID)
	}
	query.Set("orderType", params.OrderType)
	query.Set("status", params.Status)

	var resp DerivativeResponse[[]DerivativeNormalOrderResponse]
	err := c.get(ctx, "/khronos/v1/order/in-day", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DerivativeConditionOrdersParams holds parameters for GetDerivativeConditionOrders.
type DerivativeConditionOrdersParams struct {
	PageNo       int
	PageSize     int
	AccountID    string
	SubAccountID string
	Symbol       string // "ALL,ALL", or by contract such as "41I1GB000,B"
	OrderType    string // "" for all, "3" arbitrage, "4" SL/TP, "5" stop order
	OrderStatus  string // "0" all, "1" waiting, "2" triggered, "3" rejected
}

// GetDerivativeConditionOrders retrieves conditional derivative orders.
func (c *Client) GetDerivativeConditionOrders(ctx context.Context, params DerivativeConditionOrdersParams) (*DerivativeResponse[[]DerivativeConditionOrderResponse], error) {
	// This endpoint's parameter names mix cases: subAccountID, PageSize, Symbol.
	query := url.Values{}
	query.Set("accountId", params.AccountID)
	query.Set("subAccountID", params.SubAccountID)
	query.Set("pageNo", fmt.Sprintf("%d", params.PageNo))
	query.Set("PageSize", fmt.Sprintf("%d", params.PageSize))
	query.Set("orderStatus", params.OrderStatus)
	query.Set("orderType", params.OrderType)
	query.Set("Symbol", params.Symbol)

	var resp DerivativeResponse[[]DerivativeConditionOrderResponse]
	err := c.get(ctx, "/khronos/v1/order/condition/detail", query, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// PlaceDerivativeNormalOrder places a normal derivative order.
//
// TCBS does not deduplicate RefID: sending the same request again places a
// second order. After a timeout, look the RefID up with
// GetDerivativeNormalOrders before retrying.
func (c *Client) PlaceDerivativeNormalOrder(ctx context.Context, req *DerivativeNormalOrderRequest) (*DerivativeResponse[List[DerivativeNormalOrderPlaceResponse]], error) {
	var resp DerivativeResponse[List[DerivativeNormalOrderPlaceResponse]]
	err := c.post(ctx, "/khronos/v1/order/place", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// PlaceDerivativeConditionOrder places a conditional derivative order (SL/TP, Arbitrage, etc.).
func (c *Client) PlaceDerivativeConditionOrder(ctx context.Context, req *DerivativeConditionOrderRequest) (*DerivativeResponse[List[DerivativeConditionOrderPlaceResponse]], error) {
	var resp DerivativeResponse[List[DerivativeConditionOrderPlaceResponse]]
	err := c.post(ctx, "/khronos/v1/order/condition/place", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ChangeDerivativeNormalOrder modifies an existing normal derivative order.
func (c *Client) ChangeDerivativeNormalOrder(ctx context.Context, req *DerivativeChangeNormalOrderRequest) (*DerivativeResponse[List[DerivativeChangeNormalOrderResponse]], error) {
	var resp DerivativeResponse[List[DerivativeChangeNormalOrderResponse]]
	err := c.post(ctx, "/khronos/v1/order/change", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ChangeDerivativeConditionOrder modifies an existing conditional derivative order.
func (c *Client) ChangeDerivativeConditionOrder(ctx context.Context, req *DerivativeChangeConditionOrderRequest) (*DerivativeResponse[List[DerivativeChangeConditionOrderResponse]], error) {
	var resp DerivativeResponse[List[DerivativeChangeConditionOrderResponse]]
	err := c.post(ctx, "/khronos/v2/order/condition/change", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelDerivativeNormalOrder cancels a normal derivative order.
func (c *Client) CancelDerivativeNormalOrder(ctx context.Context, req *DerivativeCancelNormalOrderRequest) (*DerivativeResponse[List[DerivativeCancelNormalOrderResponse]], error) {
	var resp DerivativeResponse[List[DerivativeCancelNormalOrderResponse]]
	err := c.post(ctx, "/khronos/v1/order/cancel", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelDerivativeConditionOrder cancels a conditional derivative order. Data
// carries no documented content.
func (c *Client) CancelDerivativeConditionOrder(ctx context.Context, req *DerivativeCancelConditionOrderRequest) (*DerivativeResponse[json.RawMessage], error) {
	var resp DerivativeResponse[json.RawMessage]
	err := c.post(ctx, "/khronos/v1/order/condition/cancel", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetDerivativeMarketInfo retrieves pricing for every derivative contract; the
// endpoint has no filter.
func (c *Client) GetDerivativeMarketInfo(ctx context.Context) ([]DerivativeMarketInfo, error) {
	var resp DerivativeMarketInfoResponse
	err := c.get(ctx, "/tartarus/v1/derivatives", nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

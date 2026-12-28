package tcbs

import (
	"bytes"
	"encoding/json"
)

// --- Place Order ---

// PlaceOrderRequest represents a stock order placement request.
type PlaceOrderRequest struct {
	ExecType  string `json:"execType"`
	Price     int    `json:"price"`
	PriceType string `json:"priceType"`
	Quantity  int    `json:"quantity"`
	Symbol    string `json:"symbol"`
}

// PlaceOrderResponse represents the response after placing a stock order.
type PlaceOrderResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	OrderID string `json:"orderId"`
}

// --- Update Order ---

// UpdateOrderRequest represents a stock order update request.
type UpdateOrderRequest struct {
	Price    int `json:"price"`
	Quantity int `json:"quantity"`
}

// UpdateOrderResponse represents the response after updating a stock order.
type UpdateOrderResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	OrderID string `json:"orderId"`
}

// --- Cancel Order ---

// CancelOrderRequest represents a stock order cancellation request.
type CancelOrderRequest struct {
	OrdersList []OrderIDRef `json:"ordersList"`
}

// OrderIDRef represents an order ID reference used in cancel requests.
type OrderIDRef struct {
	OrderID string `json:"orderID"`
}

// CancelOrderResponse represents the response after cancelling stock orders.
// The portal documents Error ("0" on success) and Message; an earlier edition
// of the spec documents Data with one result per order.
type CancelOrderResponse struct {
	Error      string  `json:"error"`
	Message    string  `json:"message"`
	Object     string  `json:"object"`
	PageSize   int     `json:"pageSize"`
	PageIndex  int     `json:"pageIndex"`
	TotalCount int     `json:"totalCount"`
	Data       []DataX `json:"data"`
}

// DataX holds cancel order result details.
type DataX struct {
	Object  string   `json:"object"`
	Details []Detail `json:"details"`
}

// Detail holds a single order cancellation result.
type Detail struct {
	Deleted      string `json:"deleted"`
	ErrorCode    string `json:"errorCode"`
	ErrorMessage string `json:"errorMesage"` // note: typo in spec
	OrderID      string `json:"orderID"`
}

// --- Order Query ---

// OrderSearchResponse represents the order book response. The portal documents
// Orders for GetOrders and Data for GetOrderByID; an earlier edition of the
// spec documents Data for both.
type OrderSearchResponse struct {
	Object     string         `json:"object"`
	PageSize   int            `json:"pageSize"`
	PageIndex  int            `json:"pageIndex"`
	TotalCount int            `json:"totalCount"`
	Data       []OrderInfo    `json:"data"`
	Orders     []OrderSummary `json:"orders"`
}

// OrderSummary is a single order in the form the portal documents for GetOrders.
type OrderSummary struct {
	OrderID  string `json:"orderId"`
	Symbol   string `json:"symbol"`
	ExecType string `json:"execType"`
	Price    Number `json:"price"`
	Quantity Number `json:"quantity"`
	Status   string `json:"status"`
}

// OrderInfo represents a single order in the order book.
type OrderInfo struct {
	Object      string `json:"object"`
	AccountNo   string `json:"accountNo"`
	OrderID     string `json:"orderID"`
	ExecType    string `json:"execType"`
	OrderQtty   Number `json:"orderQtty"`
	ExecQtty    Number `json:"execQtty"`
	CodeID      string `json:"codeID"`
	Symbol      string `json:"symbol"`
	PriceType   string `json:"priceType"`
	TxTime      string `json:"txtime"`
	TxDate      string `json:"txdate"`
	ExpDate     string `json:"expDate"`
	TimeType    string `json:"timeType"`
	OrStatus    string `json:"orStatus"`
	FeeAcr      Number `json:"feeAcr"`
	LimitPrice  Number `json:"limitPrice"`
	CancelQtty  Number `json:"cancelQtty"`
	RemainQtty  Number `json:"remainQtty"`
	Via         string `json:"via"`
	QuotePrice  Number `json:"quotePrice"`
	MatchPrice  Number `json:"matchPrice"`
	TradePlace  string `json:"tradePlace"`
	MatchType   string `json:"matchType"`
	IsDisposal  string `json:"isDisposal"`
	IsCancel    string `json:"isCancel"`
	IsAmend     string `json:"isAmend"`
	UserName    string `json:"userName"`
	OrsOrderID  string `json:"orsOrderID"`
	SecType     string `json:"sectype"`
	IsFOOrder   string `json:"isFOOrder"`
	OdTimeStamp string `json:"odTimeStamp"`
	MatchAmount Number `json:"matchAmount"`
	MMType      string `json:"mmType"`
	BRatio      Number `json:"bRatio"`
	TaxSellAmt  Number `json:"taxSellAmout"` // note: typo in spec
}

// --- Match Information ---

// CommandMatchInformationResponse represents matching details.
type CommandMatchInformationResponse struct {
	Object     string                          `json:"object"`
	TotalCount int                             `json:"totalCount"`
	PageSize   int                             `json:"pageSize"`
	PageIndex  int                             `json:"pageIndex"`
	Data       []CommandMatchInformationDetail `json:"data"`
}

// CommandMatchInformationDetail represents a single matching detail.
type CommandMatchInformationDetail struct {
	OrderID    string `json:"orderId"`
	Side       string `json:"side"`
	Symbol     string `json:"symbol"`
	QuoteQtty  Number `json:"quoteQtty"`
	QuotePrice Number `json:"quotePrice"`
	TradeID    string `json:"tradeId"`
	Qtty       Number `json:"qtty"`
	Price      Number `json:"price"`
	TimeExec   Text   `json:"timeExec"`
}

// --- Purchasing Power ---

// PurchasingPowerResponse represents purchasing power information. The portal
// documents PurchasingPower and MaxQuantity for GetPurchasingPower, and PP0 and
// MaxQtty for the calls by symbol; the other fields come from an earlier
// edition of the spec.
type PurchasingPowerResponse struct {
	PurchasingPower Number `json:"purchasingPower"`
	MaxQuantity     Number `json:"maxQuantity"`
	MaxQtty         Number `json:"maxQtty"`
	AccountNo       string `json:"accountNo"`
	CustodyID       string `json:"custodyID"`
	Symbol          string `json:"symbol"`
	Price           Number `json:"price"`
	PP0             Number `json:"pp0"`
	PPSE            Number `json:"ppse"`
	PPSERef         Number `json:"ppseref"`
	MaxBuyQuantity  Number `json:"maxBuyQuantity"`
	RealMaxBuyQty   Number `json:"realMaxBuyQuantity"`
	MinBuyQuantity  Number `json:"minBuyQuantity"`
	MarginRatioLoan Number `json:"marginRatioLoan"`
	MarginPriceLoan Number `json:"marginPriceLoan"`
	RateBrkS        Text   `json:"rateBrkS"`
	RateBrkB        Text   `json:"rateBrkB"`
}

// --- Margin ---

// MarginQuotaResponse represents margin quota information.
type MarginQuotaResponse struct {
	CustodyID     string `json:"custodyID"`
	AccountNo     string `json:"accountNo"`
	AFType        string `json:"aftype"`
	VSDStatus     string `json:"vsdStatus"`
	AccountStatus string `json:"accountStatus"`
	MarginLimit   Number `json:"marginLimit"`
	IsIA          string `json:"isIA"`
	BankName      string `json:"bankName"`
	BankAccount   string `json:"bankAccount"`
	AccountType   string `json:"accountType"`
}

// MarginAccountInfoResponse represents margin account details.
type MarginAccountInfoResponse struct {
	AccountNo       string      `json:"accountNo"`
	RiskPolicy      *RiskPolicy `json:"riskPolicy,omitempty"`
	RTT             Number      `json:"rtt"`
	Outstanding     Number      `json:"outstanding"`
	AccruedInterest Number      `json:"accruedInterest"`
	DueAmount       Number      `json:"dueAmount"`
	OverdueAmount   Number      `json:"overdueAmount"`
	RiskStatus      *RiskStatus `json:"riskStatus,omitempty"`
	TotalFeeDebt    Number      `json:"totalFeeDebt"`
}

// marginAccountInfoList decodes either a list of records or a single record.
type marginAccountInfoList []MarginAccountInfoResponse

// UnmarshalJSON implements json.Unmarshaler.
func (l *marginAccountInfoList) UnmarshalJSON(b []byte) error {
	if b = bytes.TrimSpace(b); len(b) > 0 && b[0] == '{' {
		var one MarginAccountInfoResponse
		if err := json.Unmarshal(b, &one); err != nil {
			return err
		}
		*l = marginAccountInfoList{one}
		return nil
	}
	return json.Unmarshal(b, (*[]MarginAccountInfoResponse)(l))
}

// RiskPolicy represents margin risk policy parameters.
type RiskPolicy struct {
	MaintenanceMargin Number `json:"maintenanceMargin"`
	InitialMargin     Number `json:"initialMargin"`
	LiquidationMargin Number `json:"liquidationMargin"`
}

// RiskStatus represents RTT status.
type RiskStatus struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

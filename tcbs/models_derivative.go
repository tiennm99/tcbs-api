package tcbs

// DerivativeResponse is a generic wrapper for derivative API responses.
// RC is "1" on success. TCBS reports a rejected request with HTTP 200 and
// another RC, with the reason in RS, so check RC even when err is nil.
type DerivativeResponse[T any] struct {
	Cmd  string `json:"cmd"`
	RC   Text   `json:"rc"`
	RS   string `json:"rs"`
	OID  string `json:"oID"`
	Data T      `json:"data"`
}

// --- Cash & Positions ---

// TotalCashDerivativeResponse represents derivative cash/margin overview.
type TotalCashDerivativeResponse struct {
	Cash              Number `json:"cash"`
	Stock             Number `json:"stock"`
	Collateral        Number `json:"collateral"`
	Type              string `json:"type"`
	Net               string `json:"net"`
	Tyle              Text   `json:"tyle"`
	IM                Number `json:"im"`
	VM                Number `json:"vm"`
	DM                Number `json:"dm"`
	MR                Number `json:"mr"`
	AvaiCash          Number `json:"avaiCash"`
	AvaiColla         Number `json:"avaiColla"`
	VMUnpay           Number `json:"vmunpay"`
	Info              string `json:"info"`
	Color             string `json:"color"`
	VMEod             Text   `json:"vm_eod"`
	Others            Number `json:"others"`
	Tax               Number `json:"tax"`
	FeeCTCK           Number `json:"feeCTCK"`
	FeeHNX            Number `json:"feeHNX"`
	CashWithdraw      Number `json:"cashWithdraw"`
	TienBoSung        Number `json:"tienbosung"`
	CashAvailWithdraw Number `json:"cashavaiwithdraw"`
	Assets            Number `json:"assets"`
	NAV               Number `json:"nav"`
	CashOut           Number `json:"cashOut"`
	UnrealizeVM       Number `json:"unrelizeVM"`
	FeePos            Number `json:"feePos"`
	FeeMan            Number `json:"feeMan"`
	Product           string `json:"product"`
	Status            string `json:"status"`
	Debt              Text   `json:"debt"`
	W1                Number `json:"w1"`
	W2                Number `json:"w2"`
	Limit             Number `json:"limit"`
	Package           string `json:"package"`
}

// AssetPositionCloseDerivativeResponse represents a closed derivative position.
type AssetPositionCloseDerivativeResponse struct {
	Symbol        string `json:"symbol"`
	Side          string `json:"side"`
	OpenPrice     Number `json:"openPrice"`
	ClosePrice    Number `json:"closePrice"`
	ClosePosition Text   `json:"closePosition"`
	Fee           Number `json:"fee"`
	Tax           Number `json:"tax"`
	CloseVM       Number `json:"closeVM"`
	Unrealize     Number `json:"unrealize"`
	ClosePC       Number `json:"closePC"`
	Time          string `json:"time"`
}

// OpenPositionsDerivativeResponse holds the open-position totals and list.
type OpenPositionsDerivativeResponse struct {
	TotalVMValue    Number `json:"totalVmValue"`
	TotalMRRequire  Number `json:"totalMrRequire"`
	TotalPercentage Number `json:"totalPercentage"`
	// DetailData has one element per contract. TCBS omits it when the account
	// has no positions.
	DetailData []AssetPositionOpenDerivativeResponse `json:"detailData"`
}

// AssetPositionOpenDerivativeResponse represents an open derivative position.
type AssetPositionOpenDerivativeResponse struct {
	Symbol     string `json:"symbol"`
	IM         Text   `json:"im"`
	Deliver    Number `json:"deliver"`
	Receive    Number `json:"receive"`
	Net        Number `json:"net"`
	Side       string `json:"side"`
	Account    string `json:"account"`
	WASP       Number `json:"wasp"`
	WAPB       Number `json:"wapb"`
	LastPrice  Number `json:"lastPrice"`
	IMValue    Number `json:"imValue"`
	VMValue    Number `json:"vmValue"`
	MRValue    Number `json:"mrValue"`
	DueDate    string `json:"duedate"`
	NetOffVol  Number `json:"netoffvol"`
	AvgRemain  Number `json:"avg_remain"`
	VMRemain   Number `json:"vm_remain"`
	PCRemain   Number `json:"pc_remain"`
	StopLoss   Text   `json:"stoploss"`
	TakeProfit Text   `json:"takeprofit"`
}

// --- Normal Orders ---

// DerivativeNormalOrderRequest represents a request to place a normal derivative order.
//
// Symbol is the exchange contract code, such as 41I1GB000. RefID is required:
// 10 to 100 characters chosen by the client, for example a UUID. OrderType is
// "0" for a regular order, "SLP=x,y" for stop loss and take profit (distances
// in points from the fill price), or "ABI=<contract>" for arbitrage.
type DerivativeNormalOrderRequest struct {
	AccountID    string  `json:"accountId"`
	SubAccountID string  `json:"subAccountId"`
	Side         string  `json:"side"`
	Symbol       string  `json:"symbol"`
	Price        float64 `json:"price"`
	Volume       int     `json:"volume"`
	Advance      string  `json:"advance,omitempty"`
	RefID        string  `json:"refId"`
	OrderType    string  `json:"orderType"`
	Pin          string  `json:"pin,omitempty"`
}

// DerivativeNormalOrderResponse represents a normal derivative order in list responses.
type DerivativeNormalOrderResponse struct {
	OrderNo      Text   `json:"orderNo"`
	PKOrderNo    Text   `json:"pk_orderNo"`
	RefID        string `json:"refId"`
	OrderTime    string `json:"orderTime"`
	AccountCode  string `json:"accountCode"`
	Side         string `json:"side"`
	Symbol       string `json:"symbol"`
	Volume       Number `json:"volume"`
	ShowPrice    Text   `json:"showPrice"`
	MatchVolume  Number `json:"matchVolume"`
	MatchPriceBQ Number `json:"matchPriceBQ"`
	Status       string `json:"status"`
	OrderStatus  Text   `json:"orderStatus"`
	Channel      string `json:"channel"`
	Group        string `json:"group"`
	CancelTime   string `json:"cancelTime"`
	IsCancel     Text   `json:"isCancel"`
	IsAmend      Text   `json:"isAmend"`
	Info         string `json:"info"`
	MaxPrice     Number `json:"maxPrice"`
	MatchValue   Number `json:"matchValue"`
	Quote        string `json:"quote"`
	AutoType     string `json:"autoType"`
	Product      string `json:"product"`
	OrderType    string `json:"orderType"`
	Source       string `json:"source"`
}

// DerivativeNormalOrderPlaceResponse represents the response after placing a normal order.
type DerivativeNormalOrderPlaceResponse struct {
	Symbol      string `json:"symbol"`
	ShareStatus string `json:"shareStatus"`
	Status      string `json:"status"`
	MsgType     string `json:"msg_type"`
	ShowPrice   Text   `json:"showPrice"`
	OrderTime   string `json:"orderTime"`
	Type        string `json:"type"`
	AccountCode string `json:"accountCode"`
	OrderNo     Text   `json:"orderNo"`
	Market      string `json:"market"`
	MatchVolume Number `json:"matchVolume"`
	Side        string `json:"side"`
	Volume      Number `json:"volume"`
	PKOrderNo   Text   `json:"pk_orderNo"`
	Channel     string `json:"channel"`
	RefID       string `json:"refID"`
	Group       string `json:"group"`
	AccType     string `json:"accType"`
	Quote       string `json:"quote"`
	AutoType    string `json:"autoType"`
	Product     string `json:"product"`
}

// --- Condition Orders ---

// DerivativeConditionOrderRequest represents a request to place a conditional order.
type DerivativeConditionOrderRequest struct {
	AccountID       string  `json:"accountId"`
	SubAccountID    string  `json:"subAccountId"`
	Side            string  `json:"side"`
	Symbol          string  `json:"symbol"`
	Price           float64 `json:"price"`
	Volume          float64 `json:"volume"`
	Advance         string  `json:"advance,omitempty"`
	RefID           string  `json:"refId,omitempty"`
	OrderType       string  `json:"orderType"`
	Pin             string  `json:"pin,omitempty"`
	Type            string  `json:"type,omitempty"`
	Cmd             string  `json:"cmd,omitempty"`
	CallbackPoint   float64 `json:"callbackPoint"`
	ActivationPrice float64 `json:"activationPrice"`
	SOPrice         float64 `json:"soPrice"`
}

// DerivativeConditionOrderResponse represents a conditional order in list responses.
type DerivativeConditionOrderResponse struct {
	OrderNo     Text   `json:"orderNo"`
	GroupOrder  Text   `json:"groupOrder"`
	PKOrderNo   Text   `json:"pk_orderNo"`
	AccountCode string `json:"accountCode"`
	Side        string `json:"side"`
	Symbol      string `json:"symbol"`
	ShowPrice   Text   `json:"showPrice"`
	Volume      Number `json:"volume"`
	Condition   string `json:"condition"`
	Result      string `json:"result"`
	ActiveTime  string `json:"active_time"`
	SendTime    string `json:"send_time"`
	CancelTime  string `json:"cancel_time"`
	Group       string `json:"group"`
	Channel     string `json:"channel"`
	MaxPrice    Text   `json:"maxPrice"`
	SOPrice     Number `json:"soPrice"`
	OrderType   string `json:"orderType"`
	FromTime    string `json:"from_time"`
	ExpTime     string `json:"exp_time"`
	Status      Text   `json:"status"`
	Details     string `json:"details"`
	Notes       string `json:"notes"`
}

// DerivativeConditionOrderPlaceResponse represents the response after placing a condition order.
type DerivativeConditionOrderPlaceResponse struct {
	Symbol      string `json:"symbol"`
	ShareStatus string `json:"shareStatus"`
	Status      string `json:"status"`
	MsgType     string `json:"msg_type"`
	ShowPrice   Text   `json:"showPrice"`
	OrderTime   string `json:"orderTime"`
	Type        string `json:"type"`
	AccountCode string `json:"accountCode"`
	OrderNo     Text   `json:"orderNo"`
	Market      string `json:"market"`
	MatchVolume Number `json:"matchVolume"`
	Side        string `json:"side"`
	Volume      Number `json:"volume"`
	PKOrderNo   Text   `json:"pk_orderNo"`
	Channel     string `json:"channel"`
	RefID       string `json:"refID"`
	Group       string `json:"group"`
	AccType     string `json:"accType"`
	Quote       string `json:"quote"`
	AutoType    string `json:"autoType"`
	Product     string `json:"product"`
}

// --- Edit Orders ---

// DerivativeChangeNormalOrderRequest represents a request to modify a normal order.
type DerivativeChangeNormalOrderRequest struct {
	AccountID    string  `json:"accountId"`
	SubAccountID string  `json:"subAccountId"`
	OrderNo      string  `json:"orderNo"`
	RefID        string  `json:"refId"`
	NVol         float64 `json:"nvol"`
	NPrice       float64 `json:"nprice"`
}

// DerivativeChangeConditionOrderRequest represents a request to modify a conditional order.
type DerivativeChangeConditionOrderRequest struct {
	AccountID string  `json:"accountId"`
	PKOrderNo string  `json:"pkOrderNo"`
	Type      string  `json:"type"`
	RefID     string  `json:"refId"`
	SOPrice   float64 `json:"soPrice"`
	Cmd       string  `json:"cmd"`
}

// DerivativeChangeNormalOrderResponse represents the response after changing a normal order.
type DerivativeChangeNormalOrderResponse struct {
	OrderNo   Text   `json:"orderNo"`
	MsgType   string `json:"msg_type"`
	Status    string `json:"status"` // PC = pending change
	ShowPrice Text   `json:"showPrice"`
	Volume    Number `json:"volume"`
	PKOrderNo Text   `json:"pk_orderNo"`
}

// DerivativeChangeConditionOrderResponse represents the response after changing a conditional order.
type DerivativeChangeConditionOrderResponse struct {
	ShowPrice Text   `json:"showPrice"` // trigger price
	Price     Text   `json:"price"`
	Volume    Number `json:"volume"`
	PKOrderNo Text   `json:"pkOrderNo"`
	Notes     string `json:"notes"`
}

// --- Cancel Orders ---

// DerivativeCancelNormalOrderRequest represents a request to cancel a normal order.
type DerivativeCancelNormalOrderRequest struct {
	AccountID string `json:"accountId"`
	OrderNo   string `json:"orderNo"`
	Cmd       string `json:"cmd"`
	Pin       string `json:"pin,omitempty"`
	RefID     string `json:"refId,omitempty"`
}

// DerivativeCancelNormalOrderResponse represents the response after cancelling a normal order.
type DerivativeCancelNormalOrderResponse struct {
	OrderNo    Text   `json:"orderNo"`
	MsgType    string `json:"msg_type"`
	Status     string `json:"status"`
	PKOrderNo  Text   `json:"pk_orderNo"`
	CancelTime string `json:"cancelTime"`
}

// DerivativeCancelConditionOrderRequest represents a request to cancel a conditional order.
type DerivativeCancelConditionOrderRequest struct {
	AccountID    string `json:"accountId"`
	SubAccountID string `json:"subAccountId"`
	OrderNo      string `json:"orderNo"`
}

// --- Market Info ---

// DerivativeMarketInfo is one contract in GET /tartarus/v1/derivatives.
type DerivativeMarketInfo struct {
	Symbol          string `json:"symbol"`
	CeilPrice       Number `json:"ceilPrice"`
	FloorPrice      Number `json:"floorPrice"`
	RefPrice        Number `json:"refPrice"`
	BidPrice01      Number `json:"bidPrice01"`
	BidPrice02      Number `json:"bidPrice02"`
	BidPrice03      Number `json:"bidPrice03"`
	BidQtty01       Number `json:"bidQtty01"`
	BidQtty02       Number `json:"bidQtty02"`
	BidQtty03       Number `json:"bidQtty03"`
	OfferPrice01    Number `json:"offerPrice01"`
	OfferPrice02    Number `json:"offerPrice02"`
	OfferPrice03    Number `json:"offerPrice03"`
	OfferQtty01     Number `json:"offerQtty01"`
	OfferQtty02     Number `json:"offerQtty02"`
	OfferQtty03     Number `json:"offerQtty03"`
	MatchPrice      Number `json:"matchPrice"`
	MatchQtty       Number `json:"matchQtty"`
	Change          Number `json:"change"`
	ChangePercent   Number `json:"changePercent"`
	Open            Number `json:"open"`
	High            Number `json:"high"`
	Low             Number `json:"low"`
	Avg             Number `json:"avg"`
	TotalVol        Number `json:"totalVol"`
	OpenVol         Number `json:"openVol"`
	BuyForeignQtty  Number `json:"buyForeignQtty"`
	SellForeignQtty Number `json:"sellForeignQtty"`
	ExpiryDate      string `json:"expiryDate"`
}

// DerivativeMarketInfoResponse is the GET /tartarus/v1/derivatives envelope.
type DerivativeMarketInfoResponse struct {
	Data []DerivativeMarketInfo `json:"data"`
}

// OrderIDResponse represents a generic order ID response from derivative endpoints.
type OrderIDResponse struct {
	OrderID string `json:"orderID"`
}

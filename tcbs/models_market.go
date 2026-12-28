package tcbs

// --- Stock Price (REST) ---

// MarketStockInfo is one row of GET /tartarus/v1/tickerCommons
// (MarketInformationStockNormalResponseDTO). Prices are in VND.
type MarketStockInfo struct {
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
	TotalVal        Number `json:"totalVal"`
	OpenVol         Number `json:"openVol"`
	BuyForeignQtty  Number `json:"buyForeignQtty"`
	SellForeignQtty Number `json:"sellForeignQtty"`
	Room            Text   `json:"room"`
	IndexNumber     Number `json:"indexNumber"`
}

// MarketStockInfoResponse is the tickerCommons response envelope.
type MarketStockInfoResponse struct {
	Data        []MarketStockInfo `json:"data"`
	TradingDate string            `json:"tradingDate"` // DD/MM/YYYY
}

// --- Foreign Room (REST) ---

// ForeignRoomInfo is one row of GET /tartarus/v1/tickerSnaps.
type ForeignRoomInfo struct {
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
	TotalVolume     Number `json:"totalVolume"`
	TotalValue      Number `json:"totalValue"`
	BuyForeignQtty  Number `json:"buyForeignQtty"`
	SellForeignQtty Number `json:"sellForeignQtty"`
	Room            Text   `json:"room"` // shares foreign investors can still buy
}

// ForeignRoomResponse is the tickerSnaps response envelope.
type ForeignRoomResponse struct {
	Data        []ForeignRoomInfo `json:"data"`
	TradingDate string            `json:"tradingDate"` // DD/MM/YYYY
}

// --- Put-Through (REST) ---

// PutThroughResponse holds the put-through advertisements and matches of an exchange.
type PutThroughResponse struct {
	BuyAdv  []PutThroughAdvertisementInfo `json:"buyAdv"`
	SellAdv []PutThroughAdvertisementInfo `json:"sellAdv"`
	Match   []PutThroughMatchInfo         `json:"match"`
}

// PutThroughMatchInfo represents put-through match information.
type PutThroughMatchInfo struct {
	Symbol           string `json:"symbol"`
	Price            Number `json:"price"`
	Vol              Number `json:"vol"`
	Val              Number `json:"val"`
	Time             string `json:"time"`
	AccumulatedValue Number `json:"accumulatedValue"`
}

// PutThroughAdvertisementInfo represents put-through advertisement information.
type PutThroughAdvertisementInfo struct {
	Symbol  string `json:"symbol"`
	Price   Number `json:"price"`
	Vol     Number `json:"vol"`
	Time    string `json:"time"`
	Status  Number `json:"status"`
	Color   Number `json:"color"`
	OrderID string `json:"orderId"`
	Side    string `json:"side"`
}

// --- Intraday History ---

// IntradayHistoryResponse represents intraday price matching history.
type IntradayHistoryResponse struct {
	Ticker        string                `json:"ticker"`
	Page          int                   `json:"page"`
	Size          int                   `json:"size"`
	HeadIndex     int                   `json:"headIndex"`
	NumberOfItems int                   `json:"numberOfItems"`
	Total         int                   `json:"total"`
	Data          []IntradayHistoryItem `json:"data"`
}

// IntradayHistoryItem represents a single intraday trade.
type IntradayHistoryItem struct {
	P   Number `json:"p"`
	V   Number `json:"v"`
	CP  Number `json:"cp"`
	RCP Number `json:"rcp"`
	A   string `json:"a"`
	BA  Number `json:"ba"`
	SA  Number `json:"sa"`
	HL  bool   `json:"hl"`
	PCP Number `json:"pcp"`
	T   string `json:"t"`
}

// --- Supply & Demand ---

// SupplyDemandResponse represents supply and demand data.
type SupplyDemandResponse struct {
	Ticker string             `json:"ticker"`
	Data   []SupplyDemandItem `json:"data"`
}

// SupplyDemandItem represents a single supply/demand data point (bsa-month).
type SupplyDemandItem struct {
	BUP Number `json:"bup"`
	SDP Number `json:"sdp"`
	BSR Number `json:"bsr"`
	T   string `json:"t"`
}

// SupplyDemand15mItem represents a 15-minute supply/demand data point (bsa, bsa-ext).
type SupplyDemand15mItem struct {
	BU  Number `json:"bu"`
	BMS Number `json:"bms"`
	BUP Number `json:"bup"`
	SD  Number `json:"sd"`
	SMS Number `json:"sms"`
	SDP Number `json:"sdp"`
	BSR Number `json:"bsr"`
	T   string `json:"t"`
	S   Number `json:"s"`
}

// SupplyDemand15mResponse wraps a list of 15-minute supply/demand items.
type SupplyDemand15mResponse struct {
	Ticker string                `json:"ticker"`
	Data   []SupplyDemand15mItem `json:"data"`
}

// --- WebSocket Market DTOs ---

// WSStockInfo represents stock information from WebSocket stream.
type WSStockInfo struct {
	Symbol          string  `json:"symbol"`
	CeilPrice       float64 `json:"ceilPrice"`
	FloorPrice      float64 `json:"floorPrice"`
	RefPrice        float64 `json:"refPrice"`
	BidPrice01      float64 `json:"bidPrice01"`
	BidPrice02      float64 `json:"bidPrice02"`
	BidPrice03      float64 `json:"bidPrice03"`
	BidQtty01       float64 `json:"bidQtty01"`
	BidQtty02       float64 `json:"bidQtty02"`
	BidQtty03       float64 `json:"bidQtty03"`
	OfferPrice01    float64 `json:"offerPrice01"`
	OfferPrice02    float64 `json:"offerPrice02"`
	OfferPrice03    float64 `json:"offerPrice03"`
	OfferQtty01     float64 `json:"offerQtty01"`
	OfferQtty02     float64 `json:"offerQtty02"`
	OfferQtty03     float64 `json:"offerQtty03"`
	MatchPrice      float64 `json:"matchPrice"`
	MatchQtty       float64 `json:"matchQtty"`
	Change          float64 `json:"change"`
	ChangePercent   float64 `json:"changePercent"`
	Open            float64 `json:"open"`
	High            float64 `json:"high"`
	Low             float64 `json:"low"`
	TotalVol        float64 `json:"totalVol"`
	TotalVal        float64 `json:"totalVal"`
	OpenVol         float64 `json:"openVol"`
	BuyForeignQtty  float64 `json:"buyForeignQtty"`
	SellForeignQtty float64 `json:"sellForeignQtty"`
	Room            string  `json:"room"`
	Avg             float64 `json:"avg"`
	IndexNumber     float64 `json:"indexNumber"`
}

// WSDerivativeInfo represents derivative information from WebSocket stream.
type WSDerivativeInfo struct {
	Symbol          string  `json:"symbol"`
	CeilPrice       float64 `json:"ceilPrice"`
	FloorPrice      float64 `json:"floorPrice"`
	RefPrice        float64 `json:"refPrice"`
	BidPrice01      float64 `json:"bidPrice01"`
	BidPrice02      float64 `json:"bidPrice02"`
	BidPrice03      float64 `json:"bidPrice03"`
	BidQtty01       float64 `json:"bidQtty01"`
	BidQtty02       float64 `json:"bidQtty02"`
	BidQtty03       float64 `json:"bidQtty03"`
	OfferPrice01    float64 `json:"offerPrice01"`
	OfferPrice02    float64 `json:"offerPrice02"`
	OfferPrice03    float64 `json:"offerPrice03"`
	OfferQtty01     float64 `json:"offerQtty01"`
	OfferQtty02     float64 `json:"offerQtty02"`
	OfferQtty03     float64 `json:"offerQtty03"`
	MatchPrice      float64 `json:"matchPrice"`
	MatchQtty       float64 `json:"matchQtty"`
	Change          float64 `json:"change"`
	ChangePercent   float64 `json:"changePercent"`
	Open            float64 `json:"open"`
	High            float64 `json:"high"`
	Low             float64 `json:"low"`
	TotalVol        float64 `json:"totalVol"`
	OpenVol         float64 `json:"openVol"`
	BuyForeignQtty  float64 `json:"buyForeignQtty"`
	SellForeignQtty float64 `json:"sellForeignQtty"`
	ExpiryDate      string  `json:"expiryDate"`
	Avg             float64 `json:"avg"`
}

// WSForeignIndexInfo represents foreign index information from WebSocket stream.
type WSForeignIndexInfo struct {
	Symbol          string  `json:"symbol"`
	CeilPrice       float64 `json:"ceilPrice"`
	FloorPrice      float64 `json:"floorPrice"`
	RefPrice        float64 `json:"refPrice"`
	BidPrice01      float64 `json:"bidPrice01"`
	BidPrice02      float64 `json:"bidPrice02"`
	BidPrice03      float64 `json:"bidPrice03"`
	BidQtty01       float64 `json:"bidQtty01"`
	BidQtty02       float64 `json:"bidQtty02"`
	BidQtty03       float64 `json:"bidQtty03"`
	OfferPrice01    float64 `json:"offerPrice01"`
	OfferPrice02    float64 `json:"offerPrice02"`
	OfferPrice03    float64 `json:"offerPrice03"`
	OfferQtty01     float64 `json:"offerQtty01"`
	OfferQtty02     float64 `json:"offerQtty02"`
	OfferQtty03     float64 `json:"offerQtty03"`
	MatchPrice      float64 `json:"matchPrice"`
	MatchQtty       float64 `json:"matchQtty"`
	Change          float64 `json:"change"`
	ChangePercent   float64 `json:"changePercent"`
	Open            float64 `json:"open"`
	High            float64 `json:"high"`
	Low             float64 `json:"low"`
	TotalVolume     float64 `json:"totalVolume"`
	TotalValue      float64 `json:"totalValue"`
	BuyForeignQtty  float64 `json:"buyForeignQtty"`
	SellForeignQtty float64 `json:"sellForeignQtty"`
	Room            string  `json:"room"`
	Avg             float64 `json:"avg"`
}

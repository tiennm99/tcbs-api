package tcbs

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestGetDerivativeCashStatus(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/khronos/v1/account/status" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("accountId") != "ACC1" {
			t.Errorf("unexpected accountId: %s", r.URL.Query().Get("accountId"))
		}
		writeJSON(t, w, DerivativeResponse[*TotalCashDerivativeResponse]{
			RC:   "0",
			Data: &TotalCashDerivativeResponse{NAV: 50000000, Cash: 10000000},
		})
	})

	resp, err := client.GetDerivativeCashStatus(context.Background(), "ACC1", "SUB1", "0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Data == nil || resp.Data.NAV != 50000000 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestGetDerivativeOpenPositions(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"rc":"1","data":{"totalVmValue":1.5,"totalMrRequire":2.5,"totalPercentage":3.5,
			"detailData":[{"symbol":"41I1GB000","net":5,"netoffvol":4,"pc_remain":"1.25"}]}}`))
	})

	resp, err := client.GetDerivativeOpenPositions(context.Background(), "ACC1", "SUB1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Data == nil || resp.Data.TotalVMValue != 1.5 || resp.Data.TotalMRRequire != 2.5 || resp.Data.TotalPercentage != 3.5 {
		t.Fatalf("unexpected totals: %+v", resp.Data)
	}
	if len(resp.Data.DetailData) != 1 {
		t.Fatalf("unexpected positions: %+v", resp.Data.DetailData)
	}
	if p := resp.Data.DetailData[0]; p.Net != 5 || p.NetOffVol != 4 || p.PCRemain.Float() != 1.25 {
		t.Errorf("unexpected position: %+v", p)
	}
}

func TestGetDerivativeOpenPositionsEmpty(t *testing.T) {
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"rc":"1","data":{"totalVmValue":0,"totalMrRequire":0,"totalPercentage":0}}`))
	})

	resp, err := client.GetDerivativeOpenPositions(context.Background(), "ACC1", "SUB1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Data == nil || len(resp.Data.DetailData) != 0 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

// serve answers every request with body and records the last request.
func serve(t *testing.T, body string) (*Client, *http.Request, map[string]any) {
	t.Helper()
	last := new(http.Request)
	sent := map[string]any{}
	client, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		*last = *r.Clone(context.Background())
		if r.Method != http.MethodGet {
			if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
				t.Errorf("decode request: %v", err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	})
	return client, last, sent
}

func TestGetDerivativeClosedPositions(t *testing.T) {
	client, _, _ := serve(t, `{"rc":"1","data":[{"symbol":"TOTAL","closePosition":0,"fee":100},
		{"symbol":"41I1GB000","side":"S","openPrice":1180,"closePrice":"1175.5","closePosition":"1/1"}]}`)

	resp, err := client.GetDerivativeClosedPositions(context.Background(), DerivativePositionCloseParams{
		AccountID: "ACC1", SubAccountID: "SUB1", PageNo: 1, PageSize: 10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 2 || resp.Data[0].ClosePosition != "0" || resp.Data[1].ClosePosition != "1/1" || resp.Data[1].ClosePrice != 1175.5 {
		t.Errorf("unexpected response: %+v", resp.Data)
	}
}

func TestGetDerivativeNormalOrders(t *testing.T) {
	client, last, _ := serve(t, `{"rc":"1","data":[{"orderNo":"37","pk_orderNo":7625908,"refId":"ref-0000001",
		"volume":"2","showPrice":"MTL (1198)","matchVolume":"1","orderStatus":"4","isCancel":"0","isAmend":1}]}`)

	resp, err := client.GetDerivativeNormalOrders(context.Background(), DerivativeOrdersParams{
		PageNo: 1, PageSize: 10, AccountID: "ACC1", Symbol: "ALL,ALL", Status: "0", RefID: "ref-0000001",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := last.URL.Query().Get("refId"); got != "ref-0000001" {
		t.Errorf("unexpected refId: %q", got)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	o := resp.Data[0]
	if o.OrderNo != "37" || o.PKOrderNo != "7625908" || o.Volume != 2 || o.ShowPrice != "MTL (1198)" || o.IsCancel != "0" || o.IsAmend != "1" {
		t.Errorf("unexpected order: %+v", o)
	}
}

func TestPlaceDerivativeNormalOrder(t *testing.T) {
	const row = `{"orderNo":1,"pk_orderNo":"7625400","showPrice":"1198.7"}`
	for name, data := range map[string]string{"array": "[" + row + "]", "object": row} {
		t.Run(name, func(t *testing.T) {
			client, last, sent := serve(t, `{"cmd":"Web.placeOrder","rc":"1","rs":"","data":`+data+`}`)

			resp, err := client.PlaceDerivativeNormalOrder(context.Background(), &DerivativeNormalOrderRequest{
				AccountID: "ACC1", SubAccountID: "SUB1", Side: "B", Symbol: "41I1GB000",
				Price: 1198.7, Volume: 1, OrderType: "0", RefID: "ref-0000001",
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if last.Method != http.MethodPost || sent["refId"] != "ref-0000001" {
				t.Errorf("unexpected request: %s %v", last.Method, sent)
			}
			if resp.RC != "1" || len(resp.Data) != 1 {
				t.Fatalf("unexpected response: %+v", resp)
			}
			if o := resp.Data[0]; o.OrderNo != "1" || o.PKOrderNo != "7625400" || o.ShowPrice != "1198.7" {
				t.Errorf("unexpected order: %+v", o)
			}
		})
	}
}

func TestPlaceDerivativeNormalOrderRejected(t *testing.T) {
	client, _, _ := serve(t, `{"rc":"-1","rs":"not enough margin","data":null}`)

	resp, err := client.PlaceDerivativeNormalOrder(context.Background(), &DerivativeNormalOrderRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.RC != "-1" || resp.RS != "not enough margin" || len(resp.Data) != 0 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestGetDerivativeConditionOrders(t *testing.T) {
	client, last, _ := serve(t, `{"rc":"1","data":[{"orderNo":"1","pk_orderNo":"463504","showPrice":"1190.5",
		"volume":"2","soPrice":"1190.5","orderType":"SL","status":"0"}]}`)

	resp, err := client.GetDerivativeConditionOrders(context.Background(), DerivativeConditionOrdersParams{
		AccountID: "ACC1", SubAccountID: "SUB1", PageNo: 1, PageSize: 25, Symbol: "ALL,ALL", OrderStatus: "0",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	const want = "PageSize=25&Symbol=ALL%2CALL&accountId=ACC1&orderStatus=0&orderType=&pageNo=1&subAccountID=SUB1"
	if last.URL.RawQuery != want {
		t.Errorf("query = %s, want %s", last.URL.RawQuery, want)
	}
	if len(resp.Data) != 1 || resp.Data[0].PKOrderNo != "463504" || resp.Data[0].SOPrice != 1190.5 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestPlaceDerivativeConditionOrder(t *testing.T) {
	client, _, sent := serve(t, `{"rc":"1","data":[{"symbol":"41I1GB000","status":"P","orderNo":1,"volume":"1",
		"showPrice":"1504.4","pk_orderNo":"7843961"}]}`)

	resp, err := client.PlaceDerivativeConditionOrder(context.Background(), &DerivativeConditionOrderRequest{
		AccountID: "ACC1", SubAccountID: "SUB1", Side: "B",
		Symbol: "41I1GB000", Price: 1506, Volume: 1, OrderType: "SOL", SOPrice: 1505.7,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, key := range []string{"soPrice", "callbackPoint", "activationPrice"} {
		if _, ok := sent[key]; !ok {
			t.Errorf("required key %s was not sent: %v", key, sent)
		}
	}
	if len(resp.Data) != 1 || resp.Data[0].OrderNo != "1" || resp.Data[0].PKOrderNo != "7843961" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestChangeDerivativeNormalOrder(t *testing.T) {
	client, _, _ := serve(t, `{"rc":"1","data":[{"orderNo":9,"msg_type":"1P","status":"PC","showPrice":"1290.0",
		"volume":"4","pk_orderNo":20029858}]}`)

	resp, err := client.ChangeDerivativeNormalOrder(context.Background(), &DerivativeChangeNormalOrderRequest{
		AccountID: "ACC1", SubAccountID: "SUB1", OrderNo: "9", RefID: "ref-0000001", NVol: 4, NPrice: 1290,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].OrderNo != "9" || resp.Data[0].PKOrderNo != "20029858" || resp.Data[0].Volume != 4 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestChangeDerivativeConditionOrder(t *testing.T) {
	client, _, _ := serve(t, `{"rc":"1","data":[{"showPrice":"1453.9","price":"1362.2","volume":"1",
		"pkOrderNo":"901943","notes":"Stop order"}]}`)

	resp, err := client.ChangeDerivativeConditionOrder(context.Background(), &DerivativeChangeConditionOrderRequest{
		AccountID: "ACC1", PKOrderNo: "901938", RefID: "ref-0000001", SOPrice: 1453.9,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].PKOrderNo != "901943" || resp.Data[0].Price != "1362.2" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestCancelDerivativeNormalOrder(t *testing.T) {
	client, _, _ := serve(t, `{"rc":"1","data":[{"orderNo":1,"status":"PW","pk_orderNo":7625368,"cancelTime":"16:20:15"}]}`)

	resp, err := client.CancelDerivativeNormalOrder(context.Background(), &DerivativeCancelNormalOrderRequest{
		AccountID: "ACC1", OrderNo: "1", Cmd: "Web.cancelOrder",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Status != "PW" || resp.Data[0].OrderNo != "1" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestCancelDerivativeConditionOrder(t *testing.T) {
	client, _, _ := serve(t, `{"cmd":"Web.cancelActivatedOrder","rc":"1","data":[]}`)

	resp, err := client.CancelDerivativeConditionOrder(context.Background(), &DerivativeCancelConditionOrderRequest{
		AccountID: "ACC1", SubAccountID: "SUB1", OrderNo: "463504",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.RC != "1" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestGetDerivativeMarketInfo(t *testing.T) {
	client, last, _ := serve(t, `{"data":[{"symbol":"41I1GB000","matchPrice":"1500.6","openVol":897,"expiryDate":"19/11/2026"}]}`)

	resp, err := client.GetDerivativeMarketInfo(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if last.URL.RawQuery != "" {
		t.Errorf("unexpected query: %s", last.URL.RawQuery)
	}
	if len(resp) != 1 || resp[0].Symbol != "41I1GB000" || resp[0].MatchPrice != 1500.6 || resp[0].OpenVol != 897 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

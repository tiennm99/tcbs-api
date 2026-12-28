package tcbs

import (
	"encoding/json"
	"testing"
)

func TestSettlementIsText(t *testing.T) {
	var s StockHoldingInfo
	if err := json.Unmarshal([]byte(`{"symbol":"FPT","totalQtty":100,"settlement":"DVP2"}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Settlement != "DVP2" || s.TotalQtty != 100 {
		t.Errorf("holding = %+v", s)
	}
}

func TestMarginAccountInfoObjectOrList(t *testing.T) {
	for _, body := range []string{
		`{"accountNo":"ACC001","rtt":1.5,"outstanding":10}`,
		` [{"accountNo":"ACC001","rtt":"1.5","outstanding":"10"}]`,
	} {
		var l marginAccountInfoList
		if err := json.Unmarshal([]byte(body), &l); err != nil {
			t.Fatal(err)
		}
		if len(l) != 1 || l[0].AccountNo != "ACC001" || l[0].RTT != 1.5 || l[0].Outstanding != 10 {
			t.Errorf("%s: %+v", body, l)
		}
	}
}

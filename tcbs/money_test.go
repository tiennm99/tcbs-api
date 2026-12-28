package tcbs

import (
	"context"
	"testing"
)

func TestTransferMoney(t *testing.T) {
	client, last, sent := serve(t, `{"code":"200","message":"OK"}`)

	resp, err := client.TransferMoney(context.Background(), &MoneyTransferRequest{
		SourceAccountNumber:      "ACC1",
		DestinationAccountNumber: "ACC2",
		Amount:                   1000000,
		Description:              "to derivatives",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if last.Method != "POST" || last.URL.Path != "/physis/v1/stock/transfer" {
		t.Errorf("unexpected request: %s %s", last.Method, last.URL.Path)
	}
	if sent["sourceAccountNumber"] != "ACC1" || sent["amount"] != 1000000.0 || sent["description"] != "to derivatives" {
		t.Errorf("unexpected body: %v", sent)
	}
	if resp.Code != "200" || resp.Message != "OK" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestDepositMargin(t *testing.T) {
	client, last, sent := serve(t, `{"cmd":"","rc":"1","rs":"","oID":"","data":[{"transactionId":"TXN-1"}]}`)

	resp, err := client.DepositMargin(context.Background(), &MarginDepositRequest{
		AccountID: "ACC1", SubAccountID: "SUB1", Amount: 5000000, PaymentContent: "deposit",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if last.URL.Path != "/khronos/v1/cash/deposit/update" || sent["paymentContent"] != "deposit" {
		t.Errorf("unexpected request: %s %v", last.URL.Path, sent)
	}
	if resp.RC != "1" || len(resp.Data) != 1 || resp.Data[0].TransactionID != "TXN-1" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestWithdrawMargin(t *testing.T) {
	client, last, _ := serve(t, `{"cmd":"","rc":"1","rs":"","oID":"","data":null}`)

	resp, err := client.WithdrawMargin(context.Background(), &MarginWithdrawRequest{
		AccountID: "ACC1", SubAccountID: "SUB1", Amount: 3000000,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if last.URL.Path != "/khronos/v1/cash/withdraw/update" {
		t.Errorf("unexpected path: %s", last.URL.Path)
	}
	if resp.RC != "1" || len(resp.Data) != 0 {
		t.Errorf("unexpected response: %+v", resp)
	}
}

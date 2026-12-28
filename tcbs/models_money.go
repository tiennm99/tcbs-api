package tcbs

// MoneyTransferRequest represents an internal money transfer request.
type MoneyTransferRequest struct {
	SourceAccountNumber      string  `json:"sourceAccountNumber"`
	DestinationAccountNumber string  `json:"destinationAccountNumber"`
	Amount                   float64 `json:"amount"`
	Description              string  `json:"description"`
}

// MoneyTransferResponse represents the transfer response. Code is "200" on
// success; any other value is an error, even with HTTP status 200.
type MoneyTransferResponse struct {
	Code    Text   `json:"code"`
	Message string `json:"message"`
}

// MarginDepositRequest represents a margin deposit request for derivative accounts.
type MarginDepositRequest struct {
	AccountID      string  `json:"accountId"`
	SubAccountID   string  `json:"subAccountId"`
	Amount         float64 `json:"amount"`
	PaymentContent string  `json:"paymentContent,omitempty"`
}

// MarginWithdrawRequest represents a margin withdrawal request for derivative accounts.
type MarginWithdrawRequest struct {
	AccountID      string  `json:"accountId"`
	SubAccountID   string  `json:"subAccountId"`
	Amount         float64 `json:"amount"`
	PaymentContent string  `json:"paymentContent,omitempty"`
}

// MarginTransaction identifies a margin deposit or withdrawal.
type MarginTransaction struct {
	TransactionID string `json:"transactionId"`
}

// MarginDepositResponse represents the deposit response.
type MarginDepositResponse = DerivativeResponse[List[MarginTransaction]]

// MarginWithdrawResponse represents the withdrawal response. TCBS can send a
// null data, so Data can be empty after a successful withdrawal.
type MarginWithdrawResponse = DerivativeResponse[List[MarginTransaction]]

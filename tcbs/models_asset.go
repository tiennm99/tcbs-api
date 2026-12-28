package tcbs

import "encoding/json"

// --- Stock Assets ---

// SeInfoDTO represents stock asset information. The portal documents Assets;
// an earlier edition of the spec documents Stock and the account fields. Only
// one of the two lists is filled.
type SeInfoDTO struct {
	Object    string             `json:"object"`
	AccountNo string             `json:"accountNo"`
	CustodyID string             `json:"custodyID"`
	FullName  string             `json:"fullName"`
	Stock     []StockHoldingInfo `json:"stock"`
	Assets    []StockAsset       `json:"assets"`
}

// StockAsset is a single holding in the form the portal documents.
type StockAsset struct {
	Symbol      string `json:"symbol"`
	Quantity    Number `json:"quantity"`
	AvgPrice    Number `json:"avgPrice"`
	MarketValue Number `json:"marketValue"`
}

// StockHoldingInfo represents a single stock holding.
type StockHoldingInfo struct {
	Symbol           string `json:"symbol"`
	SecType          string `json:"secType"`
	SecTypeName      string `json:"secTypeName"`
	AvailableTrading Number `json:"availableTrading"`
	Mortgaged        Number `json:"mortgaged"`
	T0               Number `json:"t0"`
	T1               Number `json:"t1"`
	T2               Number `json:"t2"`
	Blocked          Number `json:"blocked"`
	SecuredQuantity  Number `json:"securedQuantity"`
	SellRemain       Number `json:"sellRemain"`
	ExercisedCA      Number `json:"exercisedCA"`
	UnexercisedCA    Number `json:"unexercisedCA"`
	StockDividend    Number `json:"stockDividend"`
	CashDividend     Number `json:"cashDividend"`
	WaitForTrade     Number `json:"waitForTrade"`
	WaitForTransfer  Number `json:"waitForTransfer"`
	WaitForWithdraw  Number `json:"waitForWithdraw"`
	CurrentPrice     Number `json:"currentPrice"`
	CostPrice        Number `json:"costPrice"`
	SellExec         Number `json:"sellExec"`
	OnHold           Number `json:"onHold"`
	TotalQtty        Number `json:"totalQtty"`
	Settlement       Text   `json:"settlement"` // a code such as "DVP2", not a quantity
}

// --- Cash Balance ---

// CashInvestmentResponse represents cash balance information.
type CashInvestmentResponse struct {
	Object     string           `json:"object"`
	TotalCount int              `json:"totalCount"`
	PageSize   int              `json:"pageSize"`
	PageIndex  int              `json:"pageIndex"`
	Data       []CashInvestment `json:"data"`
}

// CashInvestment represents a single cash investment record.
type CashInvestment struct {
	Object           string   `json:"object"`
	IAInfos          []IAInfo `json:"iaInfos"`
	PP0ForBF         Number   `json:"pp0forBF"`
	BankAvlBalanceBF Number   `json:"bankAvlBalanceBF"`
	BodBalance       Number   `json:"bodBalance"`
	CashBalance      Number   `json:"cashBalance"`
	AccountNo        string   `json:"accountNo"`
	CustodyID        string   `json:"custodyID"`
	FullName         string   `json:"fullName"`
	Balance          Number   `json:"balance"`
	AvlAdvanceAmount Number   `json:"avlAdvanceAmount"`
	BuyingAmount     Number   `json:"buyingAmount"`
	BlockAmount      Number   `json:"blockAmount"`
	CashDividend     Number   `json:"cashDevident"` // note: typo in spec
	BankAvlBalance   Number   `json:"bankAvlBalance"`
	BankBlockAmount  Number   `json:"bankBlockAmount"`
	AvlWithdraw      Number   `json:"avlWithdraw"`
	PP0              Number   `json:"pp0"`
	SecureAmtPO      Number   `json:"secureAmtPO"`
	BondBlockAmount  Number   `json:"bondBlockAmount"`
	MBlockAmount     Number   `json:"mBlockAmount"`
	FundBlockAmount  Number   `json:"fundBlockAmount"`
	AvalBondBlock    Number   `json:"avalBondBlockAmount"`
	DepoFee          Number   `json:"depoFee"`
	BCashDividend    Number   `json:"bCashDividend"`
	SCashDividend    Number   `json:"sCashDividend"`
	DSecured         Number   `json:"dsecured"`
	AdUsed           Number   `json:"adused"`
	MrUsed           Number   `json:"mrused"`
}

// IAInfo represents instant account (IA) source information.
type IAInfo struct {
	Partner   string `json:"partner"`
	Available Number `json:"available"`
	Hold      Number `json:"hold"`
}

// --- Cash Statements ---

// TransHistCashStatementsResponse represents cash statement history.
type TransHistCashStatementsResponse struct {
	Response *TransHistCashStatementsData `json:"response"`
}

// TransHistCashStatementsData holds the paged data of cash statements.
type TransHistCashStatementsData struct {
	PageIndex      int                  `json:"pageIndex"`
	PageSize       int                  `json:"pageSize"`
	TotalCreditAmt Number               `json:"totalCreditAmount"`
	TotalDebitAmt  Number               `json:"totalDebitAmount"`
	TotalCount     int                  `json:"totalCount"`
	Data           []CashStatementEntry `json:"data"`
}

// CashStatementEntry represents a single cash statement entry.
type CashStatementEntry struct {
	CustodyID       string `json:"custodyID"`
	TransactionCode string `json:"transactionCode"`
	DebitAmount     Number `json:"debitAmount"`
	TransactionName string `json:"transactionName"`
	Descriptions    string `json:"descriptions"`
	BusinessDate    string `json:"businessDate"`
	TransactionNum  string `json:"transactionNum"`
	AccountNo       string `json:"accountNo"`
	TransactionDate string `json:"transactionDate"`
	CreditAmount    Number `json:"creditAmount"`
}

// UnmarshalJSON implements json.Unmarshaler. It also accepts the misspelled
// "transationDate" key of the earlier spec edition.
func (e *CashStatementEntry) UnmarshalJSON(b []byte) error {
	type plain CashStatementEntry
	v := struct {
		*plain
		Misspelled string `json:"transationDate"`
	}{plain: (*plain)(e)}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	if e.TransactionDate == "" {
		e.TransactionDate = v.Misspelled
	}
	return nil
}

// --- Margin Info ---

// MarginInfoResponse represents debt inquiry response.
type MarginInfoResponse struct {
	Response *MarginInfoData `json:"response"`
}

// MarginInfoData holds paged margin info data.
type MarginInfoData struct {
	TotalRow  int              `json:"totalRow"`
	TotalPage int              `json:"totalPage"`
	Data      []MarginInfoItem `json:"data"`
}

// MarginInfoItem represents a single margin/debt record.
type MarginInfoItem struct {
	RemainingInterestFee Number `json:"remainingInterestFee"`
	ReleasedDay          Number `json:"releasedDay"`
	PrintAmount          Number `json:"printAmount"`
	PaidInterestFee      Number `json:"paidInterestFee"`
	IntAmount            Number `json:"intAmount"`
	ReleaseDate          string `json:"releaseDate"`
	Rate2                Number `json:"rate2"`
	OverDueDate          string `json:"overDueDate"`
	PaidFee              Number `json:"paidFee"`
	ReleasedAmount       Number `json:"releasedAmount"`
	RemainingFee         Number `json:"remainingFee"`
	IntPaid              Number `json:"intPaid"`
	PrinPaid             Number `json:"prinPaid"`
}

// --- Supplementary Loan Package ---

// SupplementaryLoanPackageResponse represents supplementary loan package info.
type SupplementaryLoanPackageResponse struct {
	MarginSureViews []MarginSureView `json:"marginSureViews"`
	TPlus           *TPlusData       `json:"tplus,omitempty"`
}

// MarginSureView represents a margin-sure insurance package.
type MarginSureView struct {
	ID              Number               `json:"id"`
	Name            string               `json:"name"`
	Code            string               `json:"code"`
	SubscriptionFee Number               `json:"subscriptionFee"`
	Status          string               `json:"status"`
	Proposals       []MarginSureProposal `json:"proposals"`
	Default         bool                 `json:"default"`
}

// MarginSureProposal represents a proposal within a margin-sure package.
type MarginSureProposal struct {
	ID                       Number `json:"id"`
	MarginInsuranceID        Number `json:"marginInsuranceId"`
	InterestAdjustmentValue  Number `json:"interestAdjustmentValue"`
	InterestPercentThreshold Number `json:"interestPercentThreshold"`
	ThresholdType            string `json:"thresholdType"`
}

// TPlusData contains T+ loan package info.
type TPlusData struct {
	Data []TPlusPackage `json:"data"`
}

// TPlusPackage represents a single T+ loan package.
type TPlusPackage struct {
	FirstRate                                 Number        `json:"firstRate"`
	ID                                        Number        `json:"id"`
	Name                                      string        `json:"name"`
	Status                                    string        `json:"status"`
	UndueInterestType                         string        `json:"undueInterestType"`
	UndueLadderValue                          []TPlusLadder `json:"undueLadderValue"`
	OverdueInterest                           Number        `json:"overdueInterest"`
	ExtensionInterest                         Number        `json:"extensionInterest"`
	ExtensionInterestBeforeInterestSettlement Number        `json:"extensionInterestBeforeInterestSettlement"`
	InterestCalculationBasis                  Number        `json:"interestCalculationBasis"`
	UndueFee                                  Number        `json:"undueFee"`
	OverdueFee                                Number        `json:"overdueFee"`
	ExtensionFee                              Number        `json:"extensionFee"`
	DebtCollectionFee                         Number        `json:"debtCollectionFee"`
	Description                               string        `json:"description"`
	ValidFrom                                 string        `json:"validFrom"`
}

// TPlusLadder represents a ladder interest rate tier.
type TPlusLadder struct {
	ID        Number `json:"id"`
	Rate      Number `json:"rate"`
	StartDate Number `json:"startDate"`
	DueDate   Number `json:"dueDate"`
}

// --- Loans ---

// LoanResponse represents the loan list response.
type LoanResponse struct {
	Size    int        `json:"size"`
	Content []LoanItem `json:"content"`
}

// LoanItem represents a single loan.
type LoanItem struct {
	OpeningDate        string         `json:"openingDate"`
	DueDate            string         `json:"dueDate"`
	RenewTime          Number         `json:"renewTime"`
	MaxRenewTime       Number         `json:"maxRenewTime"`
	IsRenewable        bool           `json:"isRenewable"`
	ReasonList         []string       `json:"reasonList"`
	Symbol             string         `json:"symbol"`
	ID                 Number         `json:"id"`
	AccountNo          string         `json:"accountNo"`
	Principal          Number         `json:"principal"`
	RemainingPrincipal Number         `json:"remainingPrincipal"`
	Interest           Number         `json:"interest"`
	Rate               Number         `json:"rate"`
	Status             string         `json:"status"`
	LoanDays           Number         `json:"loanDays"`
	MrxLoanID          Number         `json:"mrxLoanId"`
	Fee                Number         `json:"fee"`
	UndueLoanFee       Number         `json:"undueLoanFee"`
	PricingPolicyType  string         `json:"pricingPolicyType"`
	Insurance          *LoanInsurance `json:"insurance,omitempty"`
}

// LoanInsurance represents the margin-sure package attached to a loan.
type LoanInsurance struct {
	InsuranceName string `json:"insuranceName"`
	InsuranceCode string `json:"insuranceCode"`
	InsuranceFee  Number `json:"insuranceFee"`
}

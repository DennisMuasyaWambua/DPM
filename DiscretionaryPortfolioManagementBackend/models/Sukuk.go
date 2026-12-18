package models

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Sukuk is one sovereign or corporate Sukuk holding — a purchased,
// amortised-cost security, not a cash placement like FixedDeposit. Issuer,
// ISIN and everything else here is free-form data entered when the holding
// is booked: nothing about a country or issuer is hardcoded, so adding a
// Sukuk from any new issuer is just another row, exactly like placing a new
// fixed deposit with a new bank.
type Sukuk struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PortfolioID uuid.UUID `gorm:"type:uuid;not null;index" json:"portfolio_id"`
	BankID      uuid.UUID `gorm:"type:uuid;not null;index" json:"bank_id"` // custodian bank

	SukukNumber string `gorm:"size:60;not null;uniqueIndex" json:"sukuk_number"`
	Issuer      string `gorm:"size:150;not null" json:"issuer"`
	ISIN        string `gorm:"size:20;index" json:"isin"`
	Currency    string `gorm:"size:3;not null;default:'USD'" json:"currency"`

	// Purchase terms. CleanCost and SettlementAmount are computed at
	// creation time (face × price/100, plus accrued profit bought) and
	// stored rather than recomputed, matching FixedDeposit's own
	// ExpectedProfit/ExpectedMaturityAmount pattern.
	FaceValue           decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"face_value"`
	CleanPricePct       decimal.Decimal `gorm:"type:numeric(8,4);not null;default:100" json:"clean_price_pct"`
	CleanCost           decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"clean_cost"`
	AccruedProfitBought decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"accrued_profit_bought"`
	SettlementAmount    decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"settlement_amount"`

	// Coupon terms.
	CouponRate      decimal.Decimal `gorm:"type:numeric(12,8);not null" json:"coupon_rate"`
	CouponFrequency string          `gorm:"size:20;not null;default:'SEMI_ANNUAL'" json:"coupon_frequency"`
	// SEMI_ANNUAL, ANNUAL, QUARTERLY
	DayCountBasis string `gorm:"size:20;not null;default:'30_360'" json:"day_count_basis"`

	SettlementDate time.Time `gorm:"type:date;not null" json:"settlement_date"`
	MaturityDate   time.Time `gorm:"type:date;not null;index" json:"maturity_date"`

	// Profit-split percentages (0-100, must sum to 100) for this specific
	// holding. Defaults to the owning portfolio's split when not set —
	// same convention as FixedDeposit.
	ClientSharePercentage decimal.Decimal `gorm:"type:numeric(5,2);not null;default:100" json:"client_share_percentage"`
	SIBKSharePercentage   decimal.Decimal `gorm:"type:numeric(5,2);not null;default:0" json:"sibk_share_percentage"`

	// WHTRatePct lives on the holding itself rather than being inherited
	// from the custodian bank (as FixedDeposit's WHT is): sovereign Sukuk
	// are often treaty-exempt regardless of which bank custodies them, so
	// the rate is a property of the security, not the custodian.
	WHTRatePct decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"wht_rate_pct"`

	Status         helpers.RecordStatus   `gorm:"size:20;not null;default:'ACTIVE';index" json:"status"`
	ApprovalStatus helpers.ApprovalStatus `gorm:"size:20;not null;default:'PENDING'" json:"approval_status"`

	Portfolio Portfolio `gorm:"foreignKey:PortfolioID;references:ID" json:"portfolio,omitempty"`
	Bank      Bank      `gorm:"foreignKey:BankID;references:ID" json:"bank,omitempty"`

	Accruals     []SukukAccrual     `gorm:"foreignKey:SukukID" json:"accruals,omitempty"`
	Transactions []SukukTransaction `gorm:"foreignKey:SukukID" json:"transactions,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// SukukAccrual is one calendar month's coupon accrual and premium/discount
// amortisation for a Sukuk holding — the mirror of FixedDepositAccrual, with
// two differences the asset itself requires: CouponEarned and
// PremiumAmortised are tracked as separate components (so the gross profit
// = CouponEarned + PremiumAmortised, where PremiumAmortised is negative for
// a premium purchase and positive for a discount), and ClosingCarryingValue
// tracks the security's own amortised book value rather than a principal
// that never changes.
//
// SukukID+PeriodEnd carry a composite unique index (idx_sukuk_accrual_period),
// the same per-month billing backstop FixedDepositAccrual relies on.
type SukukAccrual struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SukukID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_sukuk_accrual_period" json:"sukuk_id"`

	AccrualDate time.Time `gorm:"type:date;not null;index" json:"accrual_date"`
	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null;uniqueIndex:idx_sukuk_accrual_period" json:"period_end"`

	OpeningCarryingValue decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"opening_carrying_value"`
	CouponRate           decimal.Decimal `gorm:"type:numeric(12,8);not null" json:"coupon_rate"`
	DayCount             int             `gorm:"not null" json:"day_count"`
	DayCountBasis        string          `gorm:"size:20;not null" json:"day_count_basis"`

	CouponEarned     decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"coupon_earned"`
	PremiumAmortised decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"premium_amortised"`
	GrossProfit      decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"gross_profit"`
	CumulativeProfit decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"cumulative_profit"`

	ClosingCarryingValue decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"closing_carrying_value"`

	WHTRatePct     decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"wht_rate_pct"`
	WHTAmount      decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"wht_amount"`
	NetOfWHTProfit decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"net_of_wht_profit"`

	Status string `gorm:"size:20;not null;default:'CALCULATED'" json:"status"`
	// CALCULATED, POSTED, REVERSED

	JournalEntryID      *uuid.UUID `gorm:"type:uuid;index" json:"journal_entry_id"`
	PayoutTransactionID *uuid.UUID `gorm:"type:uuid;index" json:"payout_transaction_id"`

	Sukuk Sukuk `gorm:"foreignKey:SukukID;references:ID" json:"sukuk,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// SukukCustodyFee is one calendar month's custody fee billed against a
// Sukuk holding, struck on its own carrying value under the custodian
// bank's usual CustodyFeeBasis/Rate — functionally identical to
// FixedDepositCustodyFee, just keyed to a Sukuk instead of a deposit.
type SukukCustodyFee struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SukukID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_sukuk_custody_fee_period" json:"sukuk_id"`

	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null;index;uniqueIndex:idx_sukuk_custody_fee_period" json:"period_end"`

	Basis         string          `gorm:"size:20;not null" json:"basis"`
	RatePct       decimal.Decimal `gorm:"type:numeric(8,4);not null" json:"rate_pct"`
	ExciseDutyPct decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"excise_duty_pct"`
	VATPct        decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"vat_pct"`

	BaseFee    decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"base_fee"`
	ExciseDuty decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"excise_duty"`
	VAT        decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"vat"`
	TotalFee   decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"total_fee"`

	Status string `gorm:"size:20;not null;default:'CALCULATED'" json:"status"` // CALCULATED, PAID

	JournalEntryID     *uuid.UUID `gorm:"type:uuid;index" json:"journal_entry_id"`
	PaidJournalEntryID *uuid.UUID `gorm:"type:uuid;index" json:"paid_journal_entry_id"`

	Sukuk Sukuk `gorm:"foreignKey:SukukID;references:ID" json:"sukuk,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// SukukTransaction records a cash event against a Sukuk holding — a coupon
// received, or the security redeemed at maturity — the mirror of
// FixedDepositTransaction.
type SukukTransaction struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SukukID uuid.UUID `gorm:"type:uuid;not null;index" json:"sukuk_id"`

	TransactionRef  string                         `gorm:"size:60;not null;uniqueIndex" json:"transaction_ref"`
	TransactionType helpers.DepositTransactionType `gorm:"size:30;not null;index" json:"transaction_type"`

	TransactionDate time.Time       `gorm:"type:date;not null;index" json:"transaction_date"`
	ValueDate       time.Time       `gorm:"type:date;not null" json:"value_date"`
	Amount          decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"amount"`
	Currency        string          `gorm:"size:3;not null" json:"currency"`

	Description string `gorm:"type:text" json:"description"`
	ExternalRef string `gorm:"size:100" json:"external_ref"`

	Status string `gorm:"size:20;not null;default:'PENDING';index" json:"status"`
	// PENDING, POSTED, REVERSED

	JournalEntryID *uuid.UUID `gorm:"type:uuid;index" json:"journal_entry_id"`
	ReversalOfID   *uuid.UUID `gorm:"type:uuid;index" json:"reversal_of_id"`

	Sukuk Sukuk `gorm:"foreignKey:SukukID;references:ID" json:"sukuk,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

package models

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// SpecialFund is an external pooled fund (e.g. a Shariah special fund run by
// a third-party manager) held in custody — the shared vehicle multiple
// portfolios can each hold their own lot in, the same role Bank plays for
// FixedDeposit: a fund is created once, then any number of portfolios
// subscribe into it via their own SpecialFundSubscription.
//
// Unlike a fixed deposit or a Sukuk, a special fund has no contractual rate
// to project a schedule from — its return is whatever NAV movement the fund
// manager reports each month (see SpecialFundNAVEntry), which can be
// negative. That's recorded once per fund per month and then allocated
// pro-rata across every subscription live that month, weighted by each
// subscription's own cost basis.
type SpecialFund struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FundCode    string    `gorm:"size:60;not null;uniqueIndex" json:"fund_code"`
	Name        string    `gorm:"size:150;not null" json:"name"`
	FundManager string    `gorm:"size:150" json:"fund_manager"`
	BankID      uuid.UUID `gorm:"type:uuid;not null;index" json:"bank_id"` // custodian bank
	Currency    string    `gorm:"size:3;not null;default:'USD'" json:"currency"`

	Status helpers.RecordStatus `gorm:"size:20;not null;default:'ACTIVE';index" json:"status"`

	Bank          Bank                      `gorm:"foreignKey:BankID;references:ID" json:"bank,omitempty"`
	Subscriptions []SpecialFundSubscription `gorm:"foreignKey:SpecialFundID" json:"subscriptions,omitempty"`
	NAVEntries    []SpecialFundNAVEntry     `gorm:"foreignKey:SpecialFundID" json:"nav_entries,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// SpecialFundSubscription is one portfolio's own lot (cost basis) in a
// SpecialFund — the mirror of FixedDeposit, but against a pooled fund
// instead of a bank placement. Multiple portfolios can each hold their own
// subscription in the same fund, same as multiple fixed deposits sharing a
// bank.
type SpecialFundSubscription struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SpecialFundID uuid.UUID `gorm:"type:uuid;not null;index" json:"special_fund_id"`
	PortfolioID   uuid.UUID `gorm:"type:uuid;not null;index" json:"portfolio_id"`

	SubscriptionNumber string          `gorm:"size:60;not null;uniqueIndex" json:"subscription_number"`
	AmountSubscribed   decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"amount_subscribed"` // cost basis
	SubscriptionDate   time.Time       `gorm:"type:date;not null" json:"subscription_date"`
	// MaturityDate is nil for an open-ended subscription (the common case —
	// a special fund redeems on notice, not a fixed date).
	MaturityDate *time.Time `gorm:"type:date;index" json:"maturity_date"`

	// Profit-split percentages and WHT, same convention as FixedDeposit/Sukuk.
	ClientSharePercentage decimal.Decimal `gorm:"type:numeric(5,2);not null;default:100" json:"client_share_percentage"`
	SIBKSharePercentage   decimal.Decimal `gorm:"type:numeric(5,2);not null;default:0" json:"sibk_share_percentage"`
	WHTRatePct            decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"wht_rate_pct"`

	Status helpers.RecordStatus `gorm:"size:20;not null;default:'ACTIVE';index" json:"status"`

	SpecialFund  SpecialFund              `gorm:"foreignKey:SpecialFundID;references:ID" json:"special_fund,omitempty"`
	Portfolio    Portfolio                `gorm:"foreignKey:PortfolioID;references:ID" json:"portfolio,omitempty"`
	Accruals     []SpecialFundAccrual     `gorm:"foreignKey:SubscriptionID" json:"accruals,omitempty"`
	Transactions []SpecialFundTransaction `gorm:"foreignKey:SubscriptionID" json:"transactions,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// SpecialFundNAVEntry is one calendar month's reported NAV gain or loss for
// the whole fund (all subscriptions combined) — a manual input, since
// there's no formula to project it from, unlike a deposit's rate or a
// Sukuk's coupon. Can be negative. SpecialFundID+PeriodEnd is unique: one
// NAV figure per fund per month.
type SpecialFundNAVEntry struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SpecialFundID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_fund_nav_period" json:"special_fund_id"`

	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null;uniqueIndex:idx_fund_nav_period" json:"period_end"`

	NAVGainLoss decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"nav_gain_loss"`
	Notes       string          `gorm:"type:text" json:"notes"`
	EnteredBy   *uuid.UUID      `gorm:"type:uuid" json:"entered_by"`

	// AllocatedAt is set once this entry has been split across subscriptions
	// and posted as SpecialFundAccrual rows — an entry can be recorded ahead
	// of time and allocated later, but never allocated twice.
	AllocatedAt *time.Time `json:"allocated_at"`

	SpecialFund SpecialFund `gorm:"foreignKey:SpecialFundID;references:ID" json:"special_fund,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// SpecialFundAccrual is one subscription's own share of one month's
// NAVEntry — the mirror of FixedDepositAccrual/SukukAccrual, but GrossProfit
// here is an allocation (AllocatedWeight × that month's NAVGainLoss) rather
// than something computed from a day count. SubscriptionID+PeriodEnd is
// unique, same per-month posting backstop as the other two asset types.
type SpecialFundAccrual struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SubscriptionID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_fund_sub_accrual_period" json:"subscription_id"`
	NAVEntryID     uuid.UUID `gorm:"type:uuid;not null;index" json:"nav_entry_id"`

	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null;uniqueIndex:idx_fund_sub_accrual_period" json:"period_end"`

	OpeningBalance decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"opening_balance"`
	// AllocatedWeight is this subscription's cost-basis share of the whole
	// fund at allocation time (0-1), captured for audit since the fund's
	// total cost basis changes as subscriptions are added.
	AllocatedWeight  decimal.Decimal `gorm:"type:numeric(8,6);not null" json:"allocated_weight"`
	GrossProfit      decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"gross_profit"`
	CumulativeProfit decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"cumulative_profit"`
	ClosingBalance   decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"closing_balance"`

	WHTRatePct     decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"wht_rate_pct"`
	WHTAmount      decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"wht_amount"`
	NetOfWHTProfit decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"net_of_wht_profit"`

	Status string `gorm:"size:20;not null;default:'CALCULATED'" json:"status"`
	// CALCULATED, POSTED, REVERSED

	JournalEntryID      *uuid.UUID `gorm:"type:uuid;index" json:"journal_entry_id"`
	PayoutTransactionID *uuid.UUID `gorm:"type:uuid;index" json:"payout_transaction_id"`

	Subscription SpecialFundSubscription `gorm:"foreignKey:SubscriptionID;references:ID" json:"subscription,omitempty"`
	NAVEntry     SpecialFundNAVEntry     `gorm:"foreignKey:NAVEntryID;references:ID" json:"nav_entry,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// SpecialFundCustodyFee is one calendar month's custody fee billed against
// a subscription's own balance — struck the same way as
// FixedDepositCustodyFee/SukukCustodyFee, charged even in a month the fund
// posts a loss (the custodian still bills regardless of performance).
type SpecialFundCustodyFee struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SubscriptionID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_fund_custody_fee_period" json:"subscription_id"`

	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null;index;uniqueIndex:idx_fund_custody_fee_period" json:"period_end"`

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

	Subscription SpecialFundSubscription `gorm:"foreignKey:SubscriptionID;references:ID" json:"subscription,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// SpecialFundTransaction records a cash event against a subscription — a
// profit distribution received, or a redemption — the mirror of
// FixedDepositTransaction/SukukTransaction.
type SpecialFundTransaction struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SubscriptionID uuid.UUID `gorm:"type:uuid;not null;index" json:"subscription_id"`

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

	Subscription SpecialFundSubscription `gorm:"foreignKey:SubscriptionID;references:ID" json:"subscription,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

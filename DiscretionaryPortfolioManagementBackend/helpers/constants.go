package helpers

type InstrumentType string

const (
	InstrumentTypeTreasuryBill    InstrumentType = "TREASURY_BILL"
	InstrumentTypeGovernmentBond  InstrumentType = "GOVERNMENT_BOND"
	InstrumentTypeEquity          InstrumentType = "EQUITY"
	InstrumentTypeSukuk           InstrumentType = "SUKUK"
	InstrumentTypeFixedDeposit    InstrumentType = "FIXED_DEPOSIT"
	InstrumentTypeMoneyMarketFund InstrumentType = "MONEY_MARKET_FUND"
)

type AssetClass string

const (
	AssetClassFixedIncome AssetClass = "FIXED_INCOME"
	AssetClassEquity      AssetClass = "EQUITY"
	AssetClassCash        AssetClass = "CASH"
	AssetClassAlternative AssetClass = "ALTERNATIVE"
)

type RecordStatus string

const (
	StatusPending   RecordStatus = "PENDING"
	StatusActive    RecordStatus = "ACTIVE"
	StatusMatured   RecordStatus = "MATURED"
	StatusClosed    RecordStatus = "CLOSED"
	StatusCancelled RecordStatus = "CANCELLED"
)

type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "PENDING"
	ApprovalApproved ApprovalStatus = "APPROVED"
	ApprovalRejected ApprovalStatus = "REJECTED"
)

type DepositTransactionType string

const (
	TransactionPlacement  DepositTransactionType = "PLACEMENT"
	TransactionProfit     DepositTransactionType = "PROFIT"
	TransactionMaturity   DepositTransactionType = "MATURITY"
	TransactionWithdrawal DepositTransactionType = "EARLY_WITHDRAWAL"
	TransactionAdjustment DepositTransactionType = "ADJUSTMENT"
)

type JournalStatus string

const (
	JournalDraft    JournalStatus = "DRAFT"
	JournalPending  JournalStatus = "PENDING"
	JournalPosted   JournalStatus = "POSTED"
	JournalReversed JournalStatus = "REVERSED"
)

type AccountType string

const (
	AccountAsset     AccountType = "ASSET"
	AccountLiability AccountType = "LIABILITY"
	AccountEquity    AccountType = "EQUITY"
	AccountIncome    AccountType = "INCOME"
	AccountExpense   AccountType = "EXPENSE"
)

type AccountLevel string

const (
	LevelClass   AccountLevel = "Class"
	LevelGroup   AccountLevel = "Group"
	LevelAccount AccountLevel = "Account"
)

type FinancialStatement string

const (
	StatementBalanceSheet    FinancialStatement = "BS"
	StatementIncomeStatement FinancialStatement = "IS"
)

type NormalBalance string

const (
	NormalBalanceDebit  NormalBalance = "Dr"
	NormalBalanceCredit NormalBalance = "Cr"
)

type ChargeType string

const (
	ChargeTypeFee    ChargeType = "FEE"
	ChargeTypeCharge ChargeType = "CHARGE"
	ChargeTypeTax    ChargeType = "TAX"
)

type ChargeCalculationMethod string

const (
	ChargeCalculationFixed      ChargeCalculationMethod = "FIXED"
	ChargeCalculationPercentage ChargeCalculationMethod = "PERCENTAGE"
)

type ChargeFrequency string

const (
	ChargeFrequencyOneOff         ChargeFrequency = "ONE_OFF"
	ChargeFrequencyMonthly        ChargeFrequency = "MONTHLY"
	ChargeFrequencyQuarterly      ChargeFrequency = "QUARTERLY"
	ChargeFrequencyAnnual         ChargeFrequency = "ANNUAL"
	ChargeFrequencyPerTransaction ChargeFrequency = "PER_TRANSACTION"
)

type ChargeStatus string

const (
	ChargeStatusActive   ChargeStatus = "ACTIVE"
	ChargeStatusInactive ChargeStatus = "INACTIVE"
)

package handlers

import (
	"fmt"
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Chart-of-accounts codes used by the accrual/profit-receipt postings (see
// initializers/chartOfAccountsSeed.go).
const (
	accountAccruedIncome        = "1310" // Dr: profit accrued, not yet received
	accountFixedDepositIncome   = "4110" // Cr: gross profit income on accrual
	accountMgmtFeeExpense       = "5110" // Dr: SIBK's share of profit, expensed to the fund
	accountMgmtFeePayableSIBK   = "2320" // Cr: payable to SIBK for its profit share
	accountCustodyCashKES       = "1130" // Dr/Cr: Absa Custody Account - KES
	accountCustodyCashUSD       = "1140" // Dr/Cr: Absa Custody Account - USD
	accountCustodyFeePayable    = "2330" // Cr: custody fee payable to bank
	accountCustodyFeeExpense    = "5230" // Dr: custody fee expense
	accountClientDistributions  = "3130" // Dr: profit distributions paid out to clients (drawings)
	accountWHTExpense           = "5210" // Dr: withholding tax deducted at source on monthly gross profit
)

// custodyCashAccountCode picks the custody cash account matching a deposit's
// currency; USD is the default for anything other than KES.
func custodyCashAccountCode(currency string) string {
	if currency == "KES" {
		return accountCustodyCashKES
	}
	return accountCustodyCashUSD
}

// journalLineInput is one debit or credit leg of a journal entry, identified
// by chart-of-accounts code (e.g. "1310").
type journalLineInput struct {
	AccountCode string
	Description string
	Debit       decimal.Decimal
	Credit      decimal.Decimal
	// Currency overrides the entry-level currency for this line when set
	// (e.g. a multi-currency cutover import); otherwise the entry-level
	// currency passed to postJournalEntry is used.
	Currency string
}

// getOrCreateAccountingPeriod returns the monthly accounting period covering
// date, creating it (open) if it doesn't exist yet.
func getOrCreateAccountingPeriod(date time.Time) (models.AccountingPeriod, error) {
	name := date.Format("2006-01")

	var period models.AccountingPeriod
	initializers.DB.Where("name = ?", name).First(&period)
	if period.ID != uuid.Nil {
		return period, nil
	}

	start := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, -1)

	period = models.AccountingPeriod{
		Name:      name,
		StartDate: start,
		EndDate:   end,
		Status:    "OPEN",
	}
	if err := initializers.DB.Create(&period).Error; err != nil {
		return models.AccountingPeriod{}, err
	}
	return period, nil
}

// postJournalEntry creates a balanced JournalEntry with its JournalLines in
// a single call. lines must balance (total debits == total credits).
func postJournalEntry(entryDate time.Time, description, sourceType string, sourceID *uuid.UUID, portfolioID *uuid.UUID, currency string, lines []journalLineInput) (*models.JournalEntry, error) {
	if len(lines) == 0 {
		return nil, fmt.Errorf("a journal entry requires at least one line")
	}

	period, err := getOrCreateAccountingPeriod(entryDate)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve accounting period: %w", err)
	}

	totalDebit := decimal.Zero
	totalCredit := decimal.Zero
	journalLines := make([]models.JournalLine, 0, len(lines))

	for _, line := range lines {
		var account models.ChartOfAccount
		initializers.DB.Where("account_code = ?", line.AccountCode).First(&account)
		if account.ID == uuid.Nil {
			return nil, fmt.Errorf("chart of account '%s' not found", line.AccountCode)
		}

		totalDebit = totalDebit.Add(line.Debit)
		totalCredit = totalCredit.Add(line.Credit)

		lineCurrency := currency
		if line.Currency != "" {
			lineCurrency = line.Currency
		}

		journalLines = append(journalLines, models.JournalLine{
			AccountID:   account.ID,
			Description: line.Description,
			Debit:       line.Debit,
			Credit:      line.Credit,
			Currency:    lineCurrency,
		})
	}

	if !totalDebit.Equal(totalCredit) {
		return nil, fmt.Errorf("journal entry does not balance: debits %s, credits %s", totalDebit.String(), totalCredit.String())
	}

	now := time.Now()
	entry := models.JournalEntry{
		EntryNumber: fmt.Sprintf("JE-%s-%s", sourceType, now.Format("20060102150405.000000")),
		PortfolioID: portfolioID,
		PeriodID:    period.ID,
		EntryDate:   entryDate,
		Description: description,
		SourceType:  sourceType,
		SourceID:    sourceID,
		Status:      helpers.JournalPosted,
		TotalDebit:  totalDebit,
		TotalCredit: totalCredit,
		PostedAt:    &now,
		Lines:       journalLines,
	}

	if err := initializers.DB.Create(&entry).Error; err != nil {
		return nil, fmt.Errorf("failed to create journal entry: %w", err)
	}

	return &entry, nil
}

// currencyBalance is one currency's net balance on a credit-normal account —
// positive means still owed (a real outstanding liability), scoped to
// whichever portfolio the caller asks about.
type currencyBalance struct {
	Currency string          `json:"currency"`
	Balance  decimal.Decimal `json:"balance"`
}

// netCreditBalanceByCurrency nets every journal line ever posted against a
// credit-normal account code (e.g. the SIBK fee payable), scoped to one
// portfolio, grouped by currency: credit − debit, so crediting it (raising
// the liability) grows the balance and debiting it (settling the liability)
// shrinks it back down. This is how "what's still outstanding" is read back
// for a liability this system never maintains a separate running total
// for — the journal lines already posted against it are the only record
// that needs to agree with itself.
func netCreditBalanceByCurrency(portfolioID uuid.UUID, accountCode string) ([]currencyBalance, error) {
	var account models.ChartOfAccount
	initializers.DB.Where("account_code = ?", accountCode).First(&account)
	if account.ID == uuid.Nil {
		return nil, fmt.Errorf("chart of account '%s' not found", accountCode)
	}

	var rows []currencyBalance
	err := initializers.DB.Table("journal_lines").
		Select("journal_lines.currency AS currency, COALESCE(SUM(journal_lines.credit),0) - COALESCE(SUM(journal_lines.debit),0) AS balance").
		Joins("JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id").
		Where("journal_lines.account_id = ? AND journal_entries.portfolio_id = ?", account.ID, portfolioID).
		Group("journal_lines.currency").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	positive := make([]currencyBalance, 0, len(rows))
	for _, row := range rows {
		if row.Balance.GreaterThan(decimal.Zero) {
			positive = append(positive, row)
		}
	}
	return positive, nil
}

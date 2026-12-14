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

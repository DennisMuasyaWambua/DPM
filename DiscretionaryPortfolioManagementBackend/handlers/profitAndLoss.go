package handlers

import (
	"errors"
	"sort"
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// errPeriodNotFound is returned by resolveStatementPeriod when period_id is
// given but doesn't match any accounting period.
var errPeriodNotFound = errors.New("accounting period not found")

type profitAndLossLine struct {
	AccountCode string          `json:"account_code"`
	AccountName string          `json:"account_name"`
	Amount      decimal.Decimal `json:"amount"`
}

type profitAndLossStatement struct {
	Currency      string              `json:"currency"`
	Income        []profitAndLossLine `json:"income"`
	TotalIncome   decimal.Decimal     `json:"total_income"`
	Expenses      []profitAndLossLine `json:"expenses"`
	TotalExpenses decimal.Decimal     `json:"total_expenses"`
	NetIncome     decimal.Decimal     `json:"net_income"`
}

// resolveStatementPeriod turns period_id/start_date/end_date query params
// into a concrete [start, end] date range, defaulting to the current
// calendar month to date when nothing is given.
func resolveStatementPeriod(c *gin.Context) (start, end time.Time, period *models.AccountingPeriod, err error) {
	now := time.Now()
	start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	end = now

	if periodIDParam := c.Query("period_id"); periodIDParam != "" {
		periodID, parseErr := uuid.Parse(periodIDParam)
		if parseErr != nil {
			return start, end, nil, parseErr
		}
		var found models.AccountingPeriod
		initializers.DB.First(&found, "id = ?", periodID)
		if found.ID == uuid.Nil {
			return start, end, nil, errPeriodNotFound
		}
		return found.StartDate, found.EndDate, &found, nil
	}

	if startParam := c.Query("start_date"); startParam != "" {
		parsed, parseErr := time.Parse("02-01-2006", startParam)
		if parseErr != nil {
			return start, end, nil, parseErr
		}
		start = parsed
	}
	if endParam := c.Query("end_date"); endParam != "" {
		parsed, parseErr := time.Parse("02-01-2006", endParam)
		if parseErr != nil {
			return start, end, nil, parseErr
		}
		end = parsed
	}
	return start, end, nil, nil
}

// GetProfitAndLossHandler returns an income statement — income and expenses,
// and the net income they produce — aggregated across every portfolio, for
// a chosen date range (an accounting period, or an explicit start/end).
// Unlike the balance sheet (a point-in-time snapshot), this is a flow
// statement: only entries dated within [start, end] count. It's broken out
// per currency, since income and expense accounts aren't currency-specific
// in the chart of accounts and mixing currencies into one total would be
// meaningless.
// @Summary      Profit and loss (income statement)
// @Description  Income and expenses, and net income, aggregated across every portfolio for a date range, broken out per currency
// @Tags         accounting
// @Produce      json
// @Security     ApiKeyAuth
// @Param        period_id   query  string  false  "Accounting period ID"
// @Param        start_date  query  string  false  "Start date, DD-MM-YYYY (ignored if period_id is given; defaults to the start of the current month)"
// @Param        end_date    query  string  false  "End date, DD-MM-YYYY (ignored if period_id is given; defaults to today)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/profitandloss [get]
func GetProfitAndLossHandler(c *gin.Context) {
	start, end, period, err := resolveStatementPeriod(c)
	if errors.Is(err, errPeriodNotFound) {
		c.JSON(404, gin.H{"error": "Accounting period not found"})
		return
	}
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid period_id, start_date or end_date"})
		return
	}

	var lines []models.JournalLine
	initializers.DB.Preload("Account").
		Joins("JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id").
		Where("journal_entries.status = ? AND journal_entries.entry_date BETWEEN ? AND ?", helpers.JournalPosted, start, end).
		Find(&lines)

	type key struct {
		accountID uuid.UUID
		currency  string
	}
	type totals struct {
		code        string
		name        string
		accountType helpers.AccountType
		currency    string
		amount      decimal.Decimal
	}
	byKey := map[key]*totals{}
	for _, line := range lines {
		account := line.Account
		if account.AccountType != helpers.AccountIncome && account.AccountType != helpers.AccountExpense {
			continue
		}
		k := key{accountID: account.ID, currency: line.Currency}
		total, ok := byKey[k]
		if !ok {
			total = &totals{code: account.AccountCode, name: account.AccountName, accountType: account.AccountType, currency: line.Currency}
			byKey[k] = total
		}
		if account.NormalBalance == helpers.NormalBalanceCredit {
			total.amount = total.amount.Add(line.Credit).Sub(line.Debit)
		} else {
			total.amount = total.amount.Add(line.Debit).Sub(line.Credit)
		}
	}

	statementsByCurrency := map[string]*profitAndLossStatement{}
	getStatement := func(currency string) *profitAndLossStatement {
		statement, ok := statementsByCurrency[currency]
		if !ok {
			statement = &profitAndLossStatement{Currency: currency}
			statementsByCurrency[currency] = statement
		}
		return statement
	}

	for _, total := range byKey {
		if total.amount.IsZero() {
			continue
		}
		statement := getStatement(total.currency)
		pnlLine := profitAndLossLine{AccountCode: total.code, AccountName: total.name, Amount: total.amount}
		if total.accountType == helpers.AccountIncome {
			statement.Income = append(statement.Income, pnlLine)
			statement.TotalIncome = statement.TotalIncome.Add(total.amount)
		} else {
			statement.Expenses = append(statement.Expenses, pnlLine)
			statement.TotalExpenses = statement.TotalExpenses.Add(total.amount)
		}
	}

	statements := make([]*profitAndLossStatement, 0, len(statementsByCurrency))
	for _, statement := range statementsByCurrency {
		statement.NetIncome = statement.TotalIncome.Sub(statement.TotalExpenses)
		sort.Slice(statement.Income, func(i, j int) bool { return statement.Income[i].AccountCode < statement.Income[j].AccountCode })
		sort.Slice(statement.Expenses, func(i, j int) bool { return statement.Expenses[i].AccountCode < statement.Expenses[j].AccountCode })
		statements = append(statements, statement)
	}
	sort.Slice(statements, func(i, j int) bool { return statements[i].Currency < statements[j].Currency })

	c.JSON(200, gin.H{
		"start_date": start.Format("2006-01-02"),
		"end_date":   end.Format("2006-01-02"),
		"period":     period,
		"statements": statements,
	})
}

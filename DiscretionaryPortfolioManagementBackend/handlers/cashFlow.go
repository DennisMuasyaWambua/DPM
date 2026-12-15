package handlers

import (
	"errors"
	"sort"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type cashFlowMovement struct {
	SourceType string          `json:"source_type"`
	Label      string          `json:"label"`
	Amount     decimal.Decimal `json:"amount"`
}

type cashFlowStatement struct {
	AccountCode         string             `json:"account_code"`
	AccountName         string             `json:"account_name"`
	Currency            string             `json:"currency"`
	OpeningBalance      decimal.Decimal    `json:"opening_balance"`
	OperatingActivities []cashFlowMovement `json:"operating_activities"`
	TotalOperating      decimal.Decimal    `json:"total_operating"`
	OtherActivities     []cashFlowMovement `json:"other_activities"`
	TotalOther          decimal.Decimal    `json:"total_other"`
	NetChangeInCash     decimal.Decimal    `json:"net_change_in_cash"`
	ClosingBalance      decimal.Decimal    `json:"closing_balance"`
}

// cashFlowLabel describes what a journal source type means as a cash
// movement. ACCRUAL never touches a cash account (it only books a
// receivable), so it never appears here.
func cashFlowLabel(sourceType string) (label string, operating bool) {
	switch sourceType {
	case "FIXED_DEPOSIT":
		return "Profit received from fixed deposits", true
	case "OPENING_BALANCE":
		return "Opening balance / cutover adjustment", false
	default:
		return sourceType, false
	}
}

// GetCashFlowStatementHandler returns a cash flow statement built from the
// actual movements of the custody cash accounts (one statement per
// currency), aggregated across every portfolio, for a chosen date range.
//
// This system only ever journals two kinds of cash movement: a fixed
// deposit's profit receipt (an operating inflow) and an opening-balance
// cutover import (a one-off adjustment, shown separately rather than mixed
// into operating activities). Placing or maturing a fixed deposit's
// principal is not currently journaled to a cash account, so there is no
// investing-activities section — this statement is only as complete as the
// postings the system actually makes.
// @Summary      Cash flow statement
// @Description  Custody cash account movements aggregated across every portfolio for a date range, one statement per currency
// @Tags         accounting
// @Produce      json
// @Security     ApiKeyAuth
// @Param        period_id   query  string  false  "Accounting period ID"
// @Param        start_date  query  string  false  "Start date, DD-MM-YYYY (ignored if period_id is given; defaults to the start of the current month)"
// @Param        end_date    query  string  false  "End date, DD-MM-YYYY (ignored if period_id is given; defaults to today)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/cashflowstatement [get]
func GetCashFlowStatementHandler(c *gin.Context) {
	start, end, period, err := resolveStatementPeriod(c)
	if errors.Is(err, errPeriodNotFound) {
		c.JSON(404, gin.H{"error": "Accounting period not found"})
		return
	}
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid period_id, start_date or end_date"})
		return
	}

	cashAccountCodes := []string{accountCustodyCashKES, accountCustodyCashUSD}

	var lines []models.JournalLine
	initializers.DB.Preload("Account").Preload("JournalEntry").
		Joins("JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id").
		Joins("JOIN chart_of_accounts ON chart_of_accounts.id = journal_lines.account_id").
		Where("journal_entries.status = ? AND chart_of_accounts.account_code IN ?", helpers.JournalPosted, cashAccountCodes).
		Find(&lines)

	statements := map[string]*cashFlowStatement{}
	movementsByAccount := map[string]map[string]*cashFlowMovement{} // accountCode -> sourceType -> movement

	for _, line := range lines {
		account := line.Account
		entry := line.JournalEntry

		statement, ok := statements[account.AccountCode]
		if !ok {
			statement = &cashFlowStatement{AccountCode: account.AccountCode, AccountName: account.AccountName, Currency: line.Currency}
			statements[account.AccountCode] = statement
			movementsByAccount[account.AccountCode] = map[string]*cashFlowMovement{}
		}

		// Custody cash accounts are Dr-normal (ASSET).
		amount := line.Debit.Sub(line.Credit)

		switch {
		case entry.EntryDate.Before(start):
			statement.OpeningBalance = statement.OpeningBalance.Add(amount)
		case entry.EntryDate.After(end):
			// Outside the window entirely; ignore.
		default:
			movements := movementsByAccount[account.AccountCode]
			movement, ok := movements[entry.SourceType]
			if !ok {
				label, _ := cashFlowLabel(entry.SourceType)
				movement = &cashFlowMovement{SourceType: entry.SourceType, Label: label}
				movements[entry.SourceType] = movement
			}
			movement.Amount = movement.Amount.Add(amount)
		}
	}

	for accountCode, statement := range statements {
		for sourceType, movement := range movementsByAccount[accountCode] {
			_, operating := cashFlowLabel(sourceType)
			if operating {
				statement.OperatingActivities = append(statement.OperatingActivities, *movement)
				statement.TotalOperating = statement.TotalOperating.Add(movement.Amount)
			} else {
				statement.OtherActivities = append(statement.OtherActivities, *movement)
				statement.TotalOther = statement.TotalOther.Add(movement.Amount)
			}
		}
		statement.NetChangeInCash = statement.TotalOperating.Add(statement.TotalOther)
		statement.ClosingBalance = statement.OpeningBalance.Add(statement.NetChangeInCash)
		sort.Slice(statement.OperatingActivities, func(i, j int) bool {
			return statement.OperatingActivities[i].Label < statement.OperatingActivities[j].Label
		})
		sort.Slice(statement.OtherActivities, func(i, j int) bool {
			return statement.OtherActivities[i].Label < statement.OtherActivities[j].Label
		})
	}

	result := make([]*cashFlowStatement, 0, len(statements))
	for _, statement := range statements {
		result = append(result, statement)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].AccountCode < result[j].AccountCode })

	c.JSON(200, gin.H{
		"start_date": start.Format("2006-01-02"),
		"end_date":   end.Format("2006-01-02"),
		"period":     period,
		"statements": result,
	})
}

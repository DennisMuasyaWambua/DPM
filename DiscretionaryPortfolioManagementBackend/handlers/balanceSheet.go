package handlers

import (
	"sort"
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// GetAccountingPeriodsHandler lists every accounting period, most recent first.
// @Summary      List accounting periods
// @Description  Returns every accounting period, most recent first
// @Tags         accounting
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/accountingperiods [get]
func GetAccountingPeriodsHandler(c *gin.Context) {
	var periods []models.AccountingPeriod
	initializers.DB.Order("start_date desc").Find(&periods)
	c.JSON(200, gin.H{"accounting_periods": periods})
}

type balanceSheetLine struct {
	AccountCode string          `json:"account_code"`
	AccountName string          `json:"account_name"`
	Balance     decimal.Decimal `json:"balance"`
}

// GetBalanceSheetHandler returns a point-in-time balance sheet — assets,
// liabilities and equity — aggregated across every portfolio: the house
// view of SIBK's overall financial position, as of a chosen accounting
// period's end date (or today, if none is given).
//
// The system never posts a closing-to-equity entry, so without a plug the
// asset side would sit exactly "cumulative net income" above liabilities
// (income accounts are credited on accrual, expense accounts debited on
// payout, and nothing ever lands in an equity account for that). That gap
// is surfaced as a computed "Retained earnings" equity line, so the
// statement satisfies Assets = Liabilities + Equity the way a balance sheet
// should.
// @Summary      Balance sheet
// @Description  Assets, liabilities and equity aggregated across every portfolio, as of a period end (or today)
// @Tags         accounting
// @Produce      json
// @Security     ApiKeyAuth
// @Param        period_id  query  string  false  "Accounting period ID — the balance is as of that period's end date"
// @Param        as_of      query  string  false  "Explicit as-of date, DD-MM-YYYY (ignored if period_id is given; defaults to today)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/balancesheet [get]
func GetBalanceSheetHandler(c *gin.Context) {
	asOf := time.Now()
	var period *models.AccountingPeriod

	if periodIDParam := c.Query("period_id"); periodIDParam != "" {
		periodID, err := uuid.Parse(periodIDParam)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid period_id"})
			return
		}
		var found models.AccountingPeriod
		initializers.DB.First(&found, "id = ?", periodID)
		if found.ID == uuid.Nil {
			c.JSON(404, gin.H{"error": "Accounting period not found"})
			return
		}
		period = &found
		asOf = found.EndDate
	} else if asOfParam := c.Query("as_of"); asOfParam != "" {
		parsed, err := time.Parse("02-01-2006", asOfParam)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid as_of date, expected DD-MM-YYYY"})
			return
		}
		asOf = parsed
	}

	var lines []models.JournalLine
	initializers.DB.Preload("Account").
		Joins("JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id").
		Where("journal_entries.status = ? AND journal_entries.entry_date <= ?", helpers.JournalPosted, asOf).
		Find(&lines)

	type accountTotal struct {
		code          string
		name          string
		accountType   helpers.AccountType
		statement     helpers.FinancialStatement
		normalBalance helpers.NormalBalance
		balance       decimal.Decimal
	}
	totalsByAccount := map[uuid.UUID]*accountTotal{}
	for _, line := range lines {
		account := line.Account
		total, ok := totalsByAccount[account.ID]
		if !ok {
			total = &accountTotal{code: account.AccountCode, name: account.AccountName, accountType: account.AccountType, statement: account.Statement, normalBalance: account.NormalBalance}
			totalsByAccount[account.ID] = total
		}
		if account.NormalBalance == helpers.NormalBalanceCredit {
			total.balance = total.balance.Add(line.Credit).Sub(line.Debit)
		} else {
			total.balance = total.balance.Add(line.Debit).Sub(line.Credit)
		}
	}

	var assets, liabilities, equity []balanceSheetLine
	totalAssets, totalLiabilities, totalEquity, netIncome := decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero

	// contribution is total.balance signed so that it always adds toward the
	// bucket's natural (expected) direction — a contra account (one whose own
	// NormalBalance runs opposite the bucket's, e.g. a debit-normal "Drawings"
	// equity account) must SUBTRACT from the bucket total, not add, since
	// total.balance was computed in that account's own normal-balance
	// direction, which is the opposite sense for a contra account.
	contribution := func(total *accountTotal, bucketNormal helpers.NormalBalance) decimal.Decimal {
		if total.normalBalance == bucketNormal {
			return total.balance
		}
		return total.balance.Neg()
	}

	for _, total := range totalsByAccount {
		if total.statement == helpers.StatementBalanceSheet {
			if total.balance.IsZero() {
				continue
			}
			bsLine := balanceSheetLine{AccountCode: total.code, AccountName: total.name, Balance: total.balance}
			switch total.accountType {
			case helpers.AccountAsset:
				assets = append(assets, bsLine)
				totalAssets = totalAssets.Add(contribution(total, helpers.NormalBalanceDebit))
			case helpers.AccountLiability:
				liabilities = append(liabilities, bsLine)
				totalLiabilities = totalLiabilities.Add(contribution(total, helpers.NormalBalanceCredit))
			case helpers.AccountEquity:
				equity = append(equity, bsLine)
				totalEquity = totalEquity.Add(contribution(total, helpers.NormalBalanceCredit))
			}
			continue
		}
		switch total.accountType {
		case helpers.AccountIncome:
			netIncome = netIncome.Add(total.balance)
		case helpers.AccountExpense:
			netIncome = netIncome.Sub(total.balance)
		}
	}

	equity = append(equity, balanceSheetLine{AccountCode: "RE", AccountName: "Retained earnings (cumulative net income)", Balance: netIncome})
	totalEquity = totalEquity.Add(netIncome)

	sortBalanceSheetLines(assets)
	sortBalanceSheetLines(liabilities)
	sortBalanceSheetLines(equity)

	response := gin.H{
		"as_of":                        asOf.Format("2006-01-02"),
		"period":                       period,
		"assets":                       assets,
		"total_assets":                 totalAssets,
		"liabilities":                  liabilities,
		"total_liabilities":            totalLiabilities,
		"equity":                       equity,
		"total_equity":                 totalEquity,
		"total_liabilities_and_equity": totalLiabilities.Add(totalEquity),
		"balanced":                     totalAssets.Equal(totalLiabilities.Add(totalEquity)),
	}
	c.JSON(200, response)
}

func sortBalanceSheetLines(lines []balanceSheetLine) {
	sort.Slice(lines, func(i, j int) bool { return lines[i].AccountCode < lines[j].AccountCode })
}

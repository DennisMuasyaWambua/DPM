package handlers

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// reportDateRange reads start_date/end_date (DD-MM-YYYY), defaulting to the
// calendar year to date when either is omitted — a sensible "FY so far"
// window for a statement nobody's told otherwise.
func reportDateRange(c *gin.Context) (time.Time, time.Time) {
	now := time.Now()
	start := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(now.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
	if raw := c.Query("start_date"); raw != "" {
		if parsed, err := time.Parse("02-01-2006", raw); err == nil {
			start = parsed
		}
	}
	if raw := c.Query("end_date"); raw != "" {
		if parsed, err := time.Parse("02-01-2006", raw); err == nil {
			end = parsed
		}
	}
	return start, end
}

// netCustodyCashBalance reads a portfolio's own net position in its
// currency's custody cash account straight from the journal lines posted
// against it (debit − credit, since cash is asset/debit-normal) — the same
// source of truth the balance sheet reads, just scoped to one portfolio
// instead of summed across all of them.
func netCustodyCashBalance(portfolioID uuid.UUID, currency string) decimal.Decimal {
	var account models.ChartOfAccount
	initializers.DB.Where("account_code = ?", custodyCashAccountCode(currency)).First(&account)
	if account.ID == uuid.Nil {
		return decimal.Zero
	}
	var result struct{ Balance decimal.Decimal }
	initializers.DB.Table("journal_lines").
		Select("COALESCE(SUM(journal_lines.debit),0) - COALESCE(SUM(journal_lines.credit),0) AS balance").
		Joins("JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id").
		Where("journal_lines.account_id = ? AND journal_entries.portfolio_id = ?", account.ID, portfolioID).
		Scan(&result)
	return result.Balance
}

// depositIDsOf collects a slice of fixed deposits' own IDs — the recurring
// lookup key for pulling their accrual and custody-fee rows.
func depositIDsOf(deposits []models.FixedDeposit) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(deposits))
	for _, fd := range deposits {
		ids = append(ids, fd.ID)
	}
	return ids
}

// portfolioProfitSummary is one portfolio's accrual position over a
// reporting period — gross profit, WHT, custody fees, and the client/SIBK
// split worked out exactly the way a real profit receipt would (see
// payoutSpecificAccruals in accrual.go): net of WHT and custody fees first,
// then split by the portfolio's own percentages. It's a read projection
// over whatever accrual and custody-fee rows already exist for the period —
// it doesn't require profit to have actually been received yet, since a
// statement reports the accrued position regardless of settlement.
type portfolioProfitSummary struct {
	TotalPrincipal     decimal.Decimal
	GrossAccruedProfit decimal.Decimal
	WHTAmount          decimal.Decimal
	CustodyFeeTotal    decimal.Decimal
	NetProfit          decimal.Decimal
	ClientShare        decimal.Decimal
	SIBKShare          decimal.Decimal
	AccruedByDeposit   map[uuid.UUID]decimal.Decimal
}

func summarizePortfolioProfit(portfolio models.Portfolio, deposits []models.FixedDeposit, start, end time.Time) portfolioProfitSummary {
	summary := portfolioProfitSummary{AccruedByDeposit: map[uuid.UUID]decimal.Decimal{}}
	for _, fd := range deposits {
		summary.TotalPrincipal = summary.TotalPrincipal.Add(fd.PrincipalAmount)
	}

	depositIDs := depositIDsOf(deposits)
	if len(depositIDs) == 0 {
		return summary
	}

	var accruals []models.FixedDepositAccrual
	initializers.DB.Where("fixed_deposit_id IN ? AND period_end >= ? AND period_end <= ?", depositIDs, start, end).Find(&accruals)
	for _, a := range accruals {
		summary.GrossAccruedProfit = summary.GrossAccruedProfit.Add(a.AccruedProfit)
		summary.WHTAmount = summary.WHTAmount.Add(a.WHTAmount)
		summary.AccruedByDeposit[a.FixedDepositID] = summary.AccruedByDeposit[a.FixedDepositID].Add(a.AccruedProfit)
	}

	var custodyFees []models.FixedDepositCustodyFee
	initializers.DB.Where("fixed_deposit_id IN ? AND period_end >= ? AND period_end <= ?", depositIDs, start, end).Find(&custodyFees)
	for _, f := range custodyFees {
		summary.CustodyFeeTotal = summary.CustodyFeeTotal.Add(f.TotalFee)
	}

	summary.NetProfit = summary.GrossAccruedProfit.Sub(summary.WHTAmount).Sub(summary.CustodyFeeTotal)
	summary.ClientShare = summary.NetProfit.Mul(portfolio.ClientSharePercentage).Div(decimal.NewFromInt(100)).Round(2)
	summary.SIBKShare = summary.NetProfit.Sub(summary.ClientShare)
	return summary
}

// GetClientStatementHandler builds a single client's investment & accrual
// statement for a period — portfolio summary, fixed deposit breakdown, and
// the fee/income distribution (client vs SIBK share, net of WHT and custody
// fees) behind it.
// @Summary      Client investment statement
// @Description  Builds a client's investment & accrual statement for a portfolio over a period — AUM, accrued profit, cash balance, fixed deposit breakdown, and the client/SIBK fee distribution behind it
// @Tags         reports
// @Produce      json
// @Security     ApiKeyAuth
// @Param        portfolio_id  query  string  true   "Portfolio ID"
// @Param        start_date    query  string  false  "Start date, DD-MM-YYYY (defaults to the start of this calendar year)"
// @Param        end_date      query  string  false  "End date, DD-MM-YYYY (defaults to the end of this calendar year)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/reports/client-statement [get]
func GetClientStatementHandler(c *gin.Context) {
	portfolioIDParam := c.Query("portfolio_id")
	if portfolioIDParam == "" {
		c.JSON(400, gin.H{"error": "portfolio_id is required"})
		return
	}
	portfolioID, err := uuid.Parse(portfolioIDParam)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio_id"})
		return
	}
	if err := validateAccrualDateRange(c); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	start, end := reportDateRange(c)

	var portfolio models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	var deposits []models.FixedDeposit
	initializers.DB.Preload("Bank").Where("portfolio_id = ?", portfolioID).Order("deposit_number").Find(&deposits)

	summary := summarizePortfolioProfit(portfolio, deposits, start, end)
	cashBalance := netCustodyCashBalance(portfolioID, portfolio.BaseCurrency)

	depositRows := make([]gin.H, 0, len(deposits))
	for _, fd := range deposits {
		depositRows = append(depositRows, gin.H{
			"deposit_number":   fd.DepositNumber,
			"bank_name":        fd.Bank.Name,
			"currency":         fd.Currency,
			"placement_date":   fd.PlacementDate.Format("2006-01-02"),
			"maturity_date":    fd.MaturityDate.Format("2006-01-02"),
			"principal_amount": fd.PrincipalAmount,
			"profit_rate":      fd.ProfitRate,
			"accrued_profit":   summary.AccruedByDeposit[fd.ID],
			"status":           fd.Status,
		})
	}

	c.JSON(200, gin.H{
		"portfolio": gin.H{
			"id":                      portfolio.ID,
			"portfolio_code":          portfolio.PortfolioCode,
			"name":                    portfolio.Name,
			"client_name":             portfolio.Client.Name,
			"custodian_bank":          portfolio.CustodianBank.Name,
			"base_currency":           portfolio.BaseCurrency,
			"client_share_percentage": portfolio.ClientSharePercentage,
			"sibk_share_percentage":   portfolio.SIBKSharePercentage,
		},
		"period": gin.H{
			"start_date": start.Format("2006-01-02"),
			"end_date":   end.Format("2006-01-02"),
		},
		"total_principal":       summary.TotalPrincipal,
		"cash_balance":          cashBalance,
		"total_portfolio_value": summary.TotalPrincipal.Add(cashBalance),
		"gross_accrued_profit":  summary.GrossAccruedProfit,
		"wht_amount":            summary.WHTAmount,
		"custody_fee_total":     summary.CustodyFeeTotal,
		"net_profit":            summary.NetProfit,
		"client_share":          summary.ClientShare,
		"sibk_share":            summary.SIBKShare,
		"deposits":              depositRows,
	})
}

// GetSIBKStatementHandler builds the firm-wide SIBK share & fee allocation
// statement for a period — every portfolio's principal, SIBK-allocated
// principal, accrued profit, and SIBK share, plus whatever of that share is
// still outstanding as an unclaimed payable (see handlers/payables.go's
// ClaimSIBKShareHandler for how that balance actually gets settled).
// @Summary      SIBK share & fee allocation statement
// @Description  Builds the firm-wide SIBK share & fee allocation statement for a period — every portfolio's principal, SIBK share of accrued profit, and outstanding SIBK payable
// @Tags         reports
// @Produce      json
// @Security     ApiKeyAuth
// @Param        start_date  query  string  false  "Start date, DD-MM-YYYY (defaults to the start of this calendar year)"
// @Param        end_date    query  string  false  "End date, DD-MM-YYYY (defaults to the end of this calendar year)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Router       /api/reports/sibk-statement [get]
func GetSIBKStatementHandler(c *gin.Context) {
	if err := validateAccrualDateRange(c); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	start, end := reportDateRange(c)

	var portfolios []models.Portfolio
	initializers.DB.Preload("Client").Find(&portfolios)

	rows := make([]gin.H, 0, len(portfolios))
	totalPrincipal := decimal.Zero
	totalSIBKPrincipal := decimal.Zero
	totalGrossProfit := decimal.Zero
	totalSIBKShare := decimal.Zero
	totalOutstanding := decimal.Zero

	for _, portfolio := range portfolios {
		var deposits []models.FixedDeposit
		initializers.DB.Where("portfolio_id = ?", portfolio.ID).Find(&deposits)
		if len(deposits) == 0 {
			continue
		}

		summary := summarizePortfolioProfit(portfolio, deposits, start, end)
		sibkPrincipal := summary.TotalPrincipal.Mul(portfolio.SIBKSharePercentage).Div(decimal.NewFromInt(100)).Round(2)

		outstanding := decimal.Zero
		if balances, err := netCreditBalanceByCurrency(portfolio.ID, accountMgmtFeePayableSIBK); err == nil {
			for _, balance := range balances {
				outstanding = outstanding.Add(balance.Balance)
			}
		}

		status := "Settled"
		if outstanding.GreaterThan(decimal.Zero) {
			status = "Outstanding"
		}

		rows = append(rows, gin.H{
			"portfolio_code":           portfolio.PortfolioCode,
			"portfolio_name":           portfolio.Name,
			"client_name":              portfolio.Client.Name,
			"total_principal":          summary.TotalPrincipal,
			"sibk_share_percentage":    portfolio.SIBKSharePercentage,
			"sibk_principal":           sibkPrincipal,
			"gross_accrued_profit":     summary.GrossAccruedProfit,
			"sibk_accrued_share":       summary.SIBKShare,
			"outstanding_sibk_payable": outstanding,
			"status":                   status,
		})

		totalPrincipal = totalPrincipal.Add(summary.TotalPrincipal)
		totalSIBKPrincipal = totalSIBKPrincipal.Add(sibkPrincipal)
		totalGrossProfit = totalGrossProfit.Add(summary.GrossAccruedProfit)
		totalSIBKShare = totalSIBKShare.Add(summary.SIBKShare)
		totalOutstanding = totalOutstanding.Add(outstanding)
	}

	c.JSON(200, gin.H{
		"period": gin.H{
			"start_date": start.Format("2006-01-02"),
			"end_date":   end.Format("2006-01-02"),
		},
		"total_principal":        totalPrincipal,
		"total_sibk_principal":   totalSIBKPrincipal,
		"total_gross_profit":     totalGrossProfit,
		"total_sibk_share":       totalSIBKShare,
		"total_outstanding_sibk": totalOutstanding,
		"portfolios":             rows,
	})
}

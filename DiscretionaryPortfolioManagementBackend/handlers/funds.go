package handlers

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type portfolioFundsSplit struct {
	PortfolioID           uuid.UUID       `json:"portfolio_id"`
	PortfolioCode         string          `json:"portfolio_code"`
	PortfolioName         string          `json:"portfolio_name"`
	ClientName            string          `json:"client_name"`
	Currency              string          `json:"currency"`
	ClientSharePercentage decimal.Decimal `json:"client_share_percentage"`
	SIBKSharePercentage   decimal.Decimal `json:"sibk_share_percentage"`
	TotalProfitReceived   decimal.Decimal `json:"total_profit_received"`
	ClientShare           decimal.Decimal `json:"client_share"`
	SIBKShare             decimal.Decimal `json:"sibk_share"`
}

// fundsTransaction is a single profit receipt's contribution to the
// client/SIBK split, used as the drill-down behind a funds total: every
// figure on the summary cards and the per-portfolio table is just a sum of
// these rows, so showing the rows *is* showing how the figure was arrived at.
type fundsTransaction struct {
	TransactionID   uuid.UUID       `json:"transaction_id"`
	JournalEntryID  *uuid.UUID      `json:"journal_entry_id"`
	TransactionRef  string          `json:"transaction_ref"`
	TransactionDate time.Time       `json:"transaction_date"`
	PortfolioID     uuid.UUID       `json:"portfolio_id"`
	PortfolioCode   string          `json:"portfolio_code"`
	ClientName      string          `json:"client_name"`
	DepositNumber   string          `json:"deposit_number"`
	Currency        string          `json:"currency"`
	Amount          decimal.Decimal `json:"amount"`
	ClientShare     decimal.Decimal `json:"client_share"`
	SIBKShare       decimal.Decimal `json:"sibk_share"`
}

// GetClientSIBKFundsHandler breaks down how much profit has been received to
// date and how it split between the client and SIBK (the manager): overall
// per currency, per portfolio, and transaction-by-transaction so each total
// can be traced back to the individual profit receipts that produced it.
//
// The SIBK share is read back from the actual journal line booked to the
// SIBK fee-payable account on each payout, so it reflects the split
// percentage that was in effect at the time of that payout rather than
// assuming today's portfolio/deposit setting applied throughout. Client
// share is whatever remains of each receipt after SIBK's booked share is
// set aside.
// @Summary      Client vs SIBK funds breakdown
// @Description  Total profit received and how it split between the client and SIBK, per currency, per portfolio, and per contributing transaction
// @Tags         accounting
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/funds/client-sibk-split [get]
func GetClientSIBKFundsHandler(c *gin.Context) {
	var transactions []models.FixedDepositTransaction
	initializers.DB.Preload("FixedDeposit.Portfolio.Client").
		Where("transaction_type = ?", helpers.TransactionProfit).
		Order("transaction_date desc").
		Find(&transactions)

	var sibkLines []models.JournalLine
	initializers.DB.Joins("JOIN chart_of_accounts ON chart_of_accounts.id = journal_lines.account_id").
		Where("chart_of_accounts.account_code = ?", accountMgmtFeePayableSIBK).
		Find(&sibkLines)

	sibkByEntry := map[uuid.UUID]decimal.Decimal{}
	for _, line := range sibkLines {
		sibkByEntry[line.JournalEntryID] = sibkByEntry[line.JournalEntryID].Add(line.Credit)
	}

	fundsTransactions := make([]fundsTransaction, 0, len(transactions))
	for _, tx := range transactions {
		fd := tx.FixedDeposit
		sibkShare := decimal.Zero
		if tx.JournalEntryID != nil {
			sibkShare = sibkByEntry[*tx.JournalEntryID]
		}
		fundsTransactions = append(fundsTransactions, fundsTransaction{
			TransactionID:   tx.ID,
			JournalEntryID:  tx.JournalEntryID,
			TransactionRef:  tx.TransactionRef,
			TransactionDate: tx.TransactionDate,
			PortfolioID:     fd.PortfolioID,
			PortfolioCode:   fd.Portfolio.PortfolioCode,
			ClientName:      fd.Portfolio.Client.Name,
			DepositNumber:   fd.DepositNumber,
			Currency:        tx.Currency,
			Amount:          tx.Amount,
			SIBKShare:       sibkShare,
			ClientShare:     tx.Amount.Sub(sibkShare),
		})
	}

	type fundsKey struct {
		portfolioID uuid.UUID
		currency    string
	}
	totals := map[fundsKey]*portfolioFundsSplit{}
	for _, tx := range transactions {
		fd := tx.FixedDeposit
		k := fundsKey{portfolioID: fd.PortfolioID, currency: tx.Currency}
		if _, ok := totals[k]; !ok {
			totals[k] = &portfolioFundsSplit{
				PortfolioID:           fd.PortfolioID,
				PortfolioCode:         fd.Portfolio.PortfolioCode,
				PortfolioName:         fd.Portfolio.Name,
				ClientName:            fd.Portfolio.Client.Name,
				Currency:              tx.Currency,
				ClientSharePercentage: fd.Portfolio.ClientSharePercentage,
				SIBKSharePercentage:   fd.Portfolio.SIBKSharePercentage,
			}
		}
	}
	for _, ftx := range fundsTransactions {
		k := fundsKey{portfolioID: ftx.PortfolioID, currency: ftx.Currency}
		entry := totals[k]
		entry.TotalProfitReceived = entry.TotalProfitReceived.Add(ftx.Amount)
		entry.SIBKShare = entry.SIBKShare.Add(ftx.SIBKShare)
		entry.ClientShare = entry.ClientShare.Add(ftx.ClientShare)
	}

	results := make([]*portfolioFundsSplit, 0, len(totals))
	for _, entry := range totals {
		results = append(results, entry)
	}

	// Totals per currency (never summed across currencies, which would be meaningless).
	byCurrency := map[string]*portfolioFundsSplit{}
	for _, entry := range results {
		totalForCurrency, ok := byCurrency[entry.Currency]
		if !ok {
			totalForCurrency = &portfolioFundsSplit{Currency: entry.Currency}
			byCurrency[entry.Currency] = totalForCurrency
		}
		totalForCurrency.TotalProfitReceived = totalForCurrency.TotalProfitReceived.Add(entry.TotalProfitReceived)
		totalForCurrency.SIBKShare = totalForCurrency.SIBKShare.Add(entry.SIBKShare)
		totalForCurrency.ClientShare = totalForCurrency.ClientShare.Add(entry.ClientShare)
	}
	currencyTotals := make([]*portfolioFundsSplit, 0, len(byCurrency))
	for _, entry := range byCurrency {
		currencyTotals = append(currencyTotals, entry)
	}

	c.JSON(200, gin.H{"funds": results, "totals_by_currency": currencyTotals, "transactions": fundsTransactions})
}

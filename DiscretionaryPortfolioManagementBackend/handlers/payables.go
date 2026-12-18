package handlers

import (
	"fmt"
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Settling what a portfolio's fixed-deposit profit has carved off, three
// ways — paying the custodian what's billed against Custody Fee Payable
// (2330), claiming SIBK's own management-fee share out of what's sitting in
// Fund Management Fee Payable (2320), and paying out whatever of the
// client's own share hasn't been distributed yet. All three move cash out
// of custody; none of them touch the accrual/receipt postings that raised
// them in the first place.
//
// Custody fees are tracked in their own ledger table (FixedDepositCustodyFee,
// CALCULATED → PAID) since they're billed per fixed deposit, independent of
// whether that deposit's profit has even been received yet. SIBK's share is
// read back from the real outstanding balance on account 2320 (see
// netCreditBalanceByCurrency) — a true liability that was credited the
// moment profit was received. The client's share has no equivalent payable
// account of its own: it's derived the same way GetClientSIBKFundsHandler
// derives it (whatever of each profit receipt wasn't SIBK's share), less
// whatever has already been paid out via account 3130.

// PortfolioPayablesSummary is what a portfolio currently owes, per currency,
// across all three settleable payables.
type PortfolioPayablesSummary struct {
	CustodyFees []CustodyFeeOutstanding `json:"custody_fees"`
	SIBKShare   []currencyBalance       `json:"sibk_share"`
	ClientShare []currencyBalance       `json:"client_share"`
}

// CustodyFeeOutstanding is one unpaid custody fee row, with enough of its
// fixed deposit's own identity attached for a settlement screen to show
// what it's actually for.
type CustodyFeeOutstanding struct {
	ID             uuid.UUID       `json:"id"`
	FixedDepositID uuid.UUID       `json:"fixed_deposit_id"`
	DepositNumber  string          `json:"deposit_number"`
	BankName       string          `json:"bank_name"`
	PeriodStart    time.Time       `json:"period_start"`
	PeriodEnd      time.Time       `json:"period_end"`
	Currency       string          `json:"currency"`
	TotalFee       decimal.Decimal `json:"total_fee"`
}

// computePortfolioPayables is the shared logic behind both the single- and
// all-portfolio payables views — everything currently outstanding for one
// portfolio across the three settleable payables, per currency.
func computePortfolioPayables(portfolioID uuid.UUID) (*PortfolioPayablesSummary, error) {
	var deposits []models.FixedDeposit
	initializers.DB.Preload("Bank").Where("portfolio_id = ?", portfolioID).Find(&deposits)
	depositIDs := make([]uuid.UUID, 0, len(deposits))
	depositByID := map[uuid.UUID]models.FixedDeposit{}
	for _, fd := range deposits {
		depositIDs = append(depositIDs, fd.ID)
		depositByID[fd.ID] = fd
	}

	var custodyFeeRows []models.FixedDepositCustodyFee
	if len(depositIDs) > 0 {
		initializers.DB.Where("fixed_deposit_id IN ? AND status = ?", depositIDs, "CALCULATED").
			Order("period_end asc").Find(&custodyFeeRows)
	}
	outstandingFees := make([]CustodyFeeOutstanding, 0, len(custodyFeeRows))
	for _, fee := range custodyFeeRows {
		fd := depositByID[fee.FixedDepositID]
		outstandingFees = append(outstandingFees, CustodyFeeOutstanding{
			ID:             fee.ID,
			FixedDepositID: fee.FixedDepositID,
			DepositNumber:  fd.DepositNumber,
			BankName:       fd.Bank.Name,
			PeriodStart:    fee.PeriodStart,
			PeriodEnd:      fee.PeriodEnd,
			Currency:       fd.Currency,
			TotalFee:       fee.TotalFee,
		})
	}

	sibkOutstanding, err := netCreditBalanceByCurrency(portfolioID, accountMgmtFeePayableSIBK)
	if err != nil {
		return nil, fmt.Errorf("failed to compute SIBK share: %w", err)
	}

	clientOutstanding, err := outstandingClientShareByCurrency(portfolioID)
	if err != nil {
		return nil, fmt.Errorf("failed to compute client share: %w", err)
	}

	return &PortfolioPayablesSummary{
		CustodyFees: outstandingFees,
		SIBKShare:   sibkOutstanding,
		ClientShare: clientOutstanding,
	}, nil
}

// GetPortfolioPayablesHandler lists everything currently outstanding for a
// portfolio across the three settleable payables, per currency, so a
// settlement screen can show what there is to clear before anyone decides
// how much of each to pay.
// @Summary      Outstanding payables for a portfolio
// @Description  Lists outstanding custody fees, SIBK's unclaimed management-fee share, and the client's undistributed profit share, per currency
// @Tags         accruals
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path  string  true  "Portfolio ID"
// @Success      200  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/portfolios/{id}/payables [get]
func GetPortfolioPayablesHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio id"})
		return
	}

	var portfolio models.Portfolio
	initializers.DB.First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	payables, err := computePortfolioPayables(portfolioID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"portfolio_id": portfolioID,
		"payables":     payables,
	})
}

// PortfolioPayablesRow is one portfolio's outstanding payables, for the
// all-portfolios view — tagged with enough of the portfolio's own identity
// to tell rows apart when several are shown together.
type PortfolioPayablesRow struct {
	PortfolioID   uuid.UUID                `json:"portfolio_id"`
	PortfolioCode string                   `json:"portfolio_code"`
	PortfolioName string                   `json:"portfolio_name"`
	ClientName    string                   `json:"client_name"`
	Payables      PortfolioPayablesSummary `json:"payables"`
}

// GetAllPortfolioPayablesHandler lists outstanding payables across every
// portfolio that has at least one — the "All portfolios" view of the same
// settlement screen GetPortfolioPayablesHandler shows for one at a time.
// @Summary      Outstanding payables across all portfolios
// @Description  Lists outstanding custody fees, portfolio charges, SIBK's unclaimed management-fee share, and the client's undistributed profit share, for every portfolio that has at least one
// @Tags         accruals
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/payables [get]
func GetAllPortfolioPayablesHandler(c *gin.Context) {
	var portfolios []models.Portfolio
	initializers.DB.Preload("Client").Find(&portfolios)

	rows := make([]PortfolioPayablesRow, 0, len(portfolios))
	for _, portfolio := range portfolios {
		payables, err := computePortfolioPayables(portfolio.ID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if len(payables.CustodyFees) == 0 && len(payables.SIBKShare) == 0 && len(payables.ClientShare) == 0 {
			continue
		}
		rows = append(rows, PortfolioPayablesRow{
			PortfolioID:   portfolio.ID,
			PortfolioCode: portfolio.PortfolioCode,
			PortfolioName: portfolio.Name,
			ClientName:    portfolio.Client.Name,
			Payables:      *payables,
		})
	}

	c.JSON(200, gin.H{"portfolios": rows})
}

// outstandingClientShareByCurrency is how much of the client's own profit
// share, across every profit receipt this portfolio's fixed deposits have
// ever had, is still sitting undistributed: total received less SIBK's own
// booked share (the same derivation GetClientSIBKFundsHandler uses), less
// whatever has already been paid out via account 3130.
func outstandingClientShareByCurrency(portfolioID uuid.UUID) ([]currencyBalance, error) {
	var transactions []models.FixedDepositTransaction
	initializers.DB.Joins("JOIN fixed_deposits ON fixed_deposits.id = fixed_deposit_transactions.fixed_deposit_id").
		Where("fixed_deposits.portfolio_id = ? AND fixed_deposit_transactions.transaction_type = ?", portfolioID, helpers.TransactionProfit).
		Find(&transactions)

	var sibkLines []models.JournalLine
	initializers.DB.Joins("JOIN chart_of_accounts ON chart_of_accounts.id = journal_lines.account_id").
		Where("chart_of_accounts.account_code = ?", accountMgmtFeePayableSIBK).
		Find(&sibkLines)
	sibkByEntry := map[uuid.UUID]decimal.Decimal{}
	for _, line := range sibkLines {
		sibkByEntry[line.JournalEntryID] = sibkByEntry[line.JournalEntryID].Add(line.Credit)
	}

	received := map[string]decimal.Decimal{}
	for _, tx := range transactions {
		sibkShare := decimal.Zero
		if tx.JournalEntryID != nil {
			sibkShare = sibkByEntry[*tx.JournalEntryID]
		}
		received[tx.Currency] = received[tx.Currency].Add(tx.Amount.Sub(sibkShare))
	}

	// accountClientDistributions (3130) is debit-normal and only ever
	// debited (a distribution never gets reversed by crediting it back) —
	// so "what's been distributed so far" is just its debit total, scoped
	// to this portfolio. netCreditBalanceByCurrency nets credit-minus-debit
	// and only keeps positive rows, which would always exclude a
	// purely-debited account, so this is its own plain debit-sum query
	// rather than a reuse of that helper.
	var distributedRows []currencyBalance
	var account models.ChartOfAccount
	initializers.DB.Where("account_code = ?", accountClientDistributions).First(&account)
	if account.ID != uuid.Nil {
		initializers.DB.Table("journal_lines").
			Select("journal_lines.currency AS currency, COALESCE(SUM(journal_lines.debit),0) AS balance").
			Joins("JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id").
			Where("journal_lines.account_id = ? AND journal_entries.portfolio_id = ?", account.ID, portfolioID).
			Group("journal_lines.currency").
			Scan(&distributedRows)
	}

	distributedByCurrency := map[string]decimal.Decimal{}
	for _, row := range distributedRows {
		distributedByCurrency[row.Currency] = row.Balance
	}

	results := make([]currencyBalance, 0, len(received))
	for currency, total := range received {
		outstanding := total.Sub(distributedByCurrency[currency])
		if outstanding.GreaterThan(decimal.Zero) {
			results = append(results, currencyBalance{Currency: currency, Balance: outstanding})
		}
	}
	return results, nil
}

// PayCustodyFeesHandler settles real outstanding custody fee rows — pass
// specific fee_ids to pay exactly those, or a currency to sweep every
// outstanding fee in that currency for the portfolio. Each is its own Dr
// Custody Fee Payable (2330) / Cr custody cash posting, dated payment_date.
// @Summary      Pay outstanding custody fees
// @Description  Settles specific or all-outstanding-in-a-currency custody fee rows for a portfolio, posting Dr Custody Fee Payable / Cr custody cash for each
// @Tags         accruals
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        body  body      object{fee_ids=[]string,currency=string,payment_date=string}  true  "Either fee_ids or currency, plus date in DD-MM-YYYY format"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/portfolios/{id}/custody-fees/pay [post]
func PayCustodyFeesHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio id"})
		return
	}

	var body struct {
		FeeIDs      []string `json:"fee_ids"`
		Currency    string   `json:"currency"`
		PaymentDate string   `json:"payment_date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	if len(body.FeeIDs) == 0 && body.Currency == "" {
		c.JSON(400, gin.H{"error": "Give either fee_ids or a currency to pay"})
		return
	}

	paymentDate := time.Now()
	if body.PaymentDate != "" {
		paymentDate, err = time.Parse("02-01-2006", body.PaymentDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid payment_date, expected format DD-MM-YYYY"})
			return
		}
	}

	var deposits []models.FixedDeposit
	initializers.DB.Where("portfolio_id = ?", portfolioID).Find(&deposits)
	if len(deposits) == 0 {
		c.JSON(404, gin.H{"error": "Portfolio not found or has no fixed deposits"})
		return
	}
	depositIDs := make([]uuid.UUID, 0, len(deposits))
	depositByID := map[uuid.UUID]models.FixedDeposit{}
	for _, fd := range deposits {
		depositIDs = append(depositIDs, fd.ID)
		depositByID[fd.ID] = fd
	}

	query := initializers.DB.Where("fixed_deposit_id IN ? AND status = ?", depositIDs, "CALCULATED")
	if len(body.FeeIDs) > 0 {
		feeUUIDs := make([]uuid.UUID, 0, len(body.FeeIDs))
		for _, id := range body.FeeIDs {
			parsed, err := uuid.Parse(id)
			if err != nil {
				c.JSON(400, gin.H{"error": fmt.Sprintf("Invalid fee ID: %s", id)})
				return
			}
			feeUUIDs = append(feeUUIDs, parsed)
		}
		query = query.Where("id IN ?", feeUUIDs)
	}
	var fees []models.FixedDepositCustodyFee
	query.Find(&fees)
	if len(fees) == 0 {
		c.JSON(200, gin.H{"message": "No outstanding custody fees match"})
		return
	}

	var paid []models.FixedDepositCustodyFee
	for _, fee := range fees {
		fd := depositByID[fee.FixedDepositID]
		if body.Currency != "" && fd.Currency != body.Currency {
			continue
		}

		entry, err := postJournalEntry(
			paymentDate,
			fmt.Sprintf("Custody fee payment for fixed deposit %s (%s)", fd.DepositNumber, fee.PeriodEnd.Format("2006-01")),
			"CUSTODY_FEE_PAYMENT",
			&fee.ID,
			&portfolioID,
			fd.Currency,
			[]journalLineInput{
				{AccountCode: accountCustodyFeePayable, Description: "Custody fee paid to bank", Debit: fee.TotalFee, Credit: decimal.Zero},
				{AccountCode: custodyCashAccountCode(fd.Currency), Description: "Custody fee paid from custody cash", Debit: decimal.Zero, Credit: fee.TotalFee},
			},
		)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to pay custody fee: " + err.Error()})
			return
		}

		initializers.DB.Model(&fee).Updates(map[string]any{"status": "PAID", "paid_journal_entry_id": entry.ID})
		paid = append(paid, fee)
	}

	if len(paid) == 0 {
		c.JSON(200, gin.H{"message": "No outstanding custody fees match that currency"})
		return
	}

	c.JSON(201, gin.H{
		"message": fmt.Sprintf("Paid %d custody fee(s)", len(paid)),
		"paid":    paid,
	})
}

// ClaimSIBKShareHandler pays SIBK's own management-fee share out of custody
// cash: Dr Fund Management Fee Payable (2320) / Cr custody cash, for
// whatever is actually still outstanding in the requested currency — never
// the figure typed on a form, which may already be stale by the time this
// is clicked.
// @Summary      Claim SIBK's management-fee share
// @Description  Settles SIBK's outstanding profit-share payable for a portfolio in one currency, posting Dr Fund Management Fee Payable / Cr custody cash
// @Tags         accruals
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        body  body      object{currency=string,date=string}  true  "Currency and date in DD-MM-YYYY format"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/portfolios/{id}/sibk-share/claim [post]
func ClaimSIBKShareHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio id"})
		return
	}

	var body struct {
		Currency string `json:"currency"`
		Date     string `json:"date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Currency == "" {
		c.JSON(400, gin.H{"error": "currency is required"})
		return
	}

	date := time.Now()
	if body.Date != "" {
		date, err = time.Parse("02-01-2006", body.Date)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid date, expected format DD-MM-YYYY"})
			return
		}
	}

	var portfolio models.Portfolio
	initializers.DB.First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	balances, err := netCreditBalanceByCurrency(portfolioID, accountMgmtFeePayableSIBK)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to compute SIBK share: " + err.Error()})
		return
	}
	var amount decimal.Decimal
	for _, balance := range balances {
		if balance.Currency == body.Currency {
			amount = balance.Balance
		}
	}
	if !amount.GreaterThan(decimal.Zero) {
		c.JSON(200, gin.H{"message": fmt.Sprintf("No outstanding SIBK share in %s", body.Currency)})
		return
	}

	entry, err := postJournalEntry(
		date,
		fmt.Sprintf("SIBK profit-share claimed for portfolio %s", portfolio.PortfolioCode),
		"SIBK_SHARE_CLAIM",
		nil,
		&portfolioID,
		body.Currency,
		[]journalLineInput{
			{AccountCode: accountMgmtFeePayableSIBK, Description: "SIBK profit-share claimed", Debit: amount, Credit: decimal.Zero},
			{AccountCode: custodyCashAccountCode(body.Currency), Description: "SIBK profit-share paid out of custody", Debit: decimal.Zero, Credit: amount},
		},
	)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to claim SIBK share: " + err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"message":       fmt.Sprintf("Claimed %s %s for SIBK", body.Currency, amount.StringFixed(2)),
		"amount":        amount,
		"currency":      body.Currency,
		"journal_entry": entry.ID,
	})
}

// PayoutClientShareHandler pays out whatever of the client's own profit
// share, across this portfolio's fixed deposits, hasn't been distributed
// yet: Dr Profit Distributions to Clients (3130) / Cr custody cash.
// @Summary      Pay out the client's profit share
// @Description  Settles the client's outstanding, undistributed profit share for a portfolio in one currency, posting Dr Profit Distributions to Clients / Cr custody cash
// @Tags         accruals
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        body  body      object{currency=string,date=string}  true  "Currency and date in DD-MM-YYYY format"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/portfolios/{id}/client-share/payout [post]
func PayoutClientShareHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio id"})
		return
	}

	var body struct {
		Currency string `json:"currency"`
		Date     string `json:"date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Currency == "" {
		c.JSON(400, gin.H{"error": "currency is required"})
		return
	}

	date := time.Now()
	if body.Date != "" {
		date, err = time.Parse("02-01-2006", body.Date)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid date, expected format DD-MM-YYYY"})
			return
		}
	}

	var portfolio models.Portfolio
	initializers.DB.First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	balances, err := outstandingClientShareByCurrency(portfolioID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to compute client share: " + err.Error()})
		return
	}
	var amount decimal.Decimal
	for _, balance := range balances {
		if balance.Currency == body.Currency {
			amount = balance.Balance
		}
	}
	if !amount.GreaterThan(decimal.Zero) {
		c.JSON(200, gin.H{"message": fmt.Sprintf("No undistributed client share in %s", body.Currency)})
		return
	}

	entry, err := postJournalEntry(
		date,
		fmt.Sprintf("Profit distribution to client for portfolio %s", portfolio.PortfolioCode),
		"CLIENT_DISTRIBUTION",
		nil,
		&portfolioID,
		body.Currency,
		[]journalLineInput{
			{AccountCode: accountClientDistributions, Description: "Profit distributed to client", Debit: amount, Credit: decimal.Zero},
			{AccountCode: custodyCashAccountCode(body.Currency), Description: "Client distribution paid out of custody", Debit: decimal.Zero, Credit: amount},
		},
	)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to pay out client share: " + err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"message":       fmt.Sprintf("Paid out %s %s to client", body.Currency, amount.StringFixed(2)),
		"amount":        amount,
		"currency":      body.Currency,
		"journal_entry": entry.ID,
	})
}

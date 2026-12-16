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
	"gorm.io/gorm"
)

// RunAccrualHandler catches a single fixed deposit's accrual up to a date —
// today by default (accrual_date), or an explicit end_date. Either way it
// projects the deposit's whole monthly schedule (see
// AccrueFixedDepositSchedule) and posts only the elapsed calendar months
// not yet recorded, each as its own dated row; nothing is posted for a
// month still in progress. start_date is accepted for backward
// compatibility but no longer changes anything — the schedule always
// starts the day after the deposit's own placement date.
// RunAccrualHandler runs profit accrual for a single fixed deposit.
// @Summary      Run accrual for a fixed deposit
// @Description  Catches a fixed deposit's accrual up to a date, posting one journal entry per elapsed calendar month not yet recorded
// @Tags         accruals
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Fixed Deposit ID"
// @Param        body  body      object{accrual_date=string,start_date=string,end_date=string}  false  "Dates in DD-MM-YYYY format"
// @Success      200   {object}  map[string]any
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/fixeddeposits/{id}/accrue [post]
func RunAccrualHandler(c *gin.Context) {
	fixedDepositID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid fixed deposit id"})
		return
	}

	var body struct {
		AccrualDate string `json:"accrual_date"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date"`
	}
	_ = c.ShouldBindJSON(&body)

	var fixedDeposit models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		First(&fixedDeposit, "id = ?", fixedDepositID)
	if fixedDeposit.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Fixed deposit not found"})
		return
	}

	if body.EndDate != "" && body.StartDate == "" {
		body.AccrualDate = body.EndDate
	}

	asOf := time.Now()
	if body.AccrualDate != "" {
		asOf, err = time.Parse("02-01-2006", body.AccrualDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid accrual_date (or end_date), expected format DD-MM-YYYY"})
			return
		}
	}

	accruals, err := AccrueFixedDepositSchedule(fixedDeposit, asOf)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to run accrual: " + err.Error()})
		return
	}

	if len(accruals) == 0 {
		c.JSON(200, gin.H{"message": "No accrual created: either this deposit's schedule has no elapsed month that isn't already recorded, or it hasn't started accruing yet"})
		return
	}

	c.JSON(201, gin.H{
		"message":  fmt.Sprintf("Accrual recorded for %d month(s)", len(accruals)),
		"accruals": accruals,
	})
}

// parseAccrualDateRange reads optional start_date/end_date query params
// (DD-MM-YYYY) and returns a GORM scope that restricts accruals to those
// whose period overlaps [start, end]. Either or both may be omitted, in
// which case that bound is left open.
func parseAccrualDateRange(c *gin.Context) func(*gorm.DB) *gorm.DB {
	startParam := c.Query("start_date")
	endParam := c.Query("end_date")

	return func(db *gorm.DB) *gorm.DB {
		if startParam != "" {
			if start, err := time.Parse("02-01-2006", startParam); err == nil {
				db = db.Where("period_end >= ?", start)
			}
		}
		if endParam != "" {
			if end, err := time.Parse("02-01-2006", endParam); err == nil {
				db = db.Where("period_start <= ?", end)
			}
		}
		return db
	}
}

func validateAccrualDateRange(c *gin.Context) error {
	if startParam := c.Query("start_date"); startParam != "" {
		if _, err := time.Parse("02-01-2006", startParam); err != nil {
			return fmt.Errorf("invalid start_date, expected format DD-MM-YYYY")
		}
	}
	if endParam := c.Query("end_date"); endParam != "" {
		if _, err := time.Parse("02-01-2006", endParam); err != nil {
			return fmt.Errorf("invalid end_date, expected format DD-MM-YYYY")
		}
	}
	return nil
}

// GetFixedDepositAccrualsHandler lists every accrual recorded for a single fixed deposit.
// @Summary      List accruals for a fixed deposit
// @Description  Returns every accrual recorded for a single fixed deposit, most recent first, optionally restricted to a date range
// @Tags         accruals
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id          path   string  true   "Fixed Deposit ID"
// @Param        start_date  query  string  false  "Start date, DD-MM-YYYY (accruals whose period ends on or after this date)"
// @Param        end_date    query  string  false  "End date, DD-MM-YYYY (accruals whose period starts on or before this date)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/fixeddeposits/{id}/accruals [get]
func GetFixedDepositAccrualsHandler(c *gin.Context) {
	fixedDepositID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid fixed deposit id"})
		return
	}

	var fixedDeposit models.FixedDeposit
	initializers.DB.First(&fixedDeposit, "id = ?", fixedDepositID)
	if fixedDeposit.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Fixed deposit not found"})
		return
	}

	if err := validateAccrualDateRange(c); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	dateScope := parseAccrualDateRange(c)

	var accruals []models.FixedDepositAccrual
	initializers.DB.Scopes(dateScope).Where("fixed_deposit_id = ?", fixedDepositID).Order("period_end desc").Find(&accruals)

	c.JSON(200, gin.H{"accruals": accruals})
}

// GetAllAccrualsHandler lists every accrual recorded across all fixed deposits.
// @Summary      List all accruals
// @Description  Returns every accrual recorded across all fixed deposits, most recent first, optionally restricted to a date range
// @Tags         accruals
// @Produce      json
// @Security     ApiKeyAuth
// @Param        start_date  query  string  false  "Start date, DD-MM-YYYY (accruals whose period ends on or after this date)"
// @Param        end_date    query  string  false  "End date, DD-MM-YYYY (accruals whose period starts on or before this date)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Router       /api/accruals [get]
func GetAllAccrualsHandler(c *gin.Context) {
	if err := validateAccrualDateRange(c); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	dateScope := parseAccrualDateRange(c)

	var accruals []models.FixedDepositAccrual
	initializers.DB.Scopes(dateScope).Preload("FixedDeposit.Portfolio").Preload("FixedDeposit.Bank").
		Order("period_end desc").Find(&accruals)

	c.JSON(200, gin.H{"accruals": accruals})
}

// RunAccrualsForAllHandler runs one day's accrual across every fixed deposit
// that hasn't matured, closed, or been cancelled.
// RunAccrualsForAllHandler runs one day's profit accrual across every active fixed deposit.
// @Summary      Run accrual for all fixed deposits
// @Description  Catches every fixed deposit that hasn't matured, closed, or been cancelled up to a date, posting one journal entry per elapsed calendar month not yet recorded
// @Tags         accruals
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{accrual_date=string}  false  "Date in DD-MM-YYYY format"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Router       /api/accruals/run [post]
func RunAccrualsForAllHandler(c *gin.Context) {
	var body struct {
		AccrualDate string `json:"accrual_date"`
	}
	_ = c.ShouldBindJSON(&body)

	asOf := time.Now()
	var err error
	if body.AccrualDate != "" {
		asOf, err = time.Parse("02-01-2006", body.AccrualDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid accrual_date, expected format DD-MM-YYYY"})
			return
		}
	}

	var fixedDeposits []models.FixedDeposit
	initializers.DB.Preload("Bank").Where("status NOT IN ?", []string{"MATURED", "CLOSED", "CANCELLED"}).Find(&fixedDeposits)

	created := 0
	skippedCount := 0
	var failures []string

	for _, fd := range fixedDeposits {
		accruals, err := AccrueFixedDepositSchedule(fd, asOf)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %s", fd.DepositNumber, err.Error()))
			continue
		}
		if len(accruals) == 0 {
			skippedCount++
			continue
		}
		created += len(accruals)
	}

	c.JSON(200, gin.H{
		"message":  "Accrual run complete",
		"created":  created,
		"skipped":  skippedCount,
		"failures": failures,
	})
}

// payoutAccruals sums every not-yet-paid ("CALCULATED") accrual for a fixed
// deposit into a single profit transaction dated receivedDate, marks those
// accruals "POSTED", and posts a journal entry recording the cash receipt
// split between the client's and SIBK's profit share.
func payoutAccruals(fd models.FixedDeposit, receivedDate time.Time) (*models.FixedDepositTransaction, error) {
	var unpaidAccruals []models.FixedDepositAccrual
	initializers.DB.Where("fixed_deposit_id = ? AND status = ?", fd.ID, "CALCULATED").Find(&unpaidAccruals)
	return payoutSpecificAccruals(fd, unpaidAccruals, receivedDate)
}

// payoutSpecificAccruals sums a specific set of unpaid accruals for a fixed
// deposit into a single profit transaction dated receivedDate, marks those
// accruals "POSTED", and posts a journal entry. Used by both the full-payout
// and per-month-payout flows.
func payoutSpecificAccruals(fd models.FixedDeposit, accruals []models.FixedDepositAccrual, receivedDate time.Time) (*models.FixedDepositTransaction, error) {
	unpaidAccruals := accruals

	if len(unpaidAccruals) == 0 {
		return nil, nil
	}

	payoutAmount := decimal.Zero
	accrualIDs := make([]uuid.UUID, 0, len(unpaidAccruals))
	for _, accrual := range unpaidAccruals {
		payoutAmount = payoutAmount.Add(accrual.AccruedProfit)
		accrualIDs = append(accrualIDs, accrual.ID)
	}

	transaction := models.FixedDepositTransaction{
		FixedDepositID:  fd.ID,
		TransactionRef:  fmt.Sprintf("PROFIT-%s-%s", fd.DepositNumber, time.Now().Format("20060102150405")),
		TransactionType: helpers.TransactionProfit,
		TransactionDate: receivedDate,
		ValueDate:       receivedDate,
		Amount:          payoutAmount,
		Currency:        fd.Currency,
		Description:     fmt.Sprintf("Profit received on %s", receivedDate.Format("2006-01-02")),
		FixedDeposit:    fd,
	}

	if err := initializers.DB.Create(&transaction).Error; err != nil {
		return nil, err
	}

	if err := initializers.DB.Model(&models.FixedDepositAccrual{}).
		Where("id IN ?", accrualIDs).
		Updates(map[string]any{"status": "POSTED", "payout_transaction_id": transaction.ID}).Error; err != nil {
		return nil, err
	}

	sibkShare := payoutAmount.Mul(fd.SIBKSharePercentage).Div(decimal.NewFromInt(100))

	lines := []journalLineInput{
		{AccountCode: custodyCashAccountCode(fd.Currency), Description: "Profit received into custody", Debit: payoutAmount, Credit: decimal.Zero},
		{AccountCode: accountAccruedIncome, Description: "Clear accrued profit receivable", Debit: decimal.Zero, Credit: payoutAmount},
	}
	if sibkShare.GreaterThan(decimal.Zero) {
		lines = append(lines,
			journalLineInput{AccountCode: accountMgmtFeeExpense, Description: "SIBK profit share expensed", Debit: sibkShare, Credit: decimal.Zero},
			journalLineInput{AccountCode: accountMgmtFeePayableSIBK, Description: "SIBK profit share payable", Debit: decimal.Zero, Credit: sibkShare},
		)
	}

	entry, err := postJournalEntry(
		receivedDate,
		fmt.Sprintf("Profit received for fixed deposit %s", fd.DepositNumber),
		"FIXED_DEPOSIT",
		&transaction.ID,
		&fd.PortfolioID,
		fd.Currency,
		lines,
	)
	if err != nil {
		return nil, fmt.Errorf("payout recorded but failed to post journal entry: %w", err)
	}

	transaction.JournalEntryID = &entry.ID
	initializers.DB.Model(&transaction).Update("journal_entry_id", entry.ID)

	return &transaction, nil
}

// RunPayoutHandler pays out all accrued-but-unpaid profit for a single fixed
// deposit. Intended to be called once a month (e.g. by a monthly scheduler).
// RunPayoutHandler pays out all accrued-but-unpaid profit for a single fixed deposit.
// @Summary      Run payout for a fixed deposit
// @Description  Pays out every unpaid accrued profit for one fixed deposit as of today, posting the receipt journal entry
// @Tags         accruals
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Fixed Deposit ID"
// @Success      200  {object}  map[string]any
// @Success      201  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /api/fixeddeposits/{id}/payout [post]
func RunPayoutHandler(c *gin.Context) {
	fixedDepositID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid fixed deposit id"})
		return
	}

	var fixedDeposit models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		First(&fixedDeposit, "id = ?", fixedDepositID)
	if fixedDeposit.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Fixed deposit not found"})
		return
	}

	transaction, err := payoutAccruals(fixedDeposit, time.Now())
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to run payout: " + err.Error()})
		return
	}
	if transaction == nil {
		c.JSON(200, gin.H{"message": "No unpaid accrued profit to pay out"})
		return
	}

	c.JSON(201, gin.H{
		"message":     "Payout processed successfully",
		"transaction": transaction,
	})
}

// ReceiveMonthlyProfitHandler receives profit for specific months — pass one or
// more accrual IDs (the months you want to receive profit for) and they're paid
// out as one transaction dated received_date, each marked POSTED. The months must
// all be CALCULATED (unpaid) and belong to the same fixed deposit.
// @Summary      Receive profit for specific months
// @Description  Pays out profit for one or more specific accrual months (by ID), posting one transaction and journal entry for all of them together
// @Tags         accruals
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Fixed Deposit ID"
// @Param        body  body      object{accrual_ids=[]string,received_date=string}  true  "Accrual IDs (UUIDs) and optional date in DD-MM-YYYY format"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/fixeddeposits/{id}/profit/receive-monthly [post]
func ReceiveMonthlyProfitHandler(c *gin.Context) {
	fixedDepositID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid fixed deposit id"})
		return
	}

	var body struct {
		AccrualIDs  []string `json:"accrual_ids"`
		ReceivedDate string   `json:"received_date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Missing or invalid request body"})
		return
	}

	if len(body.AccrualIDs) == 0 {
		c.JSON(400, gin.H{"error": "At least one accrual_id is required"})
		return
	}

	receivedDate := time.Now()
	if body.ReceivedDate != "" {
		receivedDate, err = time.Parse("02-01-2006", body.ReceivedDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid received_date, expected format DD-MM-YYYY"})
			return
		}
	}

	var fixedDeposit models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		First(&fixedDeposit, "id = ?", fixedDepositID)
	if fixedDeposit.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Fixed deposit not found"})
		return
	}

	accrualUUIDs := make([]uuid.UUID, 0, len(body.AccrualIDs))
	for _, id := range body.AccrualIDs {
		parsed, err := uuid.Parse(id)
		if err != nil {
			c.JSON(400, gin.H{"error": fmt.Sprintf("Invalid accrual ID: %s", id)})
			return
		}
		accrualUUIDs = append(accrualUUIDs, parsed)
	}

	var selectedAccruals []models.FixedDepositAccrual
	initializers.DB.Where("id IN ? AND fixed_deposit_id = ? AND status = ?", accrualUUIDs, fixedDepositID, "CALCULATED").
		Find(&selectedAccruals)

	if len(selectedAccruals) == 0 {
		c.JSON(400, gin.H{"error": "No unpaid accruals found with the given IDs for this deposit"})
		return
	}

	if len(selectedAccruals) != len(body.AccrualIDs) {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Found %d accruals, but you requested %d — check IDs and that all are CALCULATED (unpaid)", len(selectedAccruals), len(body.AccrualIDs))})
		return
	}

	transaction, err := payoutSpecificAccruals(fixedDeposit, selectedAccruals, receivedDate)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to record profit receipt: " + err.Error()})
		return
	}
	if transaction == nil {
		c.JSON(200, gin.H{"message": "No profit to receive"})
		return
	}

	c.JSON(201, gin.H{
		"message":     fmt.Sprintf("Profit receipt recorded for %d month(s)", len(selectedAccruals)),
		"transaction": transaction,
	})
}

// ReceiveProfitHandler records that accrued profit on a fixed deposit has
// actually been received, on a specific date. It pays out every unpaid
// ("CALCULATED") accrual as a single profit transaction dated received_date,
// and posts the corresponding journal entry splitting the receipt between
// the client's and SIBK's profit share.
// @Summary      Receive all profit on a fixed deposit
// @Description  Records that all accrued profit was received on a specific date, paying out every unpaid accrual and posting the client/SIBK split journal entry
// @Tags         accruals
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Fixed Deposit ID"
// @Param        body  body      object{received_date=string}  false  "Date in DD-MM-YYYY format, defaults to today"
// @Success      200   {object}  map[string]any
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/fixeddeposits/{id}/profit/receive [post]
func ReceiveProfitHandler(c *gin.Context) {
	fixedDepositID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid fixed deposit id"})
		return
	}

	var body struct {
		ReceivedDate string `json:"received_date"`
	}
	_ = c.ShouldBindJSON(&body)

	receivedDate := time.Now()
	if body.ReceivedDate != "" {
		receivedDate, err = time.Parse("02-01-2006", body.ReceivedDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid received_date, expected format DD-MM-YYYY"})
			return
		}
	}

	var fixedDeposit models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		First(&fixedDeposit, "id = ?", fixedDepositID)
	if fixedDeposit.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Fixed deposit not found"})
		return
	}

	transaction, err := payoutAccruals(fixedDeposit, receivedDate)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to record profit receipt: " + err.Error()})
		return
	}
	if transaction == nil {
		c.JSON(200, gin.H{"message": "No unpaid accrued profit to receive"})
		return
	}

	c.JSON(201, gin.H{
		"message":     "Profit receipt recorded successfully",
		"transaction": transaction,
	})
}

// RunPayoutsForAllHandler pays out accrued-but-unpaid profit across every
// fixed deposit that hasn't matured, closed, or been cancelled.
// RunPayoutsForAllHandler pays out accrued-but-unpaid profit across every active fixed deposit.
// @Summary      Run payout for all fixed deposits
// @Description  Pays out every unpaid accrued profit across all active fixed deposits as of today
// @Tags         accruals
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/payouts/run [post]
func RunPayoutsForAllHandler(c *gin.Context) {
	var fixedDeposits []models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		Where("status NOT IN ?", []string{"MATURED", "CLOSED", "CANCELLED"}).Find(&fixedDeposits)

	processed := 0
	var transactions []models.FixedDepositTransaction
	var failures []string

	for _, fd := range fixedDeposits {
		transaction, err := payoutAccruals(fd, time.Now())
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %s", fd.DepositNumber, err.Error()))
			continue
		}
		if transaction == nil {
			continue
		}
		transactions = append(transactions, *transaction)
		processed++
	}

	c.JSON(200, gin.H{
		"message":      "Payout run complete",
		"processed":    processed,
		"transactions": transactions,
		"failures":     failures,
	})
}

// Custody fee payment now lives in handlers/payables.go — PayCustodyFeesHandler
// there settles real outstanding FixedDepositCustodyFee rows rather than
// accepting an arbitrary typed amount.

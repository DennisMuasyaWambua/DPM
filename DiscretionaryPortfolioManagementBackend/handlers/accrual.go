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

// accrueRange computes and stores accrual for a fixed deposit over
// [start, end] (inclusive) as a single row: day_count covers every day in
// the range, accrued_profit is the sum for the whole period. A single-day
// call (start == end) produces the same one-row-per-day shape as before.
// skipped=true means no accrual was created because the (clipped) range is
// empty, or it overlaps a period that's already been accrued (idempotent).
func accrueRange(fd models.FixedDeposit, start, end time.Time) (accrual *models.FixedDepositAccrual, skipped bool, err error) {
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)

	// Interest starts accruing once a full day has elapsed since placement,
	// so the placement date itself is never part of an accrual period
	// (matches the day-count convention used for expected_profit at creation).
	earliestEligible := fd.PlacementDate.AddDate(0, 0, 1)
	if start.Before(earliestEligible) {
		start = earliestEligible
	}
	if end.After(fd.MaturityDate) {
		end = fd.MaturityDate
	}
	if end.Before(start) {
		return nil, true, nil
	}

	var overlapping models.FixedDepositAccrual
	initializers.DB.Where("fixed_deposit_id = ? AND period_start <= ? AND period_end >= ?", fd.ID, end, start).
		First(&overlapping)
	if overlapping.ID != uuid.Nil {
		return nil, true, nil
	}

	var lastAccrual models.FixedDepositAccrual
	cumulativeProfit := decimal.Zero
	initializers.DB.Where("fixed_deposit_id = ?", fd.ID).Order("period_end desc").First(&lastAccrual)
	if lastAccrual.ID != uuid.Nil {
		cumulativeProfit = lastAccrual.CumulativeProfit
	}

	dayCount := int(end.Sub(start).Hours()/24) + 1
	divisor := helpers.DayCountDivisor(fd.ProfitBasis)
	accruedProfit := fd.PrincipalAmount.Mul(fd.ProfitRate).Mul(decimal.NewFromInt(int64(dayCount))).Div(divisor)
	cumulativeProfit = cumulativeProfit.Add(accruedProfit)

	newAccrual := models.FixedDepositAccrual{
		FixedDepositID:   fd.ID,
		AccrualDate:      end,
		PeriodStart:      start,
		PeriodEnd:        end,
		OpeningPrincipal: fd.PrincipalAmount,
		AnnualRate:       fd.ProfitRate,
		DayCount:         dayCount,
		DayCountBasis:    fd.ProfitBasis,
		AccruedProfit:    accruedProfit,
		CumulativeProfit: cumulativeProfit,
		Status:           "CALCULATED",
		FixedDeposit:     fd,
	}

	if err := initializers.DB.Create(&newAccrual).Error; err != nil {
		return nil, false, err
	}

	entry, err := postJournalEntry(
		end,
		fmt.Sprintf("Profit accrual for fixed deposit %s (%s to %s)", fd.DepositNumber, start.Format("2006-01-02"), end.Format("2006-01-02")),
		"ACCRUAL",
		&newAccrual.ID,
		&fd.PortfolioID,
		fd.Currency,
		[]journalLineInput{
			{AccountCode: accountAccruedIncome, Description: "Accrued profit receivable", Debit: accruedProfit, Credit: decimal.Zero},
			{AccountCode: accountFixedDepositIncome, Description: "Gross profit income accrued", Debit: decimal.Zero, Credit: accruedProfit},
		},
	)
	if err != nil {
		return nil, false, fmt.Errorf("accrual recorded but failed to post journal entry: %w", err)
	}

	newAccrual.JournalEntryID = &entry.ID
	initializers.DB.Model(&newAccrual).Update("journal_entry_id", entry.ID)

	return &newAccrual, false, nil
}

// accrueMonthly splits [start, end] into calendar-month chunks and calls
// accrueRange once per chunk, so a backfill never produces a single accrual
// row spanning more than one calendar month — accruals are posted monthly,
// not as one lump sum for the whole range. accrueRange still clips each
// chunk to the deposit's own eligible window and skips any chunk that's
// empty or already accrued, so this is safe to call repeatedly.
func accrueMonthly(fd models.FixedDeposit, start, end time.Time) ([]*models.FixedDepositAccrual, error) {
	var accruals []*models.FixedDepositAccrual
	cursor := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)

	for !cursor.After(end) {
		monthEnd := time.Date(cursor.Year(), cursor.Month()+1, 0, 0, 0, 0, 0, time.UTC)
		chunkEnd := monthEnd
		if chunkEnd.After(end) {
			chunkEnd = end
		}

		accrual, skipped, err := accrueRange(fd, cursor, chunkEnd)
		if err != nil {
			return accruals, err
		}
		if !skipped {
			accruals = append(accruals, accrual)
		}

		cursor = chunkEnd.AddDate(0, 0, 1)
	}

	return accruals, nil
}

// RunAccrualHandler runs accrual for a single fixed deposit. By default it
// accrues one day (accrual_date, or today if omitted), producing one row.
// Passing start_date and end_date instead backfills the whole range,
// split into one row per calendar month (accruals are posted monthly, not
// as a single lump sum for the whole range).
// RunAccrualHandler runs profit accrual for a single fixed deposit.
// @Summary      Run accrual for a fixed deposit
// @Description  Accrues one day of profit (or backfills a date range), posting a journal entry for each accrual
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

	if body.StartDate != "" || body.EndDate != "" {
		if body.StartDate == "" || body.EndDate == "" {
			c.JSON(400, gin.H{"error": "Both start_date and end_date are required for a backfill"})
			return
		}

		startDate, err := time.Parse("02-01-2006", body.StartDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid start_date, expected format DD-MM-YYYY"})
			return
		}

		endDate, err := time.Parse("02-01-2006", body.EndDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid end_date, expected format DD-MM-YYYY"})
			return
		}

		if endDate.Before(startDate) {
			c.JSON(400, gin.H{"error": "end_date must not be before start_date"})
			return
		}

		accruals, err := accrueMonthly(fixedDeposit, startDate, endDate)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to run accrual: " + err.Error()})
			return
		}
		if len(accruals) == 0 {
			c.JSON(200, gin.H{"message": "No accrual created: range is outside the deposit term or overlaps an already-accrued period"})
			return
		}

		c.JSON(201, gin.H{
			"message":  fmt.Sprintf("Backfill accrual recorded successfully across %d month(s)", len(accruals)),
			"accruals": accruals,
		})
		return
	}

	accrualDate := time.Now()
	if body.AccrualDate != "" {
		accrualDate, err = time.Parse("02-01-2006", body.AccrualDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid accrual_date, expected format DD-MM-YYYY"})
			return
		}
	}

	accrual, skipped, err := accrueRange(fixedDeposit, accrualDate, accrualDate)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to run accrual: " + err.Error()})
		return
	}
	if skipped {
		c.JSON(200, gin.H{"message": "No accrual created: outside deposit term or already accrued for this date"})
		return
	}

	c.JSON(201, gin.H{
		"message": "Accrual recorded successfully",
		"accrual": accrual,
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
// @Description  Accrues one day of profit for every fixed deposit that hasn't matured, closed, or been cancelled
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

	accrualDate := time.Now()
	var err error
	if body.AccrualDate != "" {
		accrualDate, err = time.Parse("02-01-2006", body.AccrualDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid accrual_date, expected format DD-MM-YYYY"})
			return
		}
	}

	var fixedDeposits []models.FixedDeposit
	initializers.DB.Where("status NOT IN ?", []string{"MATURED", "CLOSED", "CANCELLED"}).Find(&fixedDeposits)

	created := 0
	skippedCount := 0
	var failures []string

	for _, fd := range fixedDeposits {
		_, skipped, err := accrueRange(fd, accrualDate, accrualDate)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %s", fd.DepositNumber, err.Error()))
			continue
		}
		if skipped {
			skippedCount++
			continue
		}
		created++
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

// ReceiveProfitHandler records that accrued profit on a fixed deposit has
// actually been received, on a specific date. It pays out every unpaid
// ("CALCULATED") accrual as a single profit transaction dated received_date,
// and posts the corresponding journal entry splitting the receipt between
// the client's and SIBK's profit share.
// @Summary      Receive profit on a fixed deposit
// @Description  Records that accrued profit was received on a specific date, paying out every unpaid accrual and posting the client/SIBK split journal entry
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

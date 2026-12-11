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

	return &newAccrual, false, nil
}

// RunAccrualHandler runs accrual for a single fixed deposit. By default it
// accrues one day (accrual_date, or today if omitted), producing one row.
// Passing start_date and end_date instead backfills the whole range
// (inclusive) as a single row, with day_count and accrued_profit covering
// every day in the period.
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

		accrual, skipped, err := accrueRange(fixedDeposit, startDate, endDate)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to run accrual: " + err.Error()})
			return
		}
		if skipped {
			c.JSON(200, gin.H{"message": "No accrual created: range is outside the deposit term or overlaps an already-accrued period"})
			return
		}

		c.JSON(201, gin.H{
			"message": "Backfill accrual recorded successfully",
			"accrual": accrual,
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

// RunAccrualsForAllHandler runs one day's accrual across every fixed deposit
// that hasn't matured, closed, or been cancelled.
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
// deposit into a single profit transaction, then marks those accruals "POSTED".
func payoutAccruals(fd models.FixedDeposit) (*models.FixedDepositTransaction, error) {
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
		TransactionDate: time.Now(),
		ValueDate:       time.Now(),
		Amount:          payoutAmount,
		Currency:        fd.Currency,
		Description:     "Monthly profit payout",
		FixedDeposit:    fd,
	}

	if err := initializers.DB.Create(&transaction).Error; err != nil {
		return nil, err
	}

	if err := initializers.DB.Model(&models.FixedDepositAccrual{}).
		Where("id IN ?", accrualIDs).
		Update("status", "POSTED").Error; err != nil {
		return nil, err
	}

	return &transaction, nil
}

// RunPayoutHandler pays out all accrued-but-unpaid profit for a single fixed
// deposit. Intended to be called once a month (e.g. by a monthly scheduler).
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

	transaction, err := payoutAccruals(fixedDeposit)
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

// RunPayoutsForAllHandler pays out accrued-but-unpaid profit across every
// fixed deposit that hasn't matured, closed, or been cancelled.
func RunPayoutsForAllHandler(c *gin.Context) {
	var fixedDeposits []models.FixedDeposit
	initializers.DB.Preload("Portfolio.Client").Preload("Portfolio.CustodianBank").Preload("Bank").
		Where("status NOT IN ?", []string{"MATURED", "CLOSED", "CANCELLED"}).Find(&fixedDeposits)

	processed := 0
	var transactions []models.FixedDepositTransaction
	var failures []string

	for _, fd := range fixedDeposits {
		transaction, err := payoutAccruals(fd)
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

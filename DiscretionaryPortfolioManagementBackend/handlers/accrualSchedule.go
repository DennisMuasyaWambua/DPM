package handlers

import (
	"errors"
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

// A fixed deposit's accrual schedule is a pure projection of its own terms —
// principal, rate, placement date, maturity — recomputed fresh every time
// rather than read back from whatever has or hasn't been posted. Posting
// (AccrueFixedDepositSchedule) then compares that projection against what
// the ledger already carries and books only the elapsed months it's still
// missing, each as its own dated row. This replaces the old
// accrueRange/accrueMonthly pair, whose idempotency check (does this
// candidate date range overlap an existing accrual row?) blocked re-running
// a deposit the moment any row — monthly or a pre-existing lump sum —
// already covered part of its term. Comparing cumulative amounts instead
// means a deposit that already carries an old lump-sum row is recognised as
// already caught up and left alone, rather than blocked piecemeal or
// double-posted.

// AccrualScheduleMonth is one calendar month of a fixed deposit's projected
// accrual schedule.
type AccrualScheduleMonth struct {
	Period           string          `json:"period"` // "2026-01"
	Label            string          `json:"label"`   // "Jan 2026"
	PeriodStart      time.Time       `json:"period_start"`
	PeriodEnd        time.Time       `json:"period_end"`
	DayCount         int             `json:"day_count"`
	OpeningPrincipal decimal.Decimal `json:"opening_principal"`
	AnnualRate       decimal.Decimal `json:"annual_rate"`
	// AccruedProfit is this month's own gross profit, not a running total.
	AccruedProfit decimal.Decimal `json:"accrued_profit"`
	// CumulativeProfit is the running total through this month's end.
	CumulativeProfit decimal.Decimal `json:"cumulative_profit"`
	// Elapsed is true once this month has fully run as of the schedule's
	// as-of date — what has actually been earned, as against what the
	// schedule only projects for a month still in progress or still ahead.
	Elapsed bool `json:"elapsed"`

	// Custody fee billed for this same month, worked out under the
	// deposit's own bank's billing formula (see Bank.CustodyFeeBasis) — a
	// separate liability from the profit above, billed and settled on its
	// own schedule. Zero for a bank with no fee configured.
	CustodyFeeBasis         string          `json:"custody_fee_basis,omitempty"`
	CustodyFeeRatePct       decimal.Decimal `json:"custody_fee_rate_pct"`
	CustodyFeeExciseDutyPct decimal.Decimal `json:"custody_fee_excise_duty_pct"`
	CustodyFeeVATPct        decimal.Decimal `json:"custody_fee_vat_pct"`
	CustodyFeeBase          decimal.Decimal `json:"custody_fee_base"`
	CustodyFeeExciseDuty    decimal.Decimal `json:"custody_fee_excise_duty"`
	CustodyFeeVAT           decimal.Decimal `json:"custody_fee_vat"`
	CustodyFeeTotal         decimal.Decimal `json:"custody_fee_total"`
}

// custodyFeeForMonth works out one month's custody fee under a bank's own
// billing formula: a base fee (a twelfth of an annual rate on the
// principal, or a straight percentage of the month's own gross profit),
// then excise duty on that base, then VAT on the base-plus-excise — the
// same three-step gross-up Absa's own invoice totals in, with BOA's
// (rate-only, no gross-up) just the degenerate case of excise and VAT both
// zero. See Bank.CustodyFeeBasis for the formula itself.
func custodyFeeForMonth(bank models.Bank, principal, monthGrossProfit decimal.Decimal) (base, excise, vat, total decimal.Decimal) {
	if bank.CustodyFeeRatePct.IsZero() {
		return decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
	}

	rate := bank.CustodyFeeRatePct.Div(decimal.NewFromInt(100))
	if bank.CustodyFeeBasis == models.CustodyFeeBasisProfit {
		base = monthGrossProfit.Mul(rate)
	} else {
		base = principal.Mul(rate).Div(decimal.NewFromInt(12))
	}

	excise = base.Mul(bank.CustodyFeeExciseDutyPct).Div(decimal.NewFromInt(100))
	vat = base.Add(excise).Mul(bank.CustodyFeeVATPct).Div(decimal.NewFromInt(100))
	total = base.Add(excise).Add(vat)
	return base, excise, vat, total
}

// BuildFixedDepositAccrualSchedule projects a fixed deposit's whole accrual
// schedule, one row per calendar month from the day after placement
// (interest starts accruing once a full day has elapsed, matching the
// day-count convention used for expected_profit at creation) through
// maturity. It is a pure function of the deposit's own terms — nothing is
// read from or written to the database, and calling it twice for the same
// deposit and as-of date always produces the same schedule.
func BuildFixedDepositAccrualSchedule(fd models.FixedDeposit, asOf time.Time) []AccrualScheduleMonth {
	start := time.Date(fd.PlacementDate.Year(), fd.PlacementDate.Month(), fd.PlacementDate.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	end := time.Date(fd.MaturityDate.Year(), fd.MaturityDate.Month(), fd.MaturityDate.Day(), 0, 0, 0, 0, time.UTC)
	if !end.After(start.AddDate(0, 0, -1)) {
		return nil
	}
	asOf = time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)

	divisor := helpers.DayCountDivisor(fd.ProfitBasis)
	months := make([]AccrualScheduleMonth, 0, 12)
	cumulative := decimal.Zero
	cursor := start

	for !cursor.After(end) {
		monthEnd := time.Date(cursor.Year(), cursor.Month()+1, 0, 0, 0, 0, 0, time.UTC)
		chunkEnd := monthEnd
		if chunkEnd.After(end) {
			chunkEnd = end
		}

		dayCount := int(chunkEnd.Sub(cursor).Hours()/24) + 1
		gross := fd.PrincipalAmount.Mul(fd.ProfitRate).Mul(decimal.NewFromInt(int64(dayCount))).Div(divisor)
		cumulative = cumulative.Add(gross)

		custodyBase, custodyExcise, custodyVAT, custodyTotal := custodyFeeForMonth(fd.Bank, fd.PrincipalAmount, gross)

		months = append(months, AccrualScheduleMonth{
			Period:           chunkEnd.Format("2006-01"),
			Label:            chunkEnd.Format("Jan 2006"),
			PeriodStart:      cursor,
			PeriodEnd:        chunkEnd,
			DayCount:         dayCount,
			OpeningPrincipal: fd.PrincipalAmount,
			AnnualRate:       fd.ProfitRate,
			AccruedProfit:    gross,
			CumulativeProfit: cumulative,
			Elapsed:          !chunkEnd.After(asOf),

			CustodyFeeBasis:         fd.Bank.CustodyFeeBasis,
			CustodyFeeRatePct:       fd.Bank.CustodyFeeRatePct,
			CustodyFeeExciseDutyPct: fd.Bank.CustodyFeeExciseDutyPct,
			CustodyFeeVATPct:        fd.Bank.CustodyFeeVATPct,
			CustodyFeeBase:          custodyBase,
			CustodyFeeExciseDuty:    custodyExcise,
			CustodyFeeVAT:           custodyVAT,
			CustodyFeeTotal:         custodyTotal,
		})

		cursor = chunkEnd.AddDate(0, 0, 1)
	}

	return months
}

// accrualPostingTolerance absorbs decimal rounding noise when comparing a
// schedule's cumulative figure against what has already been posted — not a
// real gap, just rounding, so it's never mistaken for a sliver of unposted
// profit.
var accrualPostingTolerance = decimal.NewFromFloat(0.005)

// AccrueFixedDepositSchedule catches a fixed deposit's posted accrual up to
// asOf: it projects the whole schedule, compares it against the cumulative
// amount already recorded (the last posted accrual row's CumulativeProfit,
// zero if there is none), and posts exactly the elapsed months not yet
// covered — each as its own dated row and journal entry, never merged into
// a lump sum. A deposit whose existing history already accounts for
// everything the schedule projects through asOf (whether that history is
// itself monthly, or one old lump-sum row from before this existed) is left
// untouched.
func AccrueFixedDepositSchedule(fd models.FixedDeposit, asOf time.Time) ([]*models.FixedDepositAccrual, error) {
	schedule := BuildFixedDepositAccrualSchedule(fd, asOf)
	if len(schedule) == 0 {
		return nil, nil
	}

	var last models.FixedDepositAccrual
	initializers.DB.Where("fixed_deposit_id = ?", fd.ID).Order("period_end desc").First(&last)
	alreadyRecorded := decimal.Zero
	if last.ID != uuid.Nil {
		alreadyRecorded = last.CumulativeProfit
	}

	var created []*models.FixedDepositAccrual
	for _, month := range schedule {
		if !month.Elapsed {
			break
		}
		if month.CumulativeProfit.Sub(alreadyRecorded).LessThanOrEqual(accrualPostingTolerance) {
			continue
		}

		amount := month.AccruedProfit
		monthOpeningCumulative := month.CumulativeProfit.Sub(month.AccruedProfit)
		if alreadyRecorded.GreaterThan(monthOpeningCumulative) {
			// alreadyRecorded lands inside this month's own span (can only
			// happen once, on the first month a catch-up run finds owed) —
			// post only what that month has left to give, not its full gross.
			amount = month.CumulativeProfit.Sub(alreadyRecorded)
		}

		newCumulative := alreadyRecorded.Add(amount)
		accrual, err := postAccrualMonth(fd, month, amount, newCumulative)
		if err != nil {
			if isDuplicateKeyError(err) {
				// Another request billed this exact month between our
				// existence check and this insert — the database's own
				// unique constraint caught the race, so there's nothing
				// left to do for this month.
				alreadyRecorded = newCumulative
				continue
			}
			return created, err
		}
		created = append(created, accrual)
		alreadyRecorded = newCumulative
	}

	if _, err := billCustodyFees(fd, schedule); err != nil {
		return created, fmt.Errorf("profit accrued but custody fee billing failed: %w", err)
	}

	return created, nil
}

// billCustodyFees bills whatever elapsed months in the schedule don't
// already have a custody fee row — idempotent by period end, since custody
// fee billing is independent per month (unlike profit, a month's fee is
// never sliced or merged across a catch-up run: either it's billed or it
// isn't). A bank with no fee configured bills nothing.
func billCustodyFees(fd models.FixedDeposit, schedule []AccrualScheduleMonth) ([]*models.FixedDepositCustodyFee, error) {
	var created []*models.FixedDepositCustodyFee
	for _, month := range schedule {
		if !month.Elapsed || !month.CustodyFeeTotal.GreaterThan(decimal.Zero) {
			continue
		}

		var existing models.FixedDepositCustodyFee
		initializers.DB.Where("fixed_deposit_id = ? AND period_end = ?", fd.ID, month.PeriodEnd).First(&existing)
		if existing.ID != uuid.Nil {
			continue
		}

		fee, err := postCustodyFeeMonth(fd, month)
		if err != nil {
			if isDuplicateKeyError(err) {
				// Another request billed this exact month between our
				// existence check and this insert — the database's own
				// unique constraint caught the race, so there's nothing
				// left to do for this month.
				continue
			}
			return created, err
		}
		created = append(created, fee)
	}
	return created, nil
}

// isDuplicateKeyError reports whether err is a unique-constraint violation
// — "someone already billed/accrued this exact period" — as opposed to a
// real failure. Requires TranslateError: true on the gorm.Open config (see
// initializers.ConnectToDatabase) so the driver's raw error is normalised
// to gorm.ErrDuplicatedKey.
func isDuplicateKeyError(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey)
}

// postCustodyFeeMonth writes one schedule month's custody fee as a posted
// FixedDepositCustodyFee row and its billing journal entry: Dr Custody Fee
// Expense (5230), Cr Custody Fee Payable (2330) — raises the liability, but
// moves no cash. Paying it is a separate, later action (see
// handlers/custodyFees.go).
func postCustodyFeeMonth(fd models.FixedDeposit, month AccrualScheduleMonth) (*models.FixedDepositCustodyFee, error) {
	newFee := models.FixedDepositCustodyFee{
		FixedDepositID: fd.ID,
		PeriodStart:    month.PeriodStart,
		PeriodEnd:      month.PeriodEnd,
		Basis:          month.CustodyFeeBasis,
		RatePct:        month.CustodyFeeRatePct,
		ExciseDutyPct:  month.CustodyFeeExciseDutyPct,
		VATPct:         month.CustodyFeeVATPct,
		BaseFee:        month.CustodyFeeBase,
		ExciseDuty:     month.CustodyFeeExciseDuty,
		VAT:            month.CustodyFeeVAT,
		TotalFee:       month.CustodyFeeTotal,
		Status:         "CALCULATED",
		FixedDeposit:   fd,
	}

	if err := initializers.DB.Create(&newFee).Error; err != nil {
		return nil, err
	}

	entry, err := postJournalEntry(
		month.PeriodEnd,
		fmt.Sprintf("Custody fee for fixed deposit %s (%s)", fd.DepositNumber, month.Label),
		"CUSTODY_FEE_BILL",
		&newFee.ID,
		&fd.PortfolioID,
		fd.Currency,
		[]journalLineInput{
			{AccountCode: accountCustodyFeeExpense, Description: "Custody fee expense", Debit: month.CustodyFeeTotal, Credit: decimal.Zero},
			{AccountCode: accountCustodyFeePayable, Description: "Custody fee payable to bank", Debit: decimal.Zero, Credit: month.CustodyFeeTotal},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("custody fee recorded but failed to post journal entry: %w", err)
	}

	newFee.JournalEntryID = &entry.ID
	initializers.DB.Model(&newFee).Update("journal_entry_id", entry.ID)

	return &newFee, nil
}

// postAccrualMonth writes one schedule month as a posted FixedDepositAccrual
// row and its journal entry — the same two-leg shape every accrual has
// always posted (Dr Accrued Income / Cr Fixed Deposit Income), dated the
// month's own end rather than whenever the desk got around to running it.
func postAccrualMonth(fd models.FixedDeposit, month AccrualScheduleMonth, amount, cumulative decimal.Decimal) (*models.FixedDepositAccrual, error) {
	newAccrual := models.FixedDepositAccrual{
		FixedDepositID:   fd.ID,
		AccrualDate:      month.PeriodEnd,
		PeriodStart:      month.PeriodStart,
		PeriodEnd:        month.PeriodEnd,
		OpeningPrincipal: fd.PrincipalAmount,
		AnnualRate:       fd.ProfitRate,
		DayCount:         month.DayCount,
		DayCountBasis:    fd.ProfitBasis,
		AccruedProfit:    amount,
		CumulativeProfit: cumulative,
		Status:           "CALCULATED",
		FixedDeposit:     fd,
	}

	if err := initializers.DB.Create(&newAccrual).Error; err != nil {
		return nil, err
	}

	entry, err := postJournalEntry(
		month.PeriodEnd,
		fmt.Sprintf("Profit accrual for fixed deposit %s (%s)", fd.DepositNumber, month.Label),
		"ACCRUAL",
		&newAccrual.ID,
		&fd.PortfolioID,
		fd.Currency,
		[]journalLineInput{
			{AccountCode: accountAccruedIncome, Description: "Accrued profit receivable", Debit: amount, Credit: decimal.Zero},
			{AccountCode: accountFixedDepositIncome, Description: "Gross profit income accrued", Debit: decimal.Zero, Credit: amount},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("accrual recorded but failed to post journal entry: %w", err)
	}

	newAccrual.JournalEntryID = &entry.ID
	initializers.DB.Model(&newAccrual).Update("journal_entry_id", entry.ID)

	return &newAccrual, nil
}

// GetFixedDepositAccrualScheduleHandler returns a fixed deposit's whole
// projected accrual schedule — one row per calendar month from placement to
// maturity — merged with whatever has actually been posted to the ledger,
// so a screen can show the full monthly picture (past and still ahead)
// rather than only the rows that happen to exist so far.
//
// A month is matched against the posted accrual rows by its own period end
// date: this lines up exactly for every deposit accrued under this
// schedule-based system, but a deposit still carrying an old lump-sum row
// from before it existed will only show that row's own final month as
// posted — the months the lump sum actually covers earlier in the term
// have no row of their own to match, even though their profit is already
// captured inside that one total.
// @Summary      Fixed deposit accrual schedule
// @Description  Projects a fixed deposit's whole monthly accrual schedule, merged with what has actually been posted to the ledger
// @Tags         accruals
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id     path   string  true   "Fixed Deposit ID"
// @Param        as_of  query  string  false  "As-of date, DD-MM-YYYY (defaults to today)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/fixeddeposits/{id}/schedule [get]
func GetFixedDepositAccrualScheduleHandler(c *gin.Context) {
	fixedDepositID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid fixed deposit id"})
		return
	}

	var fixedDeposit models.FixedDeposit
	initializers.DB.Preload("Bank").First(&fixedDeposit, "id = ?", fixedDepositID)
	if fixedDeposit.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Fixed deposit not found"})
		return
	}

	asOf := time.Now()
	if param := c.Query("as_of"); param != "" {
		parsed, err := time.Parse("02-01-2006", param)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid as_of, expected format DD-MM-YYYY"})
			return
		}
		asOf = parsed
	}

	schedule := BuildFixedDepositAccrualSchedule(fixedDeposit, asOf)

	var posted []models.FixedDepositAccrual
	initializers.DB.Where("fixed_deposit_id = ?", fixedDepositID).Order("period_end asc").Find(&posted)
	postedByPeriodEnd := map[string]models.FixedDepositAccrual{}
	for _, row := range posted {
		postedByPeriodEnd[row.PeriodEnd.Format("2006-01-02")] = row
	}

	type scheduleRow struct {
		AccrualScheduleMonth
		Posted         bool       `json:"posted"`
		AccrualID      *uuid.UUID `json:"accrual_id,omitempty"`
		JournalEntryID *uuid.UUID `json:"journal_entry_id,omitempty"`
	}
	rows := make([]scheduleRow, 0, len(schedule))
	for _, month := range schedule {
		row := scheduleRow{AccrualScheduleMonth: month}
		if match, ok := postedByPeriodEnd[month.PeriodEnd.Format("2006-01-02")]; ok {
			row.Posted = true
			row.AccrualID = &match.ID
			row.JournalEntryID = match.JournalEntryID
		}
		rows = append(rows, row)
	}

	c.JSON(200, gin.H{
		"fixed_deposit_id": fixedDepositID,
		"deposit_number":   fixedDeposit.DepositNumber,
		"as_of":            asOf.Format("2006-01-02"),
		"schedule":         rows,
	})
}

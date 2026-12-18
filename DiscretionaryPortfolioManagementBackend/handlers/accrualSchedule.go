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

	// WHT withheld at source on this month's gross profit, under the
	// deposit's own bank's rate (see Bank.WHTRatePct) — zero for a bank with
	// no rate configured. NetOfWHTProfit is what's actually receivable and
	// what the bank actually pays into custody: AccruedProfit less WHTAmount.
	WHTRatePct     decimal.Decimal `json:"wht_rate_pct"`
	WHTAmount      decimal.Decimal `json:"wht_amount"`
	NetOfWHTProfit decimal.Decimal `json:"net_of_wht_profit"`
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
// billing formula: a base fee (an annual rate on the principal prorated by
// the actual days held that month over a 365-day year, or a straight
// percentage of the month's own gross profit), then excise duty on that
// base, then VAT on the base-plus-excise — the same three-step gross-up
// Absa's own invoice totals in (principal × rate% × days ÷ 365, then ×1.20
// excise, ×1.16 VAT), with BOA's (rate-only, no gross-up) just the
// degenerate case of excise and VAT both zero. See Bank.CustodyFeeBasis for
// the formula itself.
// Each component is rounded to the cent as soon as it's computed, before
// the next one is derived from it — not just at the end — so that the
// stored base + excise + vat always sums to exactly the stored total.
// Rounding only the final total (and leaving the DB column to round base,
// excise and vat independently on insert) is what used to leave the three
// stored parts a cent off their own stored sum, a mismatch that then
// carried into the balance sheet not balancing to the cent.
func custodyFeeForMonth(bank models.Bank, principal, monthGrossProfit decimal.Decimal, dayCount int) (base, excise, vat, total decimal.Decimal) {
	if bank.CustodyFeeRatePct.IsZero() {
		return decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
	}

	rate := bank.CustodyFeeRatePct.Div(decimal.NewFromInt(100))
	if bank.CustodyFeeBasis == models.CustodyFeeBasisProfit {
		base = monthGrossProfit.Mul(rate)
	} else {
		base = principal.Mul(rate).Mul(decimal.NewFromInt(int64(dayCount))).Div(decimal.NewFromInt(365))
	}
	base = base.Round(2)

	excise = base.Mul(bank.CustodyFeeExciseDutyPct).Div(decimal.NewFromInt(100)).Round(2)
	vat = base.Add(excise).Mul(bank.CustodyFeeVATPct).Div(decimal.NewFromInt(100)).Round(2)
	total = base.Add(excise).Add(vat)
	return base, excise, vat, total
}

// BuildFixedDepositAccrualSchedule projects a fixed deposit's whole accrual
// schedule, one row per calendar month from placement through maturity. It
// is a pure function of the deposit's own terms — nothing is read from or
// written to the database, and calling it twice for the same deposit and
// as-of date always produces the same schedule.
//
// Each month's day count is a plain date subtraction — chunkEnd minus
// chunkStart, no +1 — matching how Absa's own Wakala statements actually
// credit monthly profit (reconciled against real statement figures in the
// reference workbook): a deposit "rolled on the 1st" earns nothing for the
// night spanning one month's last calendar day into the next month's first,
// since that's the rollover boundary, not a night the money sat under that
// month's placement. Chaining chunkStart=max(placement, this month's 1st)
// and chunkEnd=min(maturity, this month's last day) reproduces that lost
// night at every month boundary without any special-casing — only the
// deposit's own first and last chunks (placement and maturity truncate the
// month) come out different from a plain calendar month.
func BuildFixedDepositAccrualSchedule(fd models.FixedDeposit, asOf time.Time) []AccrualScheduleMonth {
	placement := time.Date(fd.PlacementDate.Year(), fd.PlacementDate.Month(), fd.PlacementDate.Day(), 0, 0, 0, 0, time.UTC)
	maturity := time.Date(fd.MaturityDate.Year(), fd.MaturityDate.Month(), fd.MaturityDate.Day(), 0, 0, 0, 0, time.UTC)
	if !maturity.After(placement) {
		return nil
	}
	asOf = time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)

	divisor := helpers.DayCountDivisor(fd.ProfitBasis)
	months := make([]AccrualScheduleMonth, 0, 12)
	cumulative := decimal.Zero
	cursor := time.Date(placement.Year(), placement.Month(), 1, 0, 0, 0, 0, time.UTC)

	for !cursor.After(maturity) {
		monthEnd := time.Date(cursor.Year(), cursor.Month()+1, 0, 0, 0, 0, 0, time.UTC)

		chunkStart := cursor
		if placement.After(chunkStart) {
			chunkStart = placement
		}
		chunkEnd := monthEnd
		if maturity.Before(chunkEnd) {
			chunkEnd = maturity
		}

		dayCount := int(chunkEnd.Sub(chunkStart).Hours() / 24)
		if dayCount <= 0 {
			cursor = time.Date(cursor.Year(), cursor.Month()+1, 1, 0, 0, 0, 0, time.UTC)
			continue
		}

		// Rounded to the cent immediately, same reasoning as custodyFeeForMonth:
		// whtAmount is derived from this already-rounded gross, and netOfWHT is
		// a subtraction of two already-rounded figures, so the stored net and
		// WHT always sum to exactly the stored gross.
		gross := fd.PrincipalAmount.Mul(fd.ProfitRate).Mul(decimal.NewFromInt(int64(dayCount))).Div(divisor).Round(2)
		cumulative = cumulative.Add(gross)

		whtAmount := gross.Mul(fd.Bank.WHTRatePct).Div(decimal.NewFromInt(100)).Round(2)
		netOfWHT := gross.Sub(whtAmount)

		custodyBase, custodyExcise, custodyVAT, custodyTotal := custodyFeeForMonth(fd.Bank, fd.PrincipalAmount, gross, dayCount)

		months = append(months, AccrualScheduleMonth{
			Period:           chunkEnd.Format("2006-01"),
			Label:            chunkEnd.Format("Jan 2006"),
			PeriodStart:      chunkStart,
			PeriodEnd:        chunkEnd,
			DayCount:         dayCount,
			OpeningPrincipal: fd.PrincipalAmount,
			AnnualRate:       fd.ProfitRate,
			AccruedProfit:    gross,
			CumulativeProfit: cumulative,
			Elapsed:          !chunkEnd.After(asOf),

			WHTRatePct:     fd.Bank.WHTRatePct,
			WHTAmount:      whtAmount,
			NetOfWHTProfit: netOfWHT,

			CustodyFeeBasis:         fd.Bank.CustodyFeeBasis,
			CustodyFeeRatePct:       fd.Bank.CustodyFeeRatePct,
			CustodyFeeExciseDutyPct: fd.Bank.CustodyFeeExciseDutyPct,
			CustodyFeeVATPct:        fd.Bank.CustodyFeeVATPct,
			CustodyFeeBase:          custodyBase,
			CustodyFeeExciseDuty:    custodyExcise,
			CustodyFeeVAT:           custodyVAT,
			CustodyFeeTotal:         custodyTotal,
		})

		cursor = time.Date(cursor.Year(), cursor.Month()+1, 1, 0, 0, 0, 0, time.UTC)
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
// row and its journal entry, dated the month's own end rather than whenever
// the desk got around to running it. WHT withheld at source (see
// Bank.WHTRatePct) splits the entry into three legs instead of the old two —
// Dr Accrued Income only for what's left after WHT, Dr WHT Expense for what
// the bank withholds, Cr Fixed Deposit Income for the full gross — so
// Accrued Income only ever carries what's actually still receivable. amount
// is worked out against month's own WHTRatePct rather than reusing
// month.WHTAmount directly, since a catch-up run's first month can post only
// part of its gross (see AccrueFixedDepositSchedule).
func postAccrualMonth(fd models.FixedDeposit, month AccrualScheduleMonth, amount, cumulative decimal.Decimal) (*models.FixedDepositAccrual, error) {
	whtAmount := amount.Mul(month.WHTRatePct).Div(decimal.NewFromInt(100)).Round(2)
	netAmount := amount.Sub(whtAmount)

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
		WHTRatePct:       month.WHTRatePct,
		WHTAmount:        whtAmount,
		NetOfWHTProfit:   netAmount,
		Status:           "CALCULATED",
		FixedDeposit:     fd,
	}

	if err := initializers.DB.Create(&newAccrual).Error; err != nil {
		return nil, err
	}

	lines := []journalLineInput{
		{AccountCode: accountAccruedIncome, Description: "Accrued profit receivable, net of WHT at source", Debit: netAmount, Credit: decimal.Zero},
	}
	if whtAmount.GreaterThan(decimal.Zero) {
		lines = append(lines, journalLineInput{AccountCode: accountWHTExpense, Description: "Withholding tax deducted at source", Debit: whtAmount, Credit: decimal.Zero})
	}
	lines = append(lines,
		journalLineInput{AccountCode: accountFixedDepositIncome, Description: "Gross profit income accrued", Debit: decimal.Zero, Credit: amount},
	)

	entry, err := postJournalEntry(
		month.PeriodEnd,
		fmt.Sprintf("Profit accrual for fixed deposit %s (%s)", fd.DepositNumber, month.Label),
		"ACCRUAL",
		&newAccrual.ID,
		&fd.PortfolioID,
		fd.Currency,
		lines,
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

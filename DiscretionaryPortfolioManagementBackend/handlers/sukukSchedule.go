package handlers

import (
	"fmt"
	"time"

	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Chart-of-accounts codes specific to Sukuk postings (see
// initializers/chartOfAccountsSeed.go). Accrued income, WHT and custody fee
// codes are shared with FixedDeposit — see handlers/journal.go — since those
// three are generic across every asset class the firm custodies.
const (
	accountSukukHolding = "1230" // Dr/Cr: Sukuk carrying value (cost, amortised for premium/discount)
	accountSukukIncome  = "4140" // Cr: Sukuk coupon income accrued
)

// thirty360 computes the day count between two dates under the standard
// NASD "30/360" (bond basis) convention: every calendar month is treated as
// exactly 30 days, with the usual 31-day adjustment. This is the convention
// Sukuk coupons accrue under in the reference workbook — distinct from the
// fixed deposits' ACT_360/ACT_365 day counts, which use actual calendar
// days.
func thirty360(d1, d2 time.Time) int {
	y1, m1, day1 := d1.Date()
	y2, m2, day2 := d2.Date()
	if day1 == 31 {
		day1 = 30
	}
	if day2 == 31 && day1 >= 30 {
		day2 = 30
	}
	return (y2-y1)*360 + (int(m2)-int(m1))*30 + (day2 - day1)
}

// SukukAccrualScheduleMonth is one calendar month of a Sukuk holding's
// projected coupon accrual and premium/discount amortisation — the Sukuk
// equivalent of AccrualScheduleMonth.
type SukukAccrualScheduleMonth struct {
	Period      string    `json:"period"`
	Label       string    `json:"label"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	// CouponDayCount is the 30/360 days used for the coupon itself;
	// CustodyDayCount is the actual calendar days used for the custody fee
	// (billed from settlement date inclusive); AmortisationDayCount is
	// actual calendar days too, but excludes the settlement day itself — a
	// "nights held" convention matching the workbook's own stub-period
	// figures (one day fewer than CustodyDayCount, in the first month only).
	CouponDayCount       int `json:"coupon_day_count"`
	CustodyDayCount      int `json:"custody_day_count"`
	AmortisationDayCount int `json:"amortisation_day_count"`

	OpeningCarryingValue decimal.Decimal `json:"opening_carrying_value"`
	CouponRate           decimal.Decimal `json:"coupon_rate"`

	CouponEarned         decimal.Decimal `json:"coupon_earned"`
	PremiumAmortised     decimal.Decimal `json:"premium_amortised"` // negative for a premium purchase, positive for a discount
	GrossProfit          decimal.Decimal `json:"gross_profit"`      // CouponEarned + PremiumAmortised
	CumulativeProfit     decimal.Decimal `json:"cumulative_profit"`
	ClosingCarryingValue decimal.Decimal `json:"closing_carrying_value"`
	Elapsed              bool            `json:"elapsed"`

	WHTRatePct     decimal.Decimal `json:"wht_rate_pct"`
	WHTAmount      decimal.Decimal `json:"wht_amount"`
	NetOfWHTProfit decimal.Decimal `json:"net_of_wht_profit"`

	CustodyFeeBasis         string          `json:"custody_fee_basis,omitempty"`
	CustodyFeeRatePct       decimal.Decimal `json:"custody_fee_rate_pct"`
	CustodyFeeExciseDutyPct decimal.Decimal `json:"custody_fee_excise_duty_pct"`
	CustodyFeeVATPct        decimal.Decimal `json:"custody_fee_vat_pct"`
	CustodyFeeBase          decimal.Decimal `json:"custody_fee_base"`
	CustodyFeeExciseDuty    decimal.Decimal `json:"custody_fee_excise_duty"`
	CustodyFeeVAT           decimal.Decimal `json:"custody_fee_vat"`
	CustodyFeeTotal         decimal.Decimal `json:"custody_fee_total"`
}

// BuildSukukAccrualSchedule projects a Sukuk holding's whole accrual
// schedule, one row per calendar month from settlement through maturity —
// the Sukuk equivalent of BuildFixedDepositAccrualSchedule. It is a pure
// function of the holding's own terms.
//
// Three day counts are worked out per month, because the workbook this
// mirrors genuinely uses three different conventions for the same period:
//   - Coupon: 30/360 (every month = 30 days), chunked at calendar-month
//     boundaries — chunkStart = max(settlement, month's 1st), chunkEnd =
//     min(maturity, next month's 1st).
//   - Custody fee: actual calendar days over the same chunk boundaries,
//     inclusive of the settlement date itself (the custodian bills from
//     the day the security actually settles into the account).
//   - Premium/discount amortisation: actual calendar days too, but
//     excluding the settlement day — a nights-held convention (you don't
//     amortise anything on the day you bought the bond, only the nights
//     you've held it since). This only ever differs from the custody day
//     count in the first (settlement) month, by exactly one day.
func BuildSukukAccrualSchedule(sukuk models.Sukuk, asOf time.Time) []SukukAccrualScheduleMonth {
	settlement := time.Date(sukuk.SettlementDate.Year(), sukuk.SettlementDate.Month(), sukuk.SettlementDate.Day(), 0, 0, 0, 0, time.UTC)
	maturity := time.Date(sukuk.MaturityDate.Year(), sukuk.MaturityDate.Month(), sukuk.MaturityDate.Day(), 0, 0, 0, 0, time.UTC)
	if !maturity.After(settlement) {
		return nil
	}
	asOf = time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)

	premium := sukuk.CleanCost.Sub(sukuk.FaceValue)
	totalLifeDays := int(maturity.Sub(settlement).Hours() / 24)
	dailyPremiumAmortisation := decimal.Zero
	if totalLifeDays > 0 {
		dailyPremiumAmortisation = premium.Div(decimal.NewFromInt(int64(totalLifeDays)))
	}

	couponDivisorForFrequency := decimal.NewFromInt(2) // SEMI_ANNUAL: one coupon payment covers 180 days (2 payments/year)
	if sukuk.CouponFrequency == "ANNUAL" {
		couponDivisorForFrequency = decimal.NewFromInt(1)
	} else if sukuk.CouponFrequency == "QUARTERLY" {
		couponDivisorForFrequency = decimal.NewFromInt(4)
	}
	periodCoupon := sukuk.FaceValue.Mul(sukuk.CouponRate).Div(couponDivisorForFrequency)
	daysPerCouponPeriod := decimal.NewFromInt(360).Div(couponDivisorForFrequency)
	dailyCoupon := periodCoupon.Div(daysPerCouponPeriod)

	months := make([]SukukAccrualScheduleMonth, 0, 12)
	cumulative := decimal.Zero
	carrying := sukuk.CleanCost
	cursor := time.Date(settlement.Year(), settlement.Month(), 1, 0, 0, 0, 0, time.UTC)
	isFirstChunk := true

	for !cursor.After(maturity) {
		nextMonthStart := time.Date(cursor.Year(), cursor.Month()+1, 1, 0, 0, 0, 0, time.UTC)

		chunkStart := cursor
		if settlement.After(chunkStart) {
			chunkStart = settlement
		}
		chunkEndExclusive := nextMonthStart
		if maturity.Before(chunkEndExclusive) {
			chunkEndExclusive = maturity
		}

		custodyDays := int(chunkEndExclusive.Sub(chunkStart).Hours() / 24)
		if custodyDays <= 0 {
			cursor = nextMonthStart
			continue
		}
		couponDays := thirty360(chunkStart, chunkEndExclusive)
		amortisationDays := custodyDays
		if isFirstChunk {
			amortisationDays--
		}
		isFirstChunk = false

		couponEarned := dailyCoupon.Mul(decimal.NewFromInt(int64(couponDays))).Round(2)
		premiumAmortised := dailyPremiumAmortisation.Mul(decimal.NewFromInt(int64(amortisationDays))).Neg().Round(2)
		gross := couponEarned.Add(premiumAmortised)
		cumulative = cumulative.Add(gross)
		closingCarrying := carrying.Add(premiumAmortised)

		whtAmount := gross.Mul(sukuk.WHTRatePct).Div(decimal.NewFromInt(100)).Round(2)
		netOfWHT := gross.Sub(whtAmount)

		custodyBase, custodyExcise, custodyVAT, custodyTotal := custodyFeeForMonth(sukuk.Bank, sukuk.CleanCost, gross, custodyDays)

		// PeriodEnd is stored as the inclusive last day held, converting
		// chunkEndExclusive back by a day unless it's already maturity
		// itself (which is already inclusive).
		periodEnd := chunkEndExclusive
		if !chunkEndExclusive.Equal(maturity) {
			periodEnd = chunkEndExclusive.AddDate(0, 0, -1)
		}

		months = append(months, SukukAccrualScheduleMonth{
			Period:               periodEnd.Format("2006-01"),
			Label:                periodEnd.Format("Jan 2006"),
			PeriodStart:          chunkStart,
			PeriodEnd:            periodEnd,
			CouponDayCount:       couponDays,
			CustodyDayCount:      custodyDays,
			AmortisationDayCount: amortisationDays,
			OpeningCarryingValue: carrying,
			CouponRate:           sukuk.CouponRate,
			CouponEarned:         couponEarned,
			PremiumAmortised:     premiumAmortised,
			GrossProfit:          gross,
			CumulativeProfit:     cumulative,
			ClosingCarryingValue: closingCarrying,
			Elapsed:              !periodEnd.After(asOf),

			WHTRatePct:     sukuk.WHTRatePct,
			WHTAmount:      whtAmount,
			NetOfWHTProfit: netOfWHT,

			CustodyFeeBasis:         sukuk.Bank.CustodyFeeBasis,
			CustodyFeeRatePct:       sukuk.Bank.CustodyFeeRatePct,
			CustodyFeeExciseDutyPct: sukuk.Bank.CustodyFeeExciseDutyPct,
			CustodyFeeVATPct:        sukuk.Bank.CustodyFeeVATPct,
			CustodyFeeBase:          custodyBase,
			CustodyFeeExciseDuty:    custodyExcise,
			CustodyFeeVAT:           custodyVAT,
			CustodyFeeTotal:         custodyTotal,
		})

		carrying = closingCarrying
		cursor = nextMonthStart
	}

	return months
}

// AccrueSukukSchedule catches a Sukuk holding's posted accrual up to asOf —
// the Sukuk equivalent of AccrueFixedDepositSchedule, same catch-up-by-
// comparing-cumulative-totals approach.
func AccrueSukukSchedule(sukuk models.Sukuk, asOf time.Time) ([]*models.SukukAccrual, error) {
	schedule := BuildSukukAccrualSchedule(sukuk, asOf)
	if len(schedule) == 0 {
		return nil, nil
	}

	var last models.SukukAccrual
	initializers.DB.Where("sukuk_id = ?", sukuk.ID).Order("period_end desc").First(&last)
	alreadyRecorded := decimal.Zero
	if last.ID != uuid.Nil {
		alreadyRecorded = last.CumulativeProfit
	}

	var created []*models.SukukAccrual
	for _, month := range schedule {
		if !month.Elapsed {
			break
		}
		if month.CumulativeProfit.Sub(alreadyRecorded).LessThanOrEqual(accrualPostingTolerance) {
			continue
		}

		// Unlike a fixed deposit's flat principal×rate profit, a Sukuk
		// month's gross profit already nets coupon and amortisation
		// together, so a catch-up run's first partial month simply posts
		// whatever gross is still owed — there's no per-component split to
		// preserve the way FixedDeposit's day-count math would require.
		amount := month.GrossProfit
		monthOpeningCumulative := month.CumulativeProfit.Sub(month.GrossProfit)
		if alreadyRecorded.GreaterThan(monthOpeningCumulative) {
			amount = month.CumulativeProfit.Sub(alreadyRecorded)
		}

		newCumulative := alreadyRecorded.Add(amount)
		accrual, err := postSukukAccrualMonth(sukuk, month, amount, newCumulative)
		if err != nil {
			if isDuplicateKeyError(err) {
				alreadyRecorded = newCumulative
				continue
			}
			return created, err
		}
		created = append(created, accrual)
		alreadyRecorded = newCumulative
	}

	if _, err := billSukukCustodyFees(sukuk, schedule); err != nil {
		return created, fmt.Errorf("coupon accrued but custody fee billing failed: %w", err)
	}

	return created, nil
}

// billSukukCustodyFees mirrors billCustodyFees for Sukuk holdings.
func billSukukCustodyFees(sukuk models.Sukuk, schedule []SukukAccrualScheduleMonth) ([]*models.SukukCustodyFee, error) {
	var created []*models.SukukCustodyFee
	for _, month := range schedule {
		if !month.Elapsed || !month.CustodyFeeTotal.GreaterThan(decimal.Zero) {
			continue
		}

		var existing models.SukukCustodyFee
		initializers.DB.Where("sukuk_id = ? AND period_end = ?", sukuk.ID, month.PeriodEnd).First(&existing)
		if existing.ID != uuid.Nil {
			continue
		}

		fee, err := postSukukCustodyFeeMonth(sukuk, month)
		if err != nil {
			if isDuplicateKeyError(err) {
				continue
			}
			return created, err
		}
		created = append(created, fee)
	}
	return created, nil
}

// postSukukCustodyFeeMonth writes one schedule month's custody fee as a
// posted SukukCustodyFee row and its billing journal entry — identical
// legs to postCustodyFeeMonth (Dr Custody Fee Expense / Cr Custody Fee
// Payable), since the custody fee accounts are shared across asset types.
func postSukukCustodyFeeMonth(sukuk models.Sukuk, month SukukAccrualScheduleMonth) (*models.SukukCustodyFee, error) {
	newFee := models.SukukCustodyFee{
		SukukID:       sukuk.ID,
		PeriodStart:   month.PeriodStart,
		PeriodEnd:     month.PeriodEnd,
		Basis:         month.CustodyFeeBasis,
		RatePct:       month.CustodyFeeRatePct,
		ExciseDutyPct: month.CustodyFeeExciseDutyPct,
		VATPct:        month.CustodyFeeVATPct,
		BaseFee:       month.CustodyFeeBase,
		ExciseDuty:    month.CustodyFeeExciseDuty,
		VAT:           month.CustodyFeeVAT,
		TotalFee:      month.CustodyFeeTotal,
		Status:        "CALCULATED",
		Sukuk:         sukuk,
	}

	if err := initializers.DB.Create(&newFee).Error; err != nil {
		return nil, err
	}

	entry, err := postJournalEntry(
		month.PeriodEnd,
		fmt.Sprintf("Custody fee for Sukuk %s (%s)", sukuk.SukukNumber, month.Label),
		"CUSTODY_FEE_BILL",
		&newFee.ID,
		&sukuk.PortfolioID,
		sukuk.Currency,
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

// postSukukAccrualMonth writes one schedule month as a posted SukukAccrual
// row and its journal entry. Unlike a fixed deposit's two-leg accrual, a
// Sukuk month needs the coupon and the premium/discount amortisation kept
// as distinct legs against Sukuk Income (4140), because the amortisation
// also has to move the asset's own carrying value (1230) — something a
// cash placement never needs. See the package doc comment above
// BuildSukukAccrualSchedule for the full worked derivation of why these
// legs balance.
func postSukukAccrualMonth(sukuk models.Sukuk, month SukukAccrualScheduleMonth, amount, cumulative decimal.Decimal) (*models.SukukAccrual, error) {
	// amount is the gross profit actually being posted this call (may be a
	// partial slice of month.GrossProfit on a catch-up run's first month);
	// coupon and premium components are scaled down proportionally so the
	// two legs still sum to amount exactly.
	couponEarned := month.CouponEarned
	premiumAmortised := month.PremiumAmortised
	if !amount.Equal(month.GrossProfit) && !month.GrossProfit.IsZero() {
		ratio := amount.Div(month.GrossProfit)
		couponEarned = month.CouponEarned.Mul(ratio).Round(2)
		premiumAmortised = amount.Sub(couponEarned)
	}

	whtAmount := amount.Mul(month.WHTRatePct).Div(decimal.NewFromInt(100)).Round(2)
	netAccruedIncome := couponEarned.Sub(whtAmount)
	closingCarrying := month.OpeningCarryingValue.Add(premiumAmortised)

	newAccrual := models.SukukAccrual{
		SukukID:              sukuk.ID,
		AccrualDate:          month.PeriodEnd,
		PeriodStart:          month.PeriodStart,
		PeriodEnd:            month.PeriodEnd,
		OpeningCarryingValue: month.OpeningCarryingValue,
		CouponRate:           month.CouponRate,
		DayCount:             month.CouponDayCount,
		DayCountBasis:        sukuk.DayCountBasis,
		CouponEarned:         couponEarned,
		PremiumAmortised:     premiumAmortised,
		GrossProfit:          amount,
		CumulativeProfit:     cumulative,
		ClosingCarryingValue: closingCarrying,
		WHTRatePct:           month.WHTRatePct,
		WHTAmount:            whtAmount,
		NetOfWHTProfit:       netAccruedIncome,
		Status:               "CALCULATED",
		Sukuk:                sukuk,
	}

	if err := initializers.DB.Create(&newAccrual).Error; err != nil {
		return nil, err
	}

	lines := []journalLineInput{
		{AccountCode: accountAccruedIncome, Description: "Sukuk coupon receivable, net of WHT at source", Debit: netAccruedIncome, Credit: decimal.Zero},
	}
	if whtAmount.GreaterThan(decimal.Zero) {
		lines = append(lines, journalLineInput{AccountCode: accountWHTExpense, Description: "Withholding tax deducted at source", Debit: whtAmount, Credit: decimal.Zero})
	}
	lines = append(lines, journalLineInput{AccountCode: accountSukukIncome, Description: "Sukuk coupon income accrued", Debit: decimal.Zero, Credit: couponEarned})
	if premiumAmortised.IsNegative() {
		amortised := premiumAmortised.Neg()
		lines = append(lines,
			journalLineInput{AccountCode: accountSukukIncome, Description: "Premium amortised, reducing income", Debit: amortised, Credit: decimal.Zero},
			journalLineInput{AccountCode: accountSukukHolding, Description: "Premium amortised, reducing carrying value", Debit: decimal.Zero, Credit: amortised},
		)
	} else if premiumAmortised.IsPositive() {
		lines = append(lines,
			journalLineInput{AccountCode: accountSukukHolding, Description: "Discount amortised, increasing carrying value", Debit: premiumAmortised, Credit: decimal.Zero},
			journalLineInput{AccountCode: accountSukukIncome, Description: "Discount amortised, increasing income", Debit: decimal.Zero, Credit: premiumAmortised},
		)
	}

	entry, err := postJournalEntry(
		month.PeriodEnd,
		fmt.Sprintf("Coupon accrual for Sukuk %s (%s)", sukuk.SukukNumber, month.Label),
		"ACCRUAL",
		&newAccrual.ID,
		&sukuk.PortfolioID,
		sukuk.Currency,
		lines,
	)
	if err != nil {
		return nil, fmt.Errorf("accrual recorded but failed to post journal entry: %w", err)
	}

	newAccrual.JournalEntryID = &entry.ID
	initializers.DB.Model(&newAccrual).Update("journal_entry_id", entry.ID)

	return &newAccrual, nil
}

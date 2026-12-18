package handlers

import (
	"fmt"
	"time"

	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Chart-of-accounts codes specific to Special Fund postings (see
// initializers/chartOfAccountsSeed.go). Accrued income/WHT/custody fee
// accounts aren't used here at all — see the note on AllocateSpecialFundNAVEntry
// for why a NAV gain never creates a receivable the way a coupon or deposit
// profit does.
const (
	accountSpecialFundHolding = "1240" // Dr/Cr: special fund carrying value (cost, marked by NAV gain/loss)
	accountSpecialFundIncome  = "4150" // Cr/Dr: special fund NAV gain/(loss)
)

// SpecialFundAllocationResult is what one subscription received out of a
// NAV entry — the special-fund equivalent of AccrualScheduleMonth, except
// there's no schedule to project: this is a single, already-known
// allocation, not a month in a multi-month projection.
type SpecialFundAllocationResult struct {
	SubscriptionID   uuid.UUID       `json:"subscription_id"`
	AllocatedWeight  decimal.Decimal `json:"allocated_weight"`
	GrossProfit      decimal.Decimal `json:"gross_profit"`
	WHTAmount        decimal.Decimal `json:"wht_amount"`
	NetOfWHTProfit   decimal.Decimal `json:"net_of_wht_profit"`
	CustodyFeeTotal  decimal.Decimal `json:"custody_fee_total"`
	OpeningBalance   decimal.Decimal `json:"opening_balance"`
	ClosingBalance   decimal.Decimal `json:"closing_balance"`
	CumulativeProfit decimal.Decimal `json:"cumulative_profit"`
}

// AllocateSpecialFundNAVEntry splits one month's fund-wide NAV gain/loss
// across every subscription that existed during that period, weighted by
// each subscription's own cost basis relative to the others active at the
// same time — the special-fund equivalent of AccrueFixedDepositSchedule /
// AccrueSukukSchedule. There's nothing to project forward the way a
// deposit's rate or a Sukuk's coupon would let you: a NAV entry is a
// manually recorded fact about what already happened, allocated exactly
// once (NAVEntry.AllocatedAt guards against doing it twice — see
// handlers/payables.go's isDuplicateKeyError pattern for the same kind of
// idempotency concern elsewhere).
//
// A NAV gain or loss is a mark on the fund's own carrying value, not a
// coupon or deposit profit someone is going to pay in cash: the workbook's
// own "Expected receipt" row for this asset class is hardcoded to zero
// ("No profit is paid out: the return is the NAV gain"). So unlike
// FixedDeposit/Sukuk, this never touches Accrued Income (1310) — the whole
// gross amount moves between the Special Fund Holding (1240) and Special
// Fund Income (4150) accounts directly, in whichever direction the sign of
// the gain/loss (and any WHT) implies.
func AllocateSpecialFundNAVEntry(entry models.SpecialFundNAVEntry) ([]SpecialFundAllocationResult, error) {
	if entry.ID == uuid.Nil {
		return nil, fmt.Errorf("NAV entry must be saved before it can be allocated")
	}
	if entry.AllocatedAt != nil {
		return nil, fmt.Errorf("NAV entry for period ending %s has already been allocated", entry.PeriodEnd.Format("2006-01-02"))
	}

	var fund models.SpecialFund
	initializers.DB.Preload("Bank").First(&fund, "id = ?", entry.SpecialFundID)
	if fund.ID == uuid.Nil {
		return nil, fmt.Errorf("special fund not found")
	}

	var subscriptions []models.SpecialFundSubscription
	initializers.DB.Where(
		"special_fund_id = ? AND subscription_date <= ? AND (maturity_date IS NULL OR maturity_date >= ?)",
		entry.SpecialFundID, entry.PeriodEnd, entry.PeriodStart,
	).Find(&subscriptions)
	if len(subscriptions) == 0 {
		return nil, fmt.Errorf("no subscriptions were active in %s – %s for this fund", entry.PeriodStart.Format("2006-01-02"), entry.PeriodEnd.Format("2006-01-02"))
	}

	totalCost := decimal.Zero
	for _, sub := range subscriptions {
		totalCost = totalCost.Add(sub.AmountSubscribed)
	}
	if totalCost.IsZero() {
		return nil, fmt.Errorf("active subscriptions have zero total cost basis")
	}

	results := make([]SpecialFundAllocationResult, 0, len(subscriptions))
	allocated := decimal.Zero
	for i, sub := range subscriptions {
		// The last subscription absorbs whatever rounding remainder is left
		// over, so the allocations always sum to exactly entry.NAVGainLoss
		// rather than drifting a cent short or long.
		var weight, share decimal.Decimal
		if i == len(subscriptions)-1 {
			share = entry.NAVGainLoss.Sub(allocated)
			weight = sub.AmountSubscribed.Div(totalCost)
		} else {
			weight = sub.AmountSubscribed.Div(totalCost)
			share = entry.NAVGainLoss.Mul(weight).Round(2)
		}
		allocated = allocated.Add(share)

		accrual, custodyFee, err := postSpecialFundAccrual(fund, sub, entry, weight, share)
		if err != nil {
			return results, fmt.Errorf("allocating to subscription %s: %w", sub.SubscriptionNumber, err)
		}

		results = append(results, SpecialFundAllocationResult{
			SubscriptionID:   sub.ID,
			AllocatedWeight:  weight,
			GrossProfit:      accrual.GrossProfit,
			WHTAmount:        accrual.WHTAmount,
			NetOfWHTProfit:   accrual.NetOfWHTProfit,
			CustodyFeeTotal:  custodyFee,
			OpeningBalance:   accrual.OpeningBalance,
			ClosingBalance:   accrual.ClosingBalance,
			CumulativeProfit: accrual.CumulativeProfit,
		})
	}

	now := time.Now()
	entry.AllocatedAt = &now
	if err := initializers.DB.Model(&models.SpecialFundNAVEntry{}).Where("id = ?", entry.ID).Update("allocated_at", now).Error; err != nil {
		return results, fmt.Errorf("allocations posted but failed to mark NAV entry allocated: %w", err)
	}

	return results, nil
}

// postSpecialFundAccrual posts one subscription's share of a NAV entry as a
// SpecialFundAccrual row, bills that same period's custody fee (struck on
// the subscription's own cost basis — see handlers/sukukSchedule.go's
// custody-fee day count for the identical month-boundary convention this
// reuses), and posts the NAV-share journal entry.
func postSpecialFundAccrual(fund models.SpecialFund, sub models.SpecialFundSubscription, entry models.SpecialFundNAVEntry, weight, grossProfit decimal.Decimal) (*models.SpecialFundAccrual, decimal.Decimal, error) {
	var last models.SpecialFundAccrual
	initializers.DB.Where("subscription_id = ?", sub.ID).Order("period_end desc").First(&last)
	priorCumulative := decimal.Zero
	openingBalance := sub.AmountSubscribed
	if last.ID != uuid.Nil {
		priorCumulative = last.CumulativeProfit
		openingBalance = last.ClosingBalance
	}
	cumulative := priorCumulative.Add(grossProfit)
	closingBalance := openingBalance.Add(grossProfit)

	whtAmount := grossProfit.Mul(sub.WHTRatePct).Div(decimal.NewFromInt(100)).Round(2)
	netOfWHT := grossProfit.Sub(whtAmount)

	newAccrual := models.SpecialFundAccrual{
		SubscriptionID:   sub.ID,
		NAVEntryID:       entry.ID,
		PeriodStart:      entry.PeriodStart,
		PeriodEnd:        entry.PeriodEnd,
		OpeningBalance:   openingBalance,
		AllocatedWeight:  weight,
		GrossProfit:      grossProfit,
		CumulativeProfit: cumulative,
		ClosingBalance:   closingBalance,
		WHTRatePct:       sub.WHTRatePct,
		WHTAmount:        whtAmount,
		NetOfWHTProfit:   netOfWHT,
		Status:           "CALCULATED",
		Subscription:     sub,
		NAVEntry:         entry,
	}
	if err := initializers.DB.Create(&newAccrual).Error; err != nil {
		return nil, decimal.Zero, err
	}

	lines := make([]journalLineInput, 0, 3)
	if netOfWHT.IsPositive() {
		lines = append(lines, journalLineInput{AccountCode: accountSpecialFundHolding, Description: "NAV gain, net of WHT, increasing carrying value", Debit: netOfWHT, Credit: decimal.Zero})
	} else if netOfWHT.IsNegative() {
		lines = append(lines, journalLineInput{AccountCode: accountSpecialFundHolding, Description: "NAV loss, net of WHT, reducing carrying value", Debit: decimal.Zero, Credit: netOfWHT.Neg()})
	}
	if whtAmount.IsPositive() {
		lines = append(lines, journalLineInput{AccountCode: accountWHTExpense, Description: "Withholding tax deducted at source", Debit: whtAmount, Credit: decimal.Zero})
	} else if whtAmount.IsNegative() {
		lines = append(lines, journalLineInput{AccountCode: accountWHTExpense, Description: "Withholding tax reversal", Debit: decimal.Zero, Credit: whtAmount.Neg()})
	}
	if grossProfit.IsPositive() {
		lines = append(lines, journalLineInput{AccountCode: accountSpecialFundIncome, Description: "Special fund NAV gain allocated", Debit: decimal.Zero, Credit: grossProfit})
	} else if grossProfit.IsNegative() {
		lines = append(lines, journalLineInput{AccountCode: accountSpecialFundIncome, Description: "Special fund NAV loss allocated", Debit: grossProfit.Neg(), Credit: decimal.Zero})
	}

	if len(lines) > 0 {
		entryRecord, err := postJournalEntry(
			entry.PeriodEnd,
			fmt.Sprintf("NAV allocation for %s subscription %s (%s)", fund.Name, sub.SubscriptionNumber, entry.PeriodEnd.Format("Jan 2006")),
			"ACCRUAL",
			&newAccrual.ID,
			&sub.PortfolioID,
			fund.Currency,
			lines,
		)
		if err != nil {
			return nil, decimal.Zero, fmt.Errorf("accrual recorded but failed to post journal entry: %w", err)
		}
		newAccrual.JournalEntryID = &entryRecord.ID
		initializers.DB.Model(&newAccrual).Update("journal_entry_id", entryRecord.ID)
	}

	custodyFeeTotal, err := billSpecialFundCustodyFee(fund, sub, entry, grossProfit)
	if err != nil {
		return &newAccrual, decimal.Zero, fmt.Errorf("NAV allocated but custody fee billing failed: %w", err)
	}

	return &newAccrual, custodyFeeTotal, nil
}

// billSpecialFundCustodyFee bills this subscription's custody fee for the
// NAV entry's period, struck on its own cost basis (not the fluctuating
// balance — same as a Sukuk's custody fee being struck on clean cost, not
// carrying value) and prorated over the actual days the subscription was
// held that period, clipped to its own subscription/maturity dates.
// Idempotent by period end, same guard as billCustodyFees/billSukukCustodyFees.
func billSpecialFundCustodyFee(fund models.SpecialFund, sub models.SpecialFundSubscription, entry models.SpecialFundNAVEntry, monthGrossProfit decimal.Decimal) (decimal.Decimal, error) {
	var existing models.SpecialFundCustodyFee
	initializers.DB.Where("subscription_id = ? AND period_end = ?", sub.ID, entry.PeriodEnd).First(&existing)
	if existing.ID != uuid.Nil {
		return existing.TotalFee, nil
	}

	chunkStart := sub.SubscriptionDate
	if entry.PeriodStart.After(chunkStart) {
		chunkStart = entry.PeriodStart
	}
	chunkEnd := entry.PeriodEnd.AddDate(0, 0, 1)
	if sub.MaturityDate != nil && sub.MaturityDate.Before(entry.PeriodEnd) {
		chunkEnd = sub.MaturityDate.AddDate(0, 0, 1)
	}
	days := int(chunkEnd.Sub(chunkStart).Hours() / 24)
	if days <= 0 {
		return decimal.Zero, nil
	}

	base, excise, vat, total := custodyFeeForMonth(fund.Bank, sub.AmountSubscribed, monthGrossProfit, days)
	if total.IsZero() {
		return decimal.Zero, nil
	}

	newFee := models.SpecialFundCustodyFee{
		SubscriptionID: sub.ID,
		PeriodStart:    entry.PeriodStart,
		PeriodEnd:      entry.PeriodEnd,
		Basis:          fund.Bank.CustodyFeeBasis,
		RatePct:        fund.Bank.CustodyFeeRatePct,
		ExciseDutyPct:  fund.Bank.CustodyFeeExciseDutyPct,
		VATPct:         fund.Bank.CustodyFeeVATPct,
		BaseFee:        base,
		ExciseDuty:     excise,
		VAT:            vat,
		TotalFee:       total,
		Status:         "CALCULATED",
		Subscription:   sub,
	}
	if err := initializers.DB.Create(&newFee).Error; err != nil {
		return decimal.Zero, err
	}

	journalEntry, err := postJournalEntry(
		entry.PeriodEnd,
		fmt.Sprintf("Custody fee for %s subscription %s (%s)", fund.Name, sub.SubscriptionNumber, entry.PeriodEnd.Format("Jan 2006")),
		"CUSTODY_FEE_BILL",
		&newFee.ID,
		&sub.PortfolioID,
		fund.Currency,
		[]journalLineInput{
			{AccountCode: accountCustodyFeeExpense, Description: "Custody fee expense", Debit: total, Credit: decimal.Zero},
			{AccountCode: accountCustodyFeePayable, Description: "Custody fee payable to bank", Debit: decimal.Zero, Credit: total},
		},
	)
	if err != nil {
		return total, fmt.Errorf("custody fee recorded but failed to post journal entry: %w", err)
	}
	newFee.JournalEntryID = &journalEntry.ID
	initializers.DB.Model(&newFee).Update("journal_entry_id", journalEntry.ID)

	return total, nil
}

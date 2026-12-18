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

// CreateSpecialFundHandler registers a new external pooled fund — the
// shared vehicle multiple portfolios can each hold their own subscription
// in (see models.SpecialFund). A fund's name and manager are free-form:
// nothing about a specific fund is hardcoded.
// @Summary      Create special fund
// @Description  Registers a new external pooled special fund held in custody
// @Tags         special-funds
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{fund_code=string,name=string,fund_manager=string,bank_id=string,currency=string}  true  "Special fund details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/createspecialfund [post]
func CreateSpecialFundHandler(c *gin.Context) {
	var body struct {
		FundCode    string `json:"fund_code"`
		Name        string `json:"name"`
		FundManager string `json:"fund_manager"`
		BankID      string `json:"bank_id"`
		Currency    string `json:"currency"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Failed to read request body: " + err.Error()})
		return
	}

	if body.FundCode == "" || body.Name == "" {
		c.JSON(400, gin.H{"error": "fund_code and name are required"})
		return
	}

	bankID, err := uuid.Parse(body.BankID)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid bank_id"})
		return
	}
	var bank models.Bank
	initializers.DB.First(&bank, "id = ?", bankID)
	if bank.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Bank not found"})
		return
	}

	currency := body.Currency
	if currency == "" {
		currency = "USD"
	}

	fund := models.SpecialFund{
		FundCode:    body.FundCode,
		Name:        body.Name,
		FundManager: body.FundManager,
		BankID:      bankID,
		Currency:    currency,
		Status:      helpers.StatusActive,
		Bank:        bank,
	}
	if err := initializers.DB.Create(&fund).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create special fund: " + err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "Special fund created successfully", "special_fund": fund})
}

// GetSpecialFundsHandler lists every special fund.
// @Summary      List special funds
// @Description  Returns every special fund with its custodian bank and subscriptions
// @Tags         special-funds
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/getspecialfunds [get]
func GetSpecialFundsHandler(c *gin.Context) {
	var funds []models.SpecialFund
	initializers.DB.Preload("Bank").Preload("Subscriptions.Portfolio").Order("name asc").Find(&funds)

	c.JSON(200, gin.H{"special_funds": funds})
}

// GetSpecialFundHandler returns a single special fund by id.
// @Summary      Get special fund
// @Description  Returns a single special fund with its custodian bank and subscriptions
// @Tags         special-funds
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Special Fund ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/getspecialfund/{id} [get]
func GetSpecialFundHandler(c *gin.Context) {
	fundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid special fund id"})
		return
	}

	var fund models.SpecialFund
	initializers.DB.Preload("Bank").Preload("Subscriptions.Portfolio").Preload("NAVEntries").
		First(&fund, "id = ?", fundID)
	if fund.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Special fund not found"})
		return
	}

	c.JSON(200, gin.H{"special_fund": fund})
}

// CreateSpecialFundSubscriptionHandler records a portfolio's own cost-basis
// lot in a special fund — the mirror of CreateFixedDepositHandler/
// CreateSukukHandler, against a pooled fund instead of a bank placement.
// @Summary      Create special fund subscription
// @Description  Records a portfolio's own subscription (cost-basis lot) in a special fund
// @Tags         special-funds
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{special_fund_id=string,portfolio_id=string,subscription_number=string,amount_subscribed=string,subscription_date=string,maturity_date=string,wht_rate_pct=string,client_share_percentage=string,sibk_share_percentage=string}  true  "Subscription details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/createspecialfundsubscription [post]
func CreateSpecialFundSubscriptionHandler(c *gin.Context) {
	var body struct {
		SpecialFundID      string `json:"special_fund_id"`
		PortfolioID        string `json:"portfolio_id"`
		SubscriptionNumber string `json:"subscription_number"`
		AmountSubscribed   string `json:"amount_subscribed"`
		SubscriptionDate   string `json:"subscription_date"`
		MaturityDate       string `json:"maturity_date"`
		WHTRatePct         string `json:"wht_rate_pct"`
		// Profit-split percentages (0-100, must sum to 100). Defaults to the
		// portfolio's configured split when both are omitted.
		ClientSharePercentage string `json:"client_share_percentage"`
		SIBKSharePercentage   string `json:"sibk_share_percentage"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Failed to read request body: " + err.Error()})
		return
	}

	fundID, err := uuid.Parse(body.SpecialFundID)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid special_fund_id"})
		return
	}
	var fund models.SpecialFund
	initializers.DB.First(&fund, "id = ?", fundID)
	if fund.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Special fund not found"})
		return
	}

	portfolioID, err := uuid.Parse(body.PortfolioID)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio_id"})
		return
	}
	var portfolio models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Portfolio not found"})
		return
	}

	if body.SubscriptionNumber == "" {
		c.JSON(400, gin.H{"error": "subscription_number is required"})
		return
	}

	amountSubscribed, err := decimal.NewFromString(body.AmountSubscribed)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid amount_subscribed"})
		return
	}

	subscriptionDate, err := time.Parse("2006-01-02", body.SubscriptionDate)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid subscription_date, expected format YYYY-MM-DD"})
		return
	}

	var maturityDate *time.Time
	if body.MaturityDate != "" {
		parsed, err := time.Parse("2006-01-02", body.MaturityDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid maturity_date, expected format YYYY-MM-DD"})
			return
		}
		maturityDate = &parsed
	}

	whtRatePct := decimal.Zero
	if body.WHTRatePct != "" {
		whtRatePct, err = decimal.NewFromString(body.WHTRatePct)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid wht_rate_pct"})
			return
		}
	}

	clientShare := portfolio.ClientSharePercentage
	sibkShare := portfolio.SIBKSharePercentage
	if body.ClientSharePercentage != "" || body.SIBKSharePercentage != "" {
		clientShare, err = decimal.NewFromString(body.ClientSharePercentage)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid client_share_percentage"})
			return
		}
		sibkShare, err = decimal.NewFromString(body.SIBKSharePercentage)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid sibk_share_percentage"})
			return
		}
	}
	if !clientShare.Add(sibkShare).Equal(decimal.NewFromInt(100)) {
		c.JSON(400, gin.H{"error": "client_share_percentage and sibk_share_percentage must sum to 100"})
		return
	}

	subscription := models.SpecialFundSubscription{
		SpecialFundID:         fundID,
		PortfolioID:           portfolioID,
		SubscriptionNumber:    body.SubscriptionNumber,
		AmountSubscribed:      amountSubscribed,
		SubscriptionDate:      subscriptionDate,
		MaturityDate:          maturityDate,
		ClientSharePercentage: clientShare,
		SIBKSharePercentage:   sibkShare,
		WHTRatePct:            whtRatePct,
		Status:                helpers.StatusActive,
		SpecialFund:           fund,
		Portfolio:             portfolio,
	}
	if err := initializers.DB.Create(&subscription).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create subscription: " + err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "Special fund subscription created successfully", "subscription": subscription})
}

// GetSpecialFundSubscriptionsHandler lists every special fund subscription.
// @Summary      List special fund subscriptions
// @Description  Returns every special fund subscription with its fund and portfolio
// @Tags         special-funds
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/getspecialfundsubscriptions [get]
func GetSpecialFundSubscriptionsHandler(c *gin.Context) {
	var subscriptions []models.SpecialFundSubscription
	initializers.DB.Preload("SpecialFund").Preload("Portfolio.Client").
		Order("subscription_date desc").Find(&subscriptions)

	c.JSON(200, gin.H{"subscriptions": subscriptions})
}

// GetSpecialFundSubscriptionHandler returns a single subscription by id.
// @Summary      Get special fund subscription
// @Description  Returns a single special fund subscription with its fund and portfolio
// @Tags         special-funds
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Subscription ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/getspecialfundsubscription/{id} [get]
func GetSpecialFundSubscriptionHandler(c *gin.Context) {
	subscriptionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid subscription id"})
		return
	}

	var subscription models.SpecialFundSubscription
	initializers.DB.Preload("SpecialFund").Preload("Portfolio.Client").First(&subscription, "id = ?", subscriptionID)
	if subscription.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Subscription not found"})
		return
	}

	c.JSON(200, gin.H{"subscription": subscription})
}

// GetSpecialFundSubscriptionAccrualsHandler lists every accrual recorded
// for a single subscription, with its matching custody fee attached.
// @Summary      List accruals for a special fund subscription
// @Description  Returns every NAV allocation recorded for a single subscription, most recent first, each with its matching custody fee attached
// @Tags         special-funds
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  string  true  "Subscription ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/specialfundsubscriptions/{id}/accruals [get]
func GetSpecialFundSubscriptionAccrualsHandler(c *gin.Context) {
	subscriptionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid subscription id"})
		return
	}

	var subscription models.SpecialFundSubscription
	initializers.DB.First(&subscription, "id = ?", subscriptionID)
	if subscription.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Subscription not found"})
		return
	}

	var accruals []models.SpecialFundAccrual
	initializers.DB.Where("subscription_id = ?", subscriptionID).Order("period_end desc").Find(&accruals)

	var fees []models.SpecialFundCustodyFee
	initializers.DB.Where("subscription_id = ?", subscriptionID).Find(&fees)
	feeByPeriodEnd := map[string]models.SpecialFundCustodyFee{}
	for _, fee := range fees {
		feeByPeriodEnd[fee.PeriodEnd.Format("2006-01-02")] = fee
	}

	type accrualWithCustodyFee struct {
		models.SpecialFundAccrual
		CustodyFee       *decimal.Decimal `json:"custody_fee,omitempty"`
		CustodyFeeStatus string           `json:"custody_fee_status,omitempty"`
	}
	result := make([]accrualWithCustodyFee, 0, len(accruals))
	for _, accrual := range accruals {
		row := accrualWithCustodyFee{SpecialFundAccrual: accrual}
		if fee, ok := feeByPeriodEnd[accrual.PeriodEnd.Format("2006-01-02")]; ok {
			amount := fee.TotalFee
			row.CustodyFee = &amount
			row.CustodyFeeStatus = fee.Status
		}
		result = append(result, row)
	}

	c.JSON(200, gin.H{"accruals": result})
}

// CreateSpecialFundNAVEntryHandler records one month's fund-wide NAV
// gain/loss — a manual input, since there's no formula to project it from.
// Recording the entry does not allocate it: call
// RunSpecialFundNAVAllocationHandler to split it across subscriptions once
// it's ready.
// @Summary      Record a special fund NAV entry
// @Description  Records one month's fund-wide NAV gain/(loss) for a special fund, ready to be allocated across subscriptions
// @Tags         special-funds
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string  true  "Special Fund ID"
// @Param        body  body  object{period_start=string,period_end=string,nav_gain_loss=string,notes=string}  true  "NAV entry details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/specialfunds/{id}/nav-entries [post]
func CreateSpecialFundNAVEntryHandler(c *gin.Context) {
	fundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid special fund id"})
		return
	}
	var fund models.SpecialFund
	initializers.DB.First(&fund, "id = ?", fundID)
	if fund.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Special fund not found"})
		return
	}

	var body struct {
		PeriodStart string `json:"period_start"`
		PeriodEnd   string `json:"period_end"`
		NAVGainLoss string `json:"nav_gain_loss"`
		Notes       string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Failed to read request body: " + err.Error()})
		return
	}

	periodStart, err := time.Parse("2006-01-02", body.PeriodStart)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid period_start, expected format YYYY-MM-DD"})
		return
	}
	periodEnd, err := time.Parse("2006-01-02", body.PeriodEnd)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid period_end, expected format YYYY-MM-DD"})
		return
	}
	if !periodEnd.After(periodStart) {
		c.JSON(400, gin.H{"error": "period_end must be after period_start"})
		return
	}

	navGainLoss, err := decimal.NewFromString(body.NAVGainLoss)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid nav_gain_loss"})
		return
	}

	entry := models.SpecialFundNAVEntry{
		SpecialFundID: fundID,
		PeriodStart:   periodStart,
		PeriodEnd:     periodEnd,
		NAVGainLoss:   navGainLoss,
		Notes:         body.Notes,
		SpecialFund:   fund,
	}
	if err := initializers.DB.Create(&entry).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to record NAV entry: " + err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "NAV entry recorded successfully", "nav_entry": entry})
}

// GetSpecialFundNAVEntriesHandler lists every NAV entry recorded for a fund.
// @Summary      List special fund NAV entries
// @Description  Returns every NAV entry recorded for a special fund, most recent first
// @Tags         special-funds
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  string  true  "Special Fund ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/specialfunds/{id}/nav-entries [get]
func GetSpecialFundNAVEntriesHandler(c *gin.Context) {
	fundID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid special fund id"})
		return
	}
	var fund models.SpecialFund
	initializers.DB.First(&fund, "id = ?", fundID)
	if fund.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Special fund not found"})
		return
	}

	var entries []models.SpecialFundNAVEntry
	initializers.DB.Where("special_fund_id = ?", fundID).Order("period_end desc").Find(&entries)

	c.JSON(200, gin.H{"nav_entries": entries})
}

// RunSpecialFundNAVAllocationHandler allocates one recorded NAV entry
// across every subscription active during its period, pro-rata by cost
// basis — see AllocateSpecialFundNAVEntry.
// @Summary      Allocate a special fund NAV entry
// @Description  Splits one recorded NAV gain/(loss) across every subscription active during its period, pro-rata by cost basis, and posts the resulting journal entries
// @Tags         special-funds
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  string  true  "NAV Entry ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /api/specialfunds/nav-entries/{id}/allocate [post]
func RunSpecialFundNAVAllocationHandler(c *gin.Context) {
	entryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid NAV entry id"})
		return
	}

	var entry models.SpecialFundNAVEntry
	initializers.DB.First(&entry, "id = ?", entryID)
	if entry.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "NAV entry not found"})
		return
	}

	results, err := AllocateSpecialFundNAVEntry(entry)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message":     "NAV entry allocated successfully",
		"allocations": results,
	})
}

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

// CreatePortfolioChargeHandler sets a fee, charge, or tax on a client's portfolio.
// CreatePortfolioChargeHandler sets a fee, charge, or tax on a client's portfolio.
// @Summary      Create portfolio charge
// @Description  Sets a fee, charge, or tax on a client's portfolio (fixed amount or percentage)
// @Tags         portfolio-charges
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        body  body      object{charge_type=string,name=string,description=string,calculation_method=string,rate=string,amount=string,currency=string,frequency=string,effective_date=string,end_date=string}  true  "Charge details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/portfolios/{id}/charges [post]
func CreatePortfolioChargeHandler(c *gin.Context) {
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

	var body struct {
		ChargeType        string `json:"charge_type"`
		Name              string `json:"name"`
		Description       string `json:"description"`
		CalculationMethod string `json:"calculation_method"`
		Rate              string `json:"rate"`
		Amount            string `json:"amount"`
		Currency          string `json:"currency"`
		Frequency         string `json:"frequency"`
		EffectiveDate     string `json:"effective_date"`
		EndDate           string `json:"end_date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Failed to read request body: " + err.Error()})
		return
	}

	chargeType := helpers.ChargeType(body.ChargeType)
	switch chargeType {
	case helpers.ChargeTypeFee, helpers.ChargeTypeCharge, helpers.ChargeTypeTax:
	default:
		c.JSON(400, gin.H{"error": "charge_type must be one of FEE, CHARGE, TAX"})
		return
	}

	if body.Name == "" {
		c.JSON(400, gin.H{"error": "name is required"})
		return
	}

	calculationMethod := helpers.ChargeCalculationMethod(body.CalculationMethod)
	var rate, amount decimal.Decimal
	switch calculationMethod {
	case helpers.ChargeCalculationPercentage:
		rate, err = decimal.NewFromString(body.Rate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid rate"})
			return
		}
	case helpers.ChargeCalculationFixed:
		amount, err = decimal.NewFromString(body.Amount)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid amount"})
			return
		}
	default:
		c.JSON(400, gin.H{"error": "calculation_method must be FIXED or PERCENTAGE"})
		return
	}

	frequency := helpers.ChargeFrequency(body.Frequency)
	if frequency == "" {
		frequency = helpers.ChargeFrequencyMonthly
	}

	if body.EffectiveDate == "" {
		c.JSON(400, gin.H{"error": "effective_date is required"})
		return
	}
	effectiveDate, err := time.Parse("2006-01-02", body.EffectiveDate)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid effective_date, expected format YYYY-MM-DD"})
		return
	}

	var endDate *time.Time
	if body.EndDate != "" {
		parsed, err := time.Parse("2006-01-02", body.EndDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid end_date, expected format YYYY-MM-DD"})
			return
		}
		endDate = &parsed
	}

	currency := body.Currency
	if currency == "" {
		currency = portfolio.BaseCurrency
	}

	charge := models.PortfolioCharge{
		PortfolioID:       portfolioID,
		ChargeType:        chargeType,
		Name:              body.Name,
		Description:       body.Description,
		CalculationMethod: calculationMethod,
		Rate:              rate,
		Amount:            amount,
		Currency:          currency,
		Frequency:         frequency,
		EffectiveDate:     effectiveDate,
		EndDate:           endDate,
		Status:            helpers.ChargeStatusActive,
	}

	if err := initializers.DB.Create(&charge).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create portfolio charge: " + err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"message": "Portfolio charge created successfully",
		"charge":  charge,
	})
}

// GetPortfolioChargesHandler lists every fee/charge/tax configured on a portfolio.
// GetPortfolioChargesHandler lists every fee/charge/tax configured on a portfolio.
// @Summary      List portfolio charges
// @Description  Returns every fee, charge, and tax configured on a portfolio
// @Tags         portfolio-charges
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Portfolio ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Router       /api/portfolios/{id}/charges [get]
func GetPortfolioChargesHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid portfolio id"})
		return
	}

	var charges []models.PortfolioCharge
	initializers.DB.Where("portfolio_id = ?", portfolioID).Find(&charges)

	c.JSON(200, gin.H{"charges": charges})
}

// GetPortfolioChargeHandler returns a single charge by id.
// GetPortfolioChargeHandler returns a single charge by id.
// @Summary      Get portfolio charge
// @Description  Returns a single fee/charge/tax by id
// @Tags         portfolio-charges
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Charge ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/charges/{id} [get]
func GetPortfolioChargeHandler(c *gin.Context) {
	chargeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid charge id"})
		return
	}

	var charge models.PortfolioCharge
	initializers.DB.Preload("Portfolio").First(&charge, "id = ?", chargeID)
	if charge.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Charge not found"})
		return
	}

	c.JSON(200, gin.H{"charge": charge})
}

// UpdatePortfolioChargeHandler updates an existing fee/charge/tax.
// UpdatePortfolioChargeHandler updates an existing fee/charge/tax.
// @Summary      Update portfolio charge
// @Description  Updates one or more fields on an existing fee/charge/tax
// @Tags         portfolio-charges
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Charge ID"
// @Param        body  body      object{name=string,description=string,calculation_method=string,rate=string,amount=string,currency=string,frequency=string,end_date=string,status=string}  true  "Fields to update"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/charges/{id} [put]
func UpdatePortfolioChargeHandler(c *gin.Context) {
	chargeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid charge id"})
		return
	}

	var charge models.PortfolioCharge
	initializers.DB.First(&charge, "id = ?", chargeID)
	if charge.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Charge not found"})
		return
	}

	var body struct {
		Name              string `json:"name"`
		Description       string `json:"description"`
		CalculationMethod string `json:"calculation_method"`
		Rate              string `json:"rate"`
		Amount            string `json:"amount"`
		Currency          string `json:"currency"`
		Frequency         string `json:"frequency"`
		EndDate           string `json:"end_date"`
		Status            string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Failed to read request body: " + err.Error()})
		return
	}

	updates := map[string]any{}
	if body.Name != "" {
		updates["name"] = body.Name
	}
	if body.Description != "" {
		updates["description"] = body.Description
	}
	if body.CalculationMethod != "" {
		method := helpers.ChargeCalculationMethod(body.CalculationMethod)
		if method != helpers.ChargeCalculationFixed && method != helpers.ChargeCalculationPercentage {
			c.JSON(400, gin.H{"error": "calculation_method must be FIXED or PERCENTAGE"})
			return
		}
		updates["calculation_method"] = method
	}
	if body.Rate != "" {
		rate, err := decimal.NewFromString(body.Rate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid rate"})
			return
		}
		updates["rate"] = rate
	}
	if body.Amount != "" {
		amount, err := decimal.NewFromString(body.Amount)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid amount"})
			return
		}
		updates["amount"] = amount
	}
	if body.Currency != "" {
		updates["currency"] = body.Currency
	}
	if body.Frequency != "" {
		updates["frequency"] = helpers.ChargeFrequency(body.Frequency)
	}
	if body.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", body.EndDate)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid end_date, expected format YYYY-MM-DD"})
			return
		}
		updates["end_date"] = endDate
	}
	if body.Status != "" {
		status := helpers.ChargeStatus(body.Status)
		if status != helpers.ChargeStatusActive && status != helpers.ChargeStatusInactive {
			c.JSON(400, gin.H{"error": "status must be ACTIVE or INACTIVE"})
			return
		}
		updates["status"] = status
	}

	if len(updates) == 0 {
		c.JSON(400, gin.H{"error": "No fields provided to update"})
		return
	}

	if err := initializers.DB.Model(&charge).Updates(updates).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update charge: " + err.Error()})
		return
	}

	initializers.DB.First(&charge, "id = ?", chargeID)

	c.JSON(200, gin.H{
		"message": "Portfolio charge updated successfully",
		"charge":  charge,
	})
}

// DeletePortfolioChargeHandler soft-deletes a fee/charge/tax.
// DeletePortfolioChargeHandler soft-deletes a fee/charge/tax.
// @Summary      Delete portfolio charge
// @Description  Soft-deletes a fee/charge/tax
// @Tags         portfolio-charges
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Charge ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Failure      500  {object}  map[string]any
// @Router       /api/charges/{id} [delete]
func DeletePortfolioChargeHandler(c *gin.Context) {
	chargeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid charge id"})
		return
	}

	var charge models.PortfolioCharge
	initializers.DB.First(&charge, "id = ?", chargeID)
	if charge.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Charge not found"})
		return
	}

	if err := initializers.DB.Delete(&charge).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete charge: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Portfolio charge deleted successfully"})
}

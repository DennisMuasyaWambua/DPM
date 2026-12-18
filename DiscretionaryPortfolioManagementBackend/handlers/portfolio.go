package handlers

import (
	"fmt"
	"time"

	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// CreatePortfolioHandler creates a new portfolio for a client.
// @Summary      Create portfolio
// @Description  Creates a new portfolio under a client, with an optional client/SIBK profit-split
// @Tags         portfolios
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object{client_id=string,custodian_bank_id=string,portfolio_code=string,name=string,base_currency=string,inception_date=string,valuation_frequency=string,accounting_basis=string,client_share_percentage=string,sibk_share_percentage=string}  true  "Portfolio details"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/createportfolio [post]
func CreatePortfolioHandler(c *gin.Context) {
	var body struct {
		ClientID           string `json:"client_id"`
		CustodianBankID    string `json:"custodian_bank_id"`
		PortfolioCode      string `json:"portfolio_code"`
		Name               string `json:"name"`
		BaseCurrency       string `json:"base_currency"`
		InceptionDate      string `json:"inception_date"`
		ValuationFrequency string `json:"valuation_frequency"`
		AccountingBasis    string `json:"accounting_basis"`
		// Default profit-split percentages (0-100, must sum to 100) for fixed
		// deposits under this portfolio. Default to 100/0 when omitted.
		ClientSharePercentage string `json:"client_share_percentage"`
		SIBKSharePercentage   string `json:"sibk_share_percentage"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}

	clientID, err := uuid.Parse(body.ClientID)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid client_id",
		})
		return
	}

	// confirm the client exists
	var client models.Client
	initializers.DB.First(&client, "client_id = ?", clientID)
	if client.ClientID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Client not found",
		})
		return
	}

	fmt.Printf("Client Object: %+v\n", client)

	custodianBankID, err := uuid.Parse(body.CustodianBankID)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid custodian_bank_id",
		})
		return
	}

	// confirm the custodian bank exists
	var custodianBank models.Bank
	initializers.DB.First(&custodianBank, "id = ?", custodianBankID)
	if custodianBank.ID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Custodian bank not found",
		})
		return
	}

	inceptionDate, err := time.Parse("2006-01-02", body.InceptionDate)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid inception_date, expected format YYYY-MM-DD",
		})
		return
	}

	portfolio := models.Portfolio{
		ClientID:        clientID,
		CustodianBankID: custodianBankID,
		PortfolioCode:   body.PortfolioCode,
		Name:            body.Name,
		Client: 		 client,
		CustodianBank:   custodianBank,
		InceptionDate:   inceptionDate,
	}

	if body.BaseCurrency != "" {
		portfolio.BaseCurrency = body.BaseCurrency
	}
	if body.ValuationFrequency != "" {
		portfolio.ValuationFrequency = body.ValuationFrequency
	}
	if body.AccountingBasis != "" {
		portfolio.AccountingBasis = body.AccountingBasis
	}

	if body.ClientSharePercentage != "" || body.SIBKSharePercentage != "" {
		clientShare, err := decimal.NewFromString(body.ClientSharePercentage)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid client_share_percentage"})
			return
		}
		sibkShare, err := decimal.NewFromString(body.SIBKSharePercentage)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid sibk_share_percentage"})
			return
		}
		if !clientShare.Add(sibkShare).Equal(decimal.NewFromInt(100)) {
			c.JSON(400, gin.H{"error": "client_share_percentage and sibk_share_percentage must sum to 100"})
			return
		}
		portfolio.ClientSharePercentage = clientShare
		portfolio.SIBKSharePercentage = sibkShare
	}

	result := initializers.DB.Create(&portfolio)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create portfolio",
		})
		return
	}

	c.JSON(201, gin.H{
		"message":   "Portfolio created successfully",
		"portfolio": portfolio,
	})
}

// UpdatePortfolioHandler updates an existing portfolio.
// @Summary      Update portfolio
// @Description  Updates one or more fields on an existing portfolio, including its client/SIBK profit-split
// @Tags         portfolios
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string  true  "Portfolio ID"
// @Param        body  body      object{name=string,custodian_bank_id=string,base_currency=string,valuation_frequency=string,accounting_basis=string,status=string,client_share_percentage=string,sibk_share_percentage=string}  true  "Fields to update"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  map[string]any
// @Failure      404   {object}  map[string]any
// @Failure      500   {object}  map[string]any
// @Router       /api/updateportfolio/{id} [put]
func UpdatePortfolioHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid portfolio id",
		})
		return
	}

	var portfolio models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Portfolio not found",
		})
		return
	}

	var body struct {
		Name               string `json:"name"`
		CustodianBankID    string `json:"custodian_bank_id"`
		BaseCurrency       string `json:"base_currency"`
		ValuationFrequency string `json:"valuation_frequency"`
		AccountingBasis    string `json:"accounting_basis"`
		Status             string `json:"status"`
		ClientSharePercentage string `json:"client_share_percentage"`
		SIBKSharePercentage   string `json:"sibk_share_percentage"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}

	updates := map[string]interface{}{}
	if body.Name != "" {
		updates["name"] = body.Name
	}
	if body.CustodianBankID != "" {
		custodianBankID, err := uuid.Parse(body.CustodianBankID)
		if err != nil {
			c.JSON(400, gin.H{
				"error": "Invalid custodian_bank_id",
			})
			return
		}

		var custodianBank models.Bank
		initializers.DB.First(&custodianBank, "id = ?", custodianBankID)
		if custodianBank.ID == uuid.Nil {
			c.JSON(404, gin.H{
				"error": "Custodian bank not found",
			})
			return
		}

		updates["custodian_bank_id"] = custodianBankID
	}
	if body.BaseCurrency != "" {
		updates["base_currency"] = body.BaseCurrency
	}
	if body.ValuationFrequency != "" {
		updates["valuation_frequency"] = body.ValuationFrequency
	}
	if body.AccountingBasis != "" {
		updates["accounting_basis"] = body.AccountingBasis
	}
	if body.Status != "" {
		updates["status"] = body.Status
	}
	if body.ClientSharePercentage != "" || body.SIBKSharePercentage != "" {
		clientShare := portfolio.ClientSharePercentage
		sibkShare := portfolio.SIBKSharePercentage
		if body.ClientSharePercentage != "" {
			parsed, err := decimal.NewFromString(body.ClientSharePercentage)
			if err != nil {
				c.JSON(400, gin.H{"error": "Invalid client_share_percentage"})
				return
			}
			clientShare = parsed
		}
		if body.SIBKSharePercentage != "" {
			parsed, err := decimal.NewFromString(body.SIBKSharePercentage)
			if err != nil {
				c.JSON(400, gin.H{"error": "Invalid sibk_share_percentage"})
				return
			}
			sibkShare = parsed
		}
		if !clientShare.Add(sibkShare).Equal(decimal.NewFromInt(100)) {
			c.JSON(400, gin.H{"error": "client_share_percentage and sibk_share_percentage must sum to 100"})
			return
		}
		updates["client_share_percentage"] = clientShare
		updates["sibk_share_percentage"] = sibkShare
	}

	if len(updates) == 0 {
		c.JSON(400, gin.H{
			"error": "No fields provided to update",
		})
		return
	}

	result := initializers.DB.Model(&portfolio).Updates(updates)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to update portfolio: " + result.Error.Error(),
		})
		return
	}

	if _, ok := updates["client_share_percentage"]; ok {
		initializers.DB.Model(&models.FixedDeposit{}).Where("portfolio_id = ?", portfolioID).Updates(map[string]interface{}{
			"client_share_percentage": updates["client_share_percentage"],
			"sibk_share_percentage":   updates["sibk_share_percentage"],
		})
	}

	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)

	c.JSON(200, gin.H{
		"message":   "Portfolio updated successfully",
		"portfolio": portfolio,
	})
}

// GetPortfoliosHandler lists all portfolios.
// @Summary      List portfolios
// @Description  Returns every portfolio with its client and custodian bank
// @Tags         portfolios
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/getportfolios [get]
func GetPortfoliosHandler(c *gin.Context) {
	var portfolios []models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").Find(&portfolios)

	c.JSON(200, gin.H{
		"portfolios": portfolios,
	})
}

// GetPortfolioHandler returns a single portfolio by id.
// @Summary      Get portfolio
// @Description  Returns a single portfolio with its client and custodian bank
// @Tags         portfolios
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Portfolio ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/getportfolio/{id} [get]
func GetPortfolioHandler(c *gin.Context) {
	portfolioID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid portfolio id",
		})
		return
	}

	var portfolio models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)
	if portfolio.ID == uuid.Nil {
		c.JSON(404, gin.H{
			"error": "Portfolio not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"portfolio": portfolio,
	})
}
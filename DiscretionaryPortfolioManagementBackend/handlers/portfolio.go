package handlers

import (
	"fmt"
	"time"

	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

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

	initializers.DB.Preload("Client").Preload("CustodianBank").First(&portfolio, "id = ?", portfolioID)

	c.JSON(200, gin.H{
		"message":   "Portfolio updated successfully",
		"portfolio": portfolio,
	})
}

func GetPortfoliosHandler(c *gin.Context) {
	var portfolios []models.Portfolio
	initializers.DB.Preload("Client").Preload("CustodianBank").Find(&portfolios)

	c.JSON(200, gin.H{
		"portfolios": portfolios,
	})
}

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
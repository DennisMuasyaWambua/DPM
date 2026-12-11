package handlers

import (
	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateChartOfAccountHandler(c *gin.Context) {
	var body struct {
		AccountCode      string `json:"account_code"`
		AccountName      string `json:"account_name"`
		Description      string `json:"description"`
		AccountType      string `json:"account_type"`
		Level            string `json:"level"`
		Statement        string `json:"statement"`
		ParentAccountID  string `json:"parent_account_id"`
		IsHeaderAccount  bool   `json:"is_header_account"`
		IsPostingAllowed *bool  `json:"is_posting_allowed"`
		NormalBalance    string `json:"normal_balance"`
		Currency         string `json:"currency"`
		WorkbookLine     string `json:"workbook_line"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read request body: " + err.Error(),
		})
		return
	}

	if body.AccountCode == "" || body.AccountName == "" {
		c.JSON(400, gin.H{
			"error": "account_code and account_name are required",
		})
		return
	}

	accountType := helpers.AccountType(body.AccountType)
	switch accountType {
	case helpers.AccountAsset, helpers.AccountLiability, helpers.AccountEquity, helpers.AccountIncome, helpers.AccountExpense:
	default:
		c.JSON(400, gin.H{
			"error": "Invalid account_type. Must be one of ASSET, LIABILITY, EQUITY, INCOME, EXPENSE",
		})
		return
	}

	level := helpers.AccountLevel(body.Level)
	switch level {
	case helpers.LevelClass, helpers.LevelGroup, helpers.LevelAccount:
	default:
		c.JSON(400, gin.H{
			"error": "Invalid level. Must be one of Class, Group, Account",
		})
		return
	}

	statement := helpers.FinancialStatement(body.Statement)
	switch statement {
	case helpers.StatementBalanceSheet, helpers.StatementIncomeStatement:
	default:
		c.JSON(400, gin.H{
			"error": "Invalid statement. Must be one of BS, IS",
		})
		return
	}

	normalBalance := helpers.NormalBalance(body.NormalBalance)
	switch normalBalance {
	case helpers.NormalBalanceDebit, helpers.NormalBalanceCredit:
	default:
		c.JSON(400, gin.H{
			"error": "Invalid normal_balance. Must be one of Dr, Cr",
		})
		return
	}

	chartOfAccount := models.ChartOfAccount{
		AccountCode:   body.AccountCode,
		AccountName:   body.AccountName,
		Description:   body.Description,
		AccountType:   accountType,
		Level:         level,
		Statement:     statement,
		NormalBalance: normalBalance,
		Currency:      body.Currency,
		WorkbookLine:  body.WorkbookLine,
	}

	// Class/Group accounts are headers by default (no direct postings);
	// Account-level entries are postable leaves unless told otherwise.
	if body.Level == string(helpers.LevelClass) || body.Level == string(helpers.LevelGroup) {
		chartOfAccount.IsHeaderAccount = true
		chartOfAccount.IsPostingAllowed = false
	} else {
		chartOfAccount.IsPostingAllowed = true
	}
	if body.IsHeaderAccount {
		chartOfAccount.IsHeaderAccount = true
	}
	if body.IsPostingAllowed != nil {
		chartOfAccount.IsPostingAllowed = *body.IsPostingAllowed
	}

	if body.ParentAccountID != "" {
		parentAccountID, err := uuid.Parse(body.ParentAccountID)
		if err != nil {
			c.JSON(400, gin.H{
				"error": "Invalid parent_account_id",
			})
			return
		}

		var parentAccount models.ChartOfAccount
		initializers.DB.First(&parentAccount, "id = ?", parentAccountID)
		if parentAccount.ID == uuid.Nil {
			c.JSON(404, gin.H{
				"error": "Parent account not found",
			})
			return
		}

		chartOfAccount.ParentAccountID = &parentAccountID
	}

	result := initializers.DB.Create(&chartOfAccount)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create chart of account: " + result.Error.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message":          "Chart of account created successfully",
		"chart_of_account": chartOfAccount,
	})
}

func GetChartOfAccountsHandler(c *gin.Context) {
	var chartOfAccounts []models.ChartOfAccount
	initializers.DB.Order("account_code asc").Find(&chartOfAccounts)

	c.JSON(200, gin.H{
		"chart_of_accounts": chartOfAccounts,
	})
}

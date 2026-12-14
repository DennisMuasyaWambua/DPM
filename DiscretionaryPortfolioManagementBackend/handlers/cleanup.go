package handlers

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ClearAccountingDataHandler(c *gin.Context) {
	// Clear journal lines first (foreign key dependency)
	if err := initializers.DB.Exec("DELETE FROM journal_lines").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear journal lines", "details": err.Error()})
		return
	}

	// Clear journal entries
	if err := initializers.DB.Exec("DELETE FROM journal_entries").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear journal entries", "details": err.Error()})
		return
	}

	// Clear accruals
	if err := initializers.DB.Exec("DELETE FROM fixed_deposit_accruals").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear accruals", "details": err.Error()})
		return
	}

	// Clear fixed deposit transactions (placements/payouts)
	if err := initializers.DB.Exec("DELETE FROM fixed_deposit_transactions").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear fixed deposit transactions", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Accounting data cleared successfully",
		"cleared": []string{
			"Journal entries and lines",
			"Accrual records",
			"Fixed deposit transactions/placements",
		},
	})
}

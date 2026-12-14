package handlers

import (
	"DiscretionaryPortfolioManagementBackend/initializers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GetJournalEntriesHandler lists every journal entry with its journal lines.
// @Summary      List journal entries
// @Description  Returns every journal entry with its journal lines and accounts, most recent first
// @Tags         journal
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/journalentries [get]
func GetJournalEntriesHandler(c *gin.Context) {
	var entries []models.JournalEntry
	initializers.DB.Preload("Lines.Account").Order("entry_date desc").Find(&entries)

	c.JSON(200, gin.H{"journal_entries": entries})
}

// GetJournalEntryHandler returns a single journal entry with its journal lines.
// @Summary      Get journal entry
// @Description  Returns a single journal entry with its journal lines and accounts
// @Tags         journal
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Journal Entry ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/journalentries/{id} [get]
func GetJournalEntryHandler(c *gin.Context) {
	entryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid journal entry id"})
		return
	}

	var entry models.JournalEntry
	initializers.DB.Preload("Lines.Account").First(&entry, "id = ?", entryID)
	if entry.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Journal entry not found"})
		return
	}

	c.JSON(200, gin.H{"journal_entry": entry})
}

// GetJournalLinesHandler lists every journal line across all journal entries.
// @Summary      List journal lines
// @Description  Returns every journal line across all journal entries, with its account and parent entry
// @Tags         journal
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]any
// @Router       /api/journallines [get]
func GetJournalLinesHandler(c *gin.Context) {
	var lines []models.JournalLine
	initializers.DB.Preload("Account").Order("created_at desc").Find(&lines)

	c.JSON(200, gin.H{"journal_lines": lines})
}

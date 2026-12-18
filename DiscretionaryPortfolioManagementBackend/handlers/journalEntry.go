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

// GetJournalEntrySourceHandler resolves a journal entry's source_type/source_id
// into the underlying record that caused it to be posted, so accountants can
// see the posting behind a figure (e.g. the accrual's principal/rate/day count
// behind an ACCRUAL entry, or the fixed deposit transaction and SIBK split
// behind a FIXED_DEPOSIT payout entry).
// @Summary      Get the source record behind a journal entry
// @Description  Resolves source_type/source_id into the underlying accrual, fixed deposit transaction, or opening balance import that generated the entry
// @Tags         journal
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "Journal Entry ID"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  map[string]any
// @Failure      404  {object}  map[string]any
// @Router       /api/journalentries/{id}/source [get]
func GetJournalEntrySourceHandler(c *gin.Context) {
	entryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid journal entry id"})
		return
	}

	var entry models.JournalEntry
	initializers.DB.First(&entry, "id = ?", entryID)
	if entry.ID == uuid.Nil {
		c.JSON(404, gin.H{"error": "Journal entry not found"})
		return
	}

	if entry.SourceID == nil {
		c.JSON(200, gin.H{"source_type": entry.SourceType, "source_id": nil, "source": nil})
		return
	}

	var source any
	var clearedAccruals []models.FixedDepositAccrual
	switch entry.SourceType {
	case "ACCRUAL":
		var accrual models.FixedDepositAccrual
		initializers.DB.Preload("FixedDeposit.Portfolio.Client").Preload("FixedDeposit.Bank").
			First(&accrual, "id = ?", *entry.SourceID)
		if accrual.ID == uuid.Nil {
			c.JSON(404, gin.H{"error": "Source accrual not found"})
			return
		}
		source = accrual
	case "FIXED_DEPOSIT":
		var transaction models.FixedDepositTransaction
		initializers.DB.Preload("FixedDeposit.Portfolio.Client").Preload("FixedDeposit.Bank").
			First(&transaction, "id = ?", *entry.SourceID)
		if transaction.ID == uuid.Nil {
			c.JSON(404, gin.H{"error": "Source transaction not found"})
			return
		}
		source = transaction

		// For a profit payout, trace back to the exact accrual rows it cleared.
		initializers.DB.Where("payout_transaction_id = ?", transaction.ID).
			Order("period_end asc").Find(&clearedAccruals)
	case "OPENING_BALANCE":
		var importBatch models.OpeningBalanceImport
		initializers.DB.Preload("Portfolio.Client").First(&importBatch, "id = ?", *entry.SourceID)
		if importBatch.ID == uuid.Nil {
			c.JSON(404, gin.H{"error": "Source opening balance import not found"})
			return
		}
		source = importBatch
	default:
		c.JSON(200, gin.H{"source_type": entry.SourceType, "source_id": entry.SourceID, "source": nil, "message": "No drill-down available for this source type"})
		return
	}

	c.JSON(200, gin.H{"source_type": entry.SourceType, "source_id": entry.SourceID, "source": source, "cleared_accruals": clearedAccruals})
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
	// Order by the parent entry first so an entry's debit/credit lines always
	// stay adjacent: lines share a created_at with their siblings (same
	// insert) but not across entries, and a bulk run (e.g. RunAccrualsForAllHandler)
	// posts many entries close enough together that created_at alone ties and
	// lets Postgres interleave lines from unrelated entries.
	initializers.DB.Joins("JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id").
		Select("journal_lines.*").
		Preload("Account").
		Order("journal_entries.created_at DESC, journal_lines.journal_entry_id, journal_lines.created_at ASC").
		Find(&lines)

	c.JSON(200, gin.H{"journal_lines": lines})
}

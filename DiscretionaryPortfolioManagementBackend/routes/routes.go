package routes

import (
	"DiscretionaryPortfolioManagementBackend/handlers"
	"DiscretionaryPortfolioManagementBackend/middlewares"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(incoming gin.IRoutes) {
	incoming.POST("/signup", handlers.SignUpHandler)
	incoming.POST("/login", handlers.LoginHandler)
}

func ClientOperationsRoutes(incoming gin.IRoutes) {
	incoming.Use(middlewares.AuthenticationMiddleware)	
	incoming.POST("/createclient", handlers.CreateClientHandler)
	incoming.GET("/getclients", handlers.GetClientsHandler)
	incoming.GET("/getclient/:id", handlers.GetClientHandler)
	incoming.PUT("/updateclient/:id", handlers.UpdateClientHandler)

	incoming.POST("/createportfolio", handlers.CreatePortfolioHandler)
	incoming.GET("/getportfolios", handlers.GetPortfoliosHandler)
	incoming.GET("/getportfolio/:id", handlers.GetPortfolioHandler)
	incoming.PUT("/updateportfolio/:id", handlers.UpdatePortfolioHandler)

	incoming.POST("/createfixeddeposit", handlers.CreateFixedDepositHandler)
	incoming.GET("/getfixeddeposits", handlers.GetFixedDepositsHandler)
	incoming.GET("/getfixeddeposit/:id", handlers.GetFixedDepositHandler)
	incoming.POST("/createbank", handlers.CreateBankHandler)
	incoming.GET("/getbanks", handlers.GetBanksHandler)
	incoming.PUT("/updatebank/:id", handlers.UpdateBankHandler)

	incoming.POST("/createchartofaccount", handlers.CreateChartOfAccountHandler)
	incoming.GET("/getchartofaccounts", handlers.GetChartOfAccountsHandler)

	incoming.POST("/fixeddeposits/:id/accrue", handlers.RunAccrualHandler)
	incoming.GET("/fixeddeposits/:id/accruals", handlers.GetFixedDepositAccrualsHandler)
	incoming.GET("/accruals", handlers.GetAllAccrualsHandler)
	incoming.POST("/accruals/run", handlers.RunAccrualsForAllHandler)
	incoming.POST("/fixeddeposits/:id/payout", handlers.RunPayoutHandler)
	incoming.POST("/payouts/run", handlers.RunPayoutsForAllHandler)
	incoming.POST("/fixeddeposits/:id/profit/receive", handlers.ReceiveProfitHandler)

	incoming.GET("/openingbalances/template", handlers.DownloadOpeningBalanceTemplateHandler)
	incoming.POST("/portfolios/:id/openingbalances/preview", handlers.PreviewOpeningBalancesHandler)
	incoming.POST("/portfolios/:id/openingbalances", handlers.UploadOpeningBalancesHandler)
	incoming.GET("/openingbalancelines/template", handlers.DownloadOpeningBalanceLinesTemplateHandler)
	incoming.POST("/portfolios/:id/openingbalancelines/preview", handlers.PreviewOpeningBalanceLinesHandler)
	incoming.POST("/portfolios/:id/openingbalancelines", handlers.UploadOpeningBalanceLinesHandler)

	incoming.GET("/journalentries", handlers.GetJournalEntriesHandler)
	incoming.GET("/journalentries/:id", handlers.GetJournalEntryHandler)
	incoming.GET("/journalentries/:id/source", handlers.GetJournalEntrySourceHandler)
	incoming.GET("/journallines", handlers.GetJournalLinesHandler)
	incoming.GET("/funds/client-sibk-split", handlers.GetClientSIBKFundsHandler)

	incoming.GET("/accountingperiods", handlers.GetAccountingPeriodsHandler)
	incoming.GET("/balancesheet", handlers.GetBalanceSheetHandler)
	incoming.GET("/profitandloss", handlers.GetProfitAndLossHandler)
	incoming.GET("/cashflowstatement", handlers.GetCashFlowStatementHandler)

	incoming.POST("/portfolios/:id/charges", handlers.CreatePortfolioChargeHandler)
	incoming.GET("/portfolios/:id/charges", handlers.GetPortfolioChargesHandler)
	incoming.GET("/charges/:id", handlers.GetPortfolioChargeHandler)
	incoming.PUT("/charges/:id", handlers.UpdatePortfolioChargeHandler)
	incoming.DELETE("/charges/:id", handlers.DeletePortfolioChargeHandler)

	incoming.POST("/admin/clear-accounting", handlers.ClearAccountingDataHandler)
}

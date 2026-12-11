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
	incoming.POST("/createbank", handlers.CreateBankHandler)
	incoming.GET("/getbanks", handlers.GetBanksHandler)

	incoming.POST("/createchartofaccount", handlers.CreateChartOfAccountHandler)
	incoming.GET("/getchartofaccounts", handlers.GetChartOfAccountsHandler)

	incoming.POST("/fixeddeposits/:id/accrue", handlers.RunAccrualHandler)
	incoming.POST("/accruals/run", handlers.RunAccrualsForAllHandler)
	incoming.POST("/fixeddeposits/:id/payout", handlers.RunPayoutHandler)
	incoming.POST("/payouts/run", handlers.RunPayoutsForAllHandler)

	incoming.GET("/openingbalances/template", handlers.DownloadOpeningBalanceTemplateHandler)
	incoming.POST("/portfolios/:id/openingbalances", handlers.UploadOpeningBalancesHandler)

}

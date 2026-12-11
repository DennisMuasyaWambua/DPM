package initializers

import (
	"log"

	"DiscretionaryPortfolioManagementBackend/helpers"
	"DiscretionaryPortfolioManagementBackend/models"

	"github.com/google/uuid"
)

type chartOfAccountSeed struct {
	Code         string
	Name         string
	Level        helpers.AccountLevel
	NormalBal    helpers.NormalBalance
	Statement    helpers.FinancialStatement
	WorkbookLine string
	Notes        string
}

// chartOfAccountsSeedData mirrors "Chart of Accounts.xlsx" (Account Details sheet).
var chartOfAccountsSeedData = []chartOfAccountSeed{
	{Code: "1000", Name: "ASSETS", Level: helpers.LevelClass, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "1100", Name: "Cash & Bank — Custody Accounts", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "1110", Name: "BOA Custody Account — KES", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "BOA Custody Account-KES", Notes: ""},
	{Code: "1120", Name: "BOA Custody Account — USD", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "BOA Custody Account-USD", Notes: ""},
	{Code: "1130", Name: "Absa Custody Account — KES (CR0012A)", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Absa Custody Services KES - CR0012A", Notes: ""},
	{Code: "1140", Name: "Absa Custody Account — USD (CR0012A)", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Absa Custody Services USD - CR0012A", Notes: "Profit received (net of WHT at source) is credited here monthly"},
	{Code: "1190", Name: "Cash — SIBK Office Account", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "Receives SIBK profit-share transferred out of custody"},
	{Code: "1200", Name: "Investments", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "1210", Name: "Wakala Fixed Deposit — BOA", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Wakala Fixed Deposit Account-BOA", Notes: "One account per placement bank"},
	{Code: "1220", Name: "Wakala Fixed Deposit — Absa", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Wakala Fixed Deposit Account-ABSA", Notes: "One account per placement bank"},
	{Code: "1230", Name: "Sukuk Investments", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "One account per placement bank"},
	{Code: "1240", Name: "Unit Trust (Special Fund) Investments", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "One account per placement bank"},
	{Code: "1250", Name: "Private Financing Receivable", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "One account per placement bank"},
	{Code: "1260", Name: "Investment Property", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Investment Property", Notes: "One account per placement bank"},
	{Code: "1300", Name: "Receivables & Other Assets", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "1310", Name: "Accrued Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Accrued Income", Notes: "Profit accrued, net of WHT at source, not yet received"},
	{Code: "1320", Name: "Accounts Receivable", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Accounts Receivable", Notes: ""},
	{Code: "1330", Name: "Rent Receivable", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "New"},
	{Code: "1390", Name: "Suspense Account", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Suspense a/c (Balance Sheet)", Notes: "Must clear to zero at month-end"},
	{Code: "2000", Name: "LIABILITIES", Level: helpers.LevelClass, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "2100", Name: "Client Trust Funds", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "2110", Name: "Client Trust Funds — Rayan", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Client Trust Funds:Rayan", Notes: ""},
	{Code: "2120", Name: "Client Trust Funds — Taaj", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Client Trust Funds:Taaj", Notes: ""},
	{Code: "2200", Name: "Client Profits", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "2210", Name: "Accrued Profits — Rayan", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Accrued Profits", Notes: "Workbook holds one combined Accrued Profits line; split per client"},
	{Code: "2220", Name: "Accrued Profits — Taaj", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Accrued Profits", Notes: ""},
	{Code: "2230", Name: "Client Control A/C — Rayan", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Rayan Profit Control A/C / Rayaan Control Account", Notes: ""},
	{Code: "2240", Name: "Client Control A/C — Taaj", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Taaj Profit Control A/C / Taaj Control Account", Notes: ""},
	{Code: "2300", Name: "Payables & Accruals", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "2310", Name: "Accounts Payable", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Accounts Payable", Notes: ""},
	{Code: "2320", Name: "Fund Management Fee Payable — SIBK", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Fund Management Fees Payable", Notes: "Cleared when SIBK profit-share is transferred to SIBK Offfice account"},
	{Code: "2330", Name: "Custody Fee Payable + VAT&Excise duty on custody fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "Paid from custody cash"},
	{Code: "2360", Name: "Final Withholding Tax Payable — KRA", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "Second WHT deduction, remitted from custody cash"},
	{Code: "2370", Name: "Rent Deposits — Salaam Building", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Rent Deposit-Salaam Bldg", Notes: ""},
	{Code: "3000", Name: "EQUITY", Level: helpers.LevelClass, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "3100", Name: "Fund Equity", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: ""},
	{Code: "3110", Name: "Retained Earnings", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Retained Earnings", Notes: ""},
	{Code: "3120", Name: "Current Year Net Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "Net Income (Income Statement)", Notes: "Closed from income and expense accounts"},
	{Code: "3130", Name: "Profit Distributions to Clients (Drawings)", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementBalanceSheet, WorkbookLine: "", Notes: "Withdrawals paid from custody cash"},
	{Code: "4000", Name: "INCOME", Level: helpers.LevelClass, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "4100", Name: "Investment Income", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "4110", Name: "Wakala Fixed Deposit Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Wakala Fixed Deposit Income", Notes: "Gross monthly profit"},
	{Code: "4120", Name: "Private Financing Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Private Financing Income", Notes: ""},
	{Code: "4130", Name: "Rental Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Rental Income", Notes: ""},
	{Code: "4140", Name: "Sukuk Bond Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Sukuk Bond Income", Notes: ""},
	{Code: "4150", Name: "Unit Trust (Special Fund) Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Unit Trust (Special Fund) Income", Notes: ""},
	{Code: "4200", Name: "Other Income", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "4210", Name: "Foreign Exchange Gain", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "New — workbook converts KES to USD at 129"},
	{Code: "4220", Name: "Other Income", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "4800", Name: "SIBK Fee Income (SIBK books)", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "4810", Name: "Wakala Fixed Deposit  Management fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "Mirror of 5110 in SIBK books"},
	{Code: "4820", Name: "Private Financing  Management fees", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "Mirror of 5120 in SIBK books"},
	{Code: "4830", Name: "Rental Management fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "Mirror of 5130 in SIBK books"},
	{Code: "4840", Name: "Sukuk Bond Management fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "Mirror of 5140 in SIBK books"},
	{Code: "4850", Name: "Unit Trust (Special Fund) Management fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceCredit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "Mirror of 5150 in SIBK books"},
	{Code: "5000", Name: "EXPENSES", Level: helpers.LevelClass, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "5100", Name: "Fund Management Costs", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "5110", Name: "Wakala Fixed Deposit  management fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Fixed Deposit mgt fee", Notes: "SIBK profit-share"},
	{Code: "5120", Name: "Private Financing  management fees", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Private Financing mgt fee", Notes: ""},
	{Code: "5130", Name: "Rental management fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Rental income mgt fee", Notes: ""},
	{Code: "5140", Name: "Sukuk Bond fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Sukuk income mgt fee", Notes: ""},
	{Code: "5150", Name: "Unit Trust (Special Fund) fee", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Unit trust income mgt fee", Notes: ""},
	{Code: "5200", Name: "Tax & Custody Charges", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "5210", Name: "Withholding Tax — at Source", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "First WHT deduction on monthly gross profit"},
	{Code: "5220", Name: "Withholding Tax — Final", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "Second WHT deduction on monthly gross profit"},
	{Code: "5230", Name: "Custody Fee + VATand Excise duty on custody", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "5300", Name: "Other Expenses", Level: helpers.LevelGroup, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: ""},
	{Code: "5310", Name: "Other Expenses", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "Other Expenses", Notes: ""},
	{Code: "5320", Name: "Foreign Exchange Loss", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "New"},
	{Code: "5330", Name: "Bank Charges", Level: helpers.LevelAccount, NormalBal: helpers.NormalBalanceDebit, Statement: helpers.StatementIncomeStatement, WorkbookLine: "", Notes: "New"},
}

// accountTypeByClassCode maps each top-level Class code to the AccountType
// its whole subtree inherits.
var accountTypeByClassCode = map[string]helpers.AccountType{
	"1000": helpers.AccountAsset,
	"2000": helpers.AccountLiability,
	"3000": helpers.AccountEquity,
	"4000": helpers.AccountIncome,
	"5000": helpers.AccountExpense,
}

// SeedChartOfAccounts populates the chart_of_accounts table from
// chartOfAccountsSeedData (sourced from "Chart of Accounts.xlsx") if the
// table is currently empty. Each Group's parent is the most recently seen
// Class, and each Account's parent is the most recently seen Group,
// reconstructing the workbook's three-tier hierarchy.
func SeedChartOfAccounts() {
	var count int64
	DB.Model(&models.ChartOfAccount{}).Count(&count)
	if count > 0 {
		return
	}

	var currentAccountType helpers.AccountType
	var currentClassID *uuid.UUID
	var currentGroupID *uuid.UUID

	for _, seed := range chartOfAccountsSeedData {
		if accType, ok := accountTypeByClassCode[seed.Code]; ok {
			currentAccountType = accType
		}

		account := models.ChartOfAccount{
			AccountCode:      seed.Code,
			AccountName:      seed.Name,
			Description:      seed.Notes,
			AccountType:      currentAccountType,
			Level:            seed.Level,
			Statement:        seed.Statement,
			NormalBalance:    seed.NormalBal,
			WorkbookLine:     seed.WorkbookLine,
			IsHeaderAccount:  seed.Level != helpers.LevelAccount,
			IsPostingAllowed: seed.Level == helpers.LevelAccount,
		}

		switch seed.Level {
		case helpers.LevelGroup:
			account.ParentAccountID = currentClassID
		case helpers.LevelAccount:
			account.ParentAccountID = currentGroupID
		}

		if err := DB.Create(&account).Error; err != nil {
			log.Println("Failed to seed chart of account", seed.Code, ":", err)
			continue
		}

		switch seed.Level {
		case helpers.LevelClass:
			id := account.ID
			currentClassID = &id
		case helpers.LevelGroup:
			id := account.ID
			currentGroupID = &id
		}
	}

	log.Println("Seeded chart of accounts from Chart of Accounts.xlsx")
}

package initializers

import (
	"DiscretionaryPortfolioManagementBackend/models"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func LoadEnvVariables() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}
}
func ConnectToDatabase() {
	var err error
	dsn := os.Getenv("DATABASE_URL")
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		// Lets a unique-constraint violation (e.g. a race between two
		// concurrent accrual/custody-fee billing runs) surface as the
		// portable gorm.ErrDuplicatedKey instead of a raw driver error, so
		// callers can treat "someone already billed this period" as a
		// no-op rather than a hard failure.
		TranslateError: true,
	})
	if err != nil {
		log.Fatal("Failed to connect to database! " + err.Error())
	}
	log.Println("Connected to database successfully!")
}
func AutoMigrate(){
	DB.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.Client{},
		&models.Mandate{},
		&models.Portfolio{},
		&models.Bank{},
		&models.FixedDeposit{},
		&models.FixedDepositTransaction{},
		&models.FixedDepositAccrual{},
		&models.FixedDepositCustodyFee{},
		&models.FixedDepositInstruction{},
		&models.Sukuk{},
		&models.SukukAccrual{},
		&models.SukukCustodyFee{},
		&models.SukukTransaction{},
		&models.SpecialFund{},
		&models.SpecialFundSubscription{},
		&models.SpecialFundNAVEntry{},
		&models.SpecialFundAccrual{},
		&models.SpecialFundCustodyFee{},
		&models.SpecialFundTransaction{},
		&models.ChartOfAccount{},
		&models.AccountingPeriod{},
		&models.JournalEntry{},
		&models.JournalLine{},
		&models.OpeningBalanceImport{},
	)
}
func SeedDatabase(){
	// seed roles
}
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
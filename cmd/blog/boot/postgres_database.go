package boot

import (
	"fmt"
	"os"

	"go-service-template/config"
	"go-service-template/pkg/colorutil"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// InitPostgresDB создаёт подключение к PostgreSQL и настраивает пул соединений
func InitPostgresDB(cfg config.DBConfig) *sqlx.DB {
	fmt.Println(colorutil.Yellow("Init Postgres DB..."))

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name,
	)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		fmt.Println(colorutil.Red("Error init Postgres DB: " + err.Error()))
		os.Exit(1)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	fmt.Println(colorutil.Green("Postgres DB init successfully!"))

	return db
}

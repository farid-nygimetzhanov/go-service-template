package boot

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"go-service-template/migrations"
	"go-service-template/pkg/colorutil"

	"github.com/pressly/goose/v3"
)

// RunMigrations выполняет миграции из встроенной файловой системы
func RunMigrations(db *sql.DB) {
	fmt.Println(colorutil.Yellow("Start DB Migration..."))

	goose.SetBaseFS(migrations.EmbeddedMigrations)

	err := goose.SetDialect("postgres")
	if err != nil {
		fmt.Println(colorutil.Fata("error set dialect: " + err.Error()))
		os.Exit(1)
	}

	err = goose.Up(db, ".")
	if err != nil {
		if errors.Is(err, goose.ErrNoMigrationFiles) {
			fmt.Println(colorutil.Yellow("No migration files"))
			return
		}

		fmt.Println(colorutil.Fata("error run migrations: " + err.Error()))
		os.Exit(1)
	}

	fmt.Println(colorutil.Green("Migration successfully!"))
}

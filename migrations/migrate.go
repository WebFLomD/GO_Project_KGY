package migrations

import (
	"database/sql"
	"embed"
	"errors"

	migrate "github.com/golang-migrate/migrate/v4"
	mysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed *.sql
var migrationFiles embed.FS

func Run(db *sql.DB) error {
	// Подключаем SQL-файлы миграций
	source, err := iofs.New(migrationFiles, ".")
	if err != nil {
		return err
	}

	// Подключаем драйвер MySQL
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return err
	}

	// Создаём экземпляр мигратора
	m, err := migrate.NewWithInstance(
		"iofs",
		source,
		"mysql",
		driver,
	)
	if err != nil {
		return err
	}

	defer m.Close()

	// Выполняем все неприменённые миграции
	err = m.Up()

	if errors.Is(err, migrate.ErrNoChange) {
		return nil
	}

	return err
}
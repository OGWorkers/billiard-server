package database

import (
	"os"

	"gorm.io/gorm"
)

// ImportClubsFromSQLFile выполняет SQL-импорт клубов из текстового списка.
// Скрипт идемпотентен (ON CONFLICT (slug) DO NOTHING) — безопасен при повторных запусках.
func ImportClubsFromSQLFile(db *gorm.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return db.Exec(string(data)).Error
}

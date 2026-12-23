package account

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/bdumitrua/application-tracker-go/internal/db"
)

var defaultStatuses = []struct{ name, color string }{
	{"Хочу откликнуться", "slate"},
	{"Откликнулся", "blue"},
	{"Скрининг", "cyan"},
	{"Тестовое", "violet"},
	{"Интервью", "amber"},
	{"Оффер", "emerald"},
	{"Отказ", "rose"},
	{"Архив", "slate"},
}

var defaultSources = []string{
	"hh.ru", "LinkedIn", "Telegram", "Хабр Карьера", "Сайт компании", "Рекомендация", "Почта",
}

func addDefaults(ctx context.Context, tx *sql.Tx, userID int64) error {
	for position, status := range defaultStatuses {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO statuses (user_id, name, name_key, color, position) VALUES (?, ?, ?, ?, ?)`,
			userID, status.name, db.Fold(status.name), status.color, position)
		if err != nil {
			return fmt.Errorf("add a default stage: %w", err)
		}
	}
	for position, name := range defaultSources {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO sources (user_id, name, name_key, position) VALUES (?, ?, ?, ?)`,
			userID, name, db.Fold(name), position)
		if err != nil {
			return fmt.Errorf("add a default source: %w", err)
		}
	}
	return nil
}

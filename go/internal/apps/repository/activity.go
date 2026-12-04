package repository

import (
	"context"
	"database/sql"
	"encoding/json"
)

func (repository *Repository) Activities(context context.Context) ([]Activity, error) {
	var rows []struct {
		ID          int64          `db:"id"`
		Description string         `db:"description"`
		Event       string         `db:"event"`
		Actor       string         `db:"actor"`
		Subject     string         `db:"subject"`
		Changes     sql.NullString `db:"changes_json"`
		CreatedAt   sql.NullTime   `db:"created_at"`
	}
	err := repository.db.SelectContext(context, &rows, `SELECT id,description,event,actor,subject,changes_json,created_at FROM activity_log ORDER BY id DESC LIMIT 100`)
	items := make([]Activity, 0, len(rows))
	for _, row := range rows {
		a := Activity{ID: row.ID, Description: row.Description, Event: row.Event, Actor: row.Actor, Subject: row.Subject}
		if row.CreatedAt.Valid {
			a.CreatedAt = row.CreatedAt.Time
		}
		if row.Changes.Valid {
			_ = json.Unmarshal([]byte(row.Changes.String), &a.Changes)
		}
		items = append(items, a)
	}
	return items, err
}

func (repository *Repository) Audit(context context.Context, actor, description, event, subject string, changes map[string]any) error {
	b, _ := json.Marshal(changes)
	_, err := repository.db.ExecContext(context, `INSERT INTO activity_log(description,event,actor,subject,changes_json) VALUES(?,?,?,?,?)`, description, event, actor, subject, b)
	return err
}

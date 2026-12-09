package repository

import (
	"context"
	"database/sql"
	"encoding/json"
)

func (repository *Repository) Activities(context context.Context, actorUserID int64, isAdmin bool) ([]Activity, error) {
	var rows []struct {
		ID          int64          `db:"id"`
		Description string         `db:"description"`
		Event       string         `db:"event"`
		Actor       string         `db:"actor"`
		ActorUserID sql.NullInt64  `db:"actor_user_id"`
		Subject     string         `db:"subject"`
		Changes     sql.NullString `db:"changes_json"`
		CreatedAt   sql.NullTime   `db:"created_at"`
	}
	query := `SELECT id,description,event,actor,actor_user_id,subject,changes_json,created_at FROM activity_log`
	args := []any{}
	if !isAdmin {
		query += ` WHERE actor_user_id=?`
		args = append(args, actorUserID)
	}
	query += ` ORDER BY id DESC LIMIT 100`
	err := repository.db.SelectContext(context, &rows, query, args...)
	items := make([]Activity, 0, len(rows))
	for _, row := range rows {
		a := Activity{ID: row.ID, Description: row.Description, Event: row.Event, Actor: row.Actor, Subject: row.Subject}
		if row.ActorUserID.Valid {
			a.ActorUserID = &row.ActorUserID.Int64
		}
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

func (repository *Repository) Audit(context context.Context, actorUserID int64, actor, description, event, subject string, changes map[string]any) error {
	b, _ := json.Marshal(changes)
	_, err := repository.db.ExecContext(context, `INSERT INTO activity_log(description,event,actor,actor_user_id,subject,changes_json) VALUES(?,?,?,?,?,?)`, description, event, actor, actorUserID, subject, b)
	return err
}

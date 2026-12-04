package repository

import (
	"context"
)

func (repository *Repository) SaveEmail(context context.Context, id int64, email string) error {
	_, err := repository.db.ExecContext(context, `UPDATE users SET email=? WHERE id=?`, email, id)
	return err
}

func (repository *Repository) SavePassword(context context.Context, id int64, password string) error {
	_, err := repository.db.ExecContext(context, `UPDATE users SET password=? WHERE id=?`, password, id)
	return err
}

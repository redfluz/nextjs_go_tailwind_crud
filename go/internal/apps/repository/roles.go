package repository

import (
	"context"
)

func (repository *Repository) Roles(context context.Context) ([]Role, error) {
	items := make([]Role, 0)
	err := repository.db.SelectContext(context, &items, `SELECT id,name FROM roles ORDER BY name`)
	return items, err
}

func (repository *Repository) SaveRole(context context.Context, item *Role) error {
	if item.ID == 0 {
		res, err := repository.db.ExecContext(context, `INSERT INTO roles(name) VALUES(?)`, item.Name)
		if err != nil {
			return err
		}
		item.ID, _ = res.LastInsertId()
		_, err = repository.db.ExecContext(context, `INSERT IGNORE INTO page_permissions(role_id,page_id,can_read,can_add,can_update,can_remove) SELECT ?,id,0,0,0,0 FROM pages`, item.ID)
		return err
	}
	_, err := repository.db.ExecContext(context, `UPDATE roles SET name=? WHERE id=?`, item.Name, item.ID)
	return err
}

func (repository *Repository) DeleteRole(context context.Context, id int64) error {
	_, err := repository.db.ExecContext(context, `DELETE FROM roles WHERE id=?`, id)
	return err
}

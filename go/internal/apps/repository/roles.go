package repository

import (
	"context"
)

func (repository *Repository) Roles(context context.Context) ([]Role, error) {
	items := make([]Role, 0)
	err := repository.db.SelectContext(context, &items, `SELECT id,name,is_admin FROM roles ORDER BY name`)
	return items, err
}

func (repository *Repository) Role(context context.Context, id int64) (Role, error) {
	var item Role
	err := repository.db.GetContext(context, &item, `SELECT id,name,is_admin FROM roles WHERE id=?`, id)
	return item, err
}

func (repository *Repository) SaveRole(context context.Context, item *Role) error {
	if item.ID == 0 {
		res, err := repository.db.ExecContext(context, `INSERT INTO roles(name,is_admin) VALUES(?,?)`, item.Name, item.IsAdmin)
		if err != nil {
			return err
		}
		item.ID, _ = res.LastInsertId()
		_, err = repository.db.ExecContext(context, `INSERT IGNORE INTO page_permissions(role_id,page_id,can_read,can_add,can_update,can_remove) SELECT ?,id,0,0,0,0 FROM pages`, item.ID)
		return err
	}
	_, err := repository.db.ExecContext(context, `UPDATE roles SET name=?,is_admin=? WHERE id=?`, item.Name, item.IsAdmin, item.ID)
	return err
}

func (repository *Repository) DeleteRole(context context.Context, id int64) error {
	_, err := repository.db.ExecContext(context, `DELETE FROM roles WHERE id=?`, id)
	return err
}

func (repository *Repository) RoleHasUsers(context context.Context, id int64) (bool, error) {
	var exists bool
	err := repository.db.GetContext(context, &exists, `SELECT EXISTS(SELECT 1 FROM users WHERE role_id=?)`, id)
	return exists, err
}

func (repository *Repository) HasAnotherAdminRole(context context.Context, excludeID int64) (bool, error) {
	var exists bool
	err := repository.db.GetContext(context, &exists, `SELECT EXISTS(SELECT 1 FROM roles r JOIN users u ON u.role_id=r.id WHERE r.is_admin=1 AND r.id<>?)`, excludeID)
	return exists, err
}

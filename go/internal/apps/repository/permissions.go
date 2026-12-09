package repository

import (
	"context"
)

func (repository *Repository) HasPageAccess(context context.Context, userID int64, routePath, action string) (bool, error) {
	var allowed bool
	err := repository.db.GetContext(context, &allowed, `SELECT EXISTS(SELECT 1 FROM users u JOIN page_permissions p ON p.role_id=u.role_id JOIN pages g ON g.id=p.page_id WHERE u.id=? AND g.route_path=? AND CASE ? WHEN 'read' THEN p.can_read WHEN 'add' THEN p.can_add WHEN 'update' THEN p.can_update WHEN 'remove' THEN p.can_remove END=1)`, userID, routePath, action)
	return allowed, err
}

func (repository *Repository) Nav(context context.Context, userID int64) ([]NavPage, error) {
	items := make([]NavPage, 0)
	err := repository.db.SelectContext(context, &items, `SELECT g.name,g.route_path,g.icon,p.can_read,p.can_add,p.can_update,p.can_remove FROM users u JOIN page_permissions p ON p.role_id=u.role_id JOIN pages g ON g.id=p.page_id WHERE u.id=? AND p.can_read=1 ORDER BY g.page_order`, userID)
	return items, err
}

func (repository *Repository) PageAccess(context context.Context, userID int64, routePath string) (Permission, error) {
	var item Permission
	err := repository.db.GetContext(context, &item, `SELECT g.route_path,p.can_read,p.can_add,p.can_update,p.can_remove FROM users u JOIN page_permissions p ON p.role_id=u.role_id JOIN pages g ON g.id=p.page_id WHERE u.id=? AND g.route_path=?`, userID, routePath)
	return item, err
}

func (repository *Repository) Permissions(context context.Context) ([]Permission, error) {
	items := make([]Permission, 0)
	err := repository.db.SelectContext(context, &items, `SELECT p.role_id,r.name AS role_name,p.page_id,g.name AS page_name,p.can_read,p.can_add,p.can_update,p.can_remove FROM page_permissions p JOIN roles r ON r.id=p.role_id JOIN pages g ON g.id=p.page_id ORDER BY r.name,g.page_order`)
	return items, err
}

func (repository *Repository) SavePermissions(context context.Context, roleID int64, rows map[int64]Permission) error {
	tx, err := repository.db.BeginTxx(context, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for pageID, p := range rows {
		if _, err = tx.ExecContext(context, `INSERT INTO page_permissions(role_id,page_id,can_read,can_add,can_update,can_remove) VALUES(?,?,?,?,?,?) ON DUPLICATE KEY UPDATE can_read=VALUES(can_read),can_add=VALUES(can_add),can_update=VALUES(can_update),can_remove=VALUES(can_remove)`, roleID, pageID, p.CanRead, p.CanAdd, p.CanUpdate, p.CanRemove); err != nil {
			return err
		}
	}
	return tx.Commit()
}

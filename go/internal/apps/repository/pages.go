package repository

import (
	"context"
)

func (repository *Repository) Pages(context context.Context) ([]Page, error) {
	items := make([]Page, 0)
	err := repository.db.SelectContext(context, &items, `SELECT id,name,route_path,icon,page_order FROM pages ORDER BY page_order,name`)
	return items, err
}

func (repository *Repository) SavePage(context context.Context, item *Page) error {
	if item.ID == 0 {
		res, err := repository.db.ExecContext(context, `INSERT INTO pages(name,route_path,icon,page_order) VALUES(?,?,?,?)`, item.Name, item.RoutePath, item.Icon, item.Order)
		if err != nil {
			return err
		}
		item.ID, _ = res.LastInsertId()
		_, err = repository.db.ExecContext(context, `INSERT IGNORE INTO page_permissions(role_id,page_id) SELECT id,? FROM roles`, item.ID)
		return err
	}
	_, err := repository.db.ExecContext(context, `UPDATE pages SET name=?,route_path=?,icon=?,page_order=? WHERE id=?`, item.Name, item.RoutePath, item.Icon, item.Order, item.ID)
	return err
}

func (repository *Repository) DeletePage(context context.Context, id int64) error {
	_, err := repository.db.ExecContext(context, `DELETE FROM pages WHERE id=?`, id)
	return err
}

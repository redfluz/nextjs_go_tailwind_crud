package repository

import (
	"context"
)

func (repository *Repository) User(context context.Context, id int64) (User, error) {
	var user User
	err := repository.db.GetContext(context, &user, `SELECT u.id,u.name,u.email,u.role_id,u.password,u.created_at,u.updated_at,r.name AS role,r.is_admin AS is_admin FROM users u JOIN roles r ON r.id=u.role_id WHERE u.id=?`, id)
	return user, err
}

func (repository *Repository) UserWithUnreadCount(context context.Context, id int64) (User, error) {
	var user User
	err := repository.db.GetContext(context, &user, `SELECT u.id,u.name,u.email,u.role_id,u.password,u.created_at,u.updated_at,r.name AS role,r.is_admin AS is_admin,(SELECT COUNT(*) FROM messages m WHERE m.receiver_id=u.id AND m.is_read=0) AS unread_count FROM users u JOIN roles r ON r.id=u.role_id WHERE u.id=?`, id)
	return user, err
}

func (repository *Repository) UserByEmail(context context.Context, email string) (User, error) {
	var user User
	err := repository.db.GetContext(context, &user, `SELECT u.id,u.name,u.email,u.role_id,u.password,u.created_at,u.updated_at,r.name AS role,r.is_admin AS is_admin FROM users u JOIN roles r ON r.id=u.role_id WHERE u.email=?`, email)
	return user, err
}

func (repository *Repository) Users(context context.Context) ([]User, error) {
	users := make([]User, 0)
	err := repository.db.SelectContext(context, &users, `SELECT u.id,u.name,u.email,u.role_id,u.created_at,u.updated_at,r.name AS role,r.is_admin AS is_admin FROM users u JOIN roles r ON r.id=u.role_id ORDER BY u.id DESC`)
	return users, err
}

func (repository *Repository) SaveUser(context context.Context, user *User, role string) error {
	var roleID int64
	if err := repository.db.GetContext(context, &roleID, `SELECT id FROM roles WHERE name=?`, role); err != nil {
		return err
	}

	if user.ID == 0 {
		result, err := repository.db.ExecContext(context, `INSERT INTO users(name,email,password,role_id) VALUES(?,?,?,?)`, user.Name, user.Email, user.Password, roleID)
		if err != nil {
			return err
		}
		user.ID, _ = result.LastInsertId()
		return nil
	}

	query := `UPDATE users SET name=?,email=?,role_id=?`
	args := []any{user.Name, user.Email, roleID}
	if user.Password != "" {
		query += `,password=?`
		args = append(args, user.Password)
	}
	query += ` WHERE id=?`
	args = append(args, user.ID)
	_, err := repository.db.ExecContext(context, query, args...)
	return err
}

func (repository *Repository) DeleteUser(context context.Context, id int64) error {
	_, err := repository.db.ExecContext(context, `DELETE FROM users WHERE id=?`, id)
	return err
}

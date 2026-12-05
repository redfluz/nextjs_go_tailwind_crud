package repository

import (
	"context"
	"fmt"
)

func (repository *Repository) User(context context.Context, id int64) (User, error) {
	var user User
	err := repository.db.GetContext(context, &user, `SELECT u.id,u.name,u.email,u.password,u.created_at,u.updated_at,COALESCE(MIN(ro.name),'') AS role FROM users u LEFT JOIN role_user ru ON ru.user_id=u.id LEFT JOIN roles ro ON ro.id=ru.role_id WHERE u.id=? GROUP BY u.id`, id)
	return user, err
}

func (repository *Repository) UserWithUnreadCount(context context.Context, id int64) (User, error) {
	var user User
	err := repository.db.GetContext(context, &user, `SELECT u.id,u.name,u.email,u.password,u.created_at,u.updated_at,COALESCE(MIN(ro.name),'') AS role,COUNT(DISTINCT m.id) AS unread_count FROM users u LEFT JOIN role_user ru ON ru.user_id=u.id LEFT JOIN roles ro ON ro.id=ru.role_id LEFT JOIN messages m ON m.receiver_id=u.id AND m.is_read=0 WHERE u.id=? GROUP BY u.id`, id)
	return user, err
}

func (repository *Repository) UserByEmail(context context.Context, email string) (User, error) {
	var user User
	err := repository.db.GetContext(context, &user, `SELECT u.id,u.name,u.email,u.password,u.created_at,u.updated_at,COALESCE(MIN(ro.name),'') AS role FROM users u LEFT JOIN role_user ru ON ru.user_id=u.id LEFT JOIN roles ro ON ro.id=ru.role_id WHERE u.email=? GROUP BY u.id`, email)
	return user, err
}

func (repository *Repository) Users(context context.Context) ([]User, error) {
	users := make([]User, 0)
	err := repository.db.SelectContext(context, &users, `SELECT u.id,u.name,u.email,u.created_at,u.updated_at,COALESCE(MIN(ro.name),'') AS role FROM users u LEFT JOIN role_user ru ON ru.user_id=u.id LEFT JOIN roles ro ON ro.id=ru.role_id GROUP BY u.id ORDER BY u.id DESC`)
	return users, err
}

func (repository *Repository) SaveUser(context context.Context, user *User, role string) error {
	if user.ID == 0 {
		res, err := repository.db.ExecContext(context, `INSERT INTO users(name,email,password) VALUES(?,?,?)`, user.Name, user.Email, user.Password)
		if err != nil {
			return err
		}
		user.ID, _ = res.LastInsertId()
	} else {
		query := `UPDATE users SET name=?,email=?`
		args := []any{user.Name, user.Email}
		if user.Password != "" {
			query += `,password=?`
			args = append(args, user.Password)
		}
		query += ` WHERE id=?`
		args = append(args, user.ID)
		if _, err := repository.db.ExecContext(context, query, args...); err != nil {
			return err
		}
	}
	return repository.assignRole(context, user.ID, role)
}

func (repository *Repository) assignRole(context context.Context, userID int64, name string) error {
	if name != "" {
		var count int
		if err := repository.db.GetContext(context, &count, `SELECT COUNT(*) FROM roles WHERE name=?`, name); err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("role %q not found", name)
		}
	}
	if _, err := repository.db.ExecContext(context, `DELETE FROM role_user WHERE user_id=?`, userID); err != nil {
		return err
	}
	if name == "" {
		return nil
	}
	result, err := repository.db.ExecContext(context, `INSERT INTO role_user(user_id,role_id) SELECT ?,id FROM roles WHERE name=?`, userID, name)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return fmt.Errorf("role %q not found", name)
	}
	return nil
}

func (repository *Repository) DeleteUser(context context.Context, id int64) error {
	_, err := repository.db.ExecContext(context, `DELETE FROM users WHERE id=?`, id)
	return err
}

package db

import (
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
	"nextjs-admin-go-tailwinds/go/internal/apps/config"
)

func NewClient() (*sqlx.DB, error) {
	port := config.Get("DB_PORT", "3306")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&interpolateParams=true&charset=utf8mb4",
		config.Get("DB_USER", "root"), config.Get("DB_PASS", ""), config.Get("DB_HOST", "127.0.0.1"), port, config.Get("DB_NAME", "nextjs_admin"))
	database, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("connect MySQL: %w", err)
	}
	database.SetMaxOpenConns(20)
	database.SetMaxIdleConns(5)
	return database, nil
}

func Seed(database *sqlx.DB) error {
	roles := []string{"admin", "manager", "viewer"}
	for _, name := range roles {
		if _, err := database.Exec(`INSERT IGNORE INTO roles(name) VALUES (?)`, name); err != nil {
			return err
		}
	}
	password, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	for _, account := range []struct{ name, email, role string }{{"Site Administrator", "admin@example.com", "admin"}, {"Content Manager", "manager@example.com", "manager"}, {"Read Only", "viewer@example.com", "viewer"}} {
		if _, err := database.Exec(`INSERT IGNORE INTO users(name,email,password) VALUES(?,?,?)`, account.name, account.email, string(password)); err != nil {
			return err
		}
		if _, err := database.Exec(`INSERT IGNORE INTO role_user(user_id,role_id) SELECT u.id,r.id FROM users u JOIN roles r ON r.name=? WHERE u.email=?`, account.role, account.email); err != nil {
			return err
		}
	}
	pages := []struct {
		name, path, icon string
		order            int
	}{
		{"Users", "/users", "users", 10}, {"Roles", "/roles", "shield", 20}, {"Pages", "/pages", "pages", 30}, {"Page Permissions", "/page-permissions", "sliders", 40}, {"Activity", "/activity", "activity", 50}, {"Messages", "/messages", "messages", 60},
	}
	for _, page := range pages {
		_, err := database.Exec(`INSERT IGNORE INTO pages(name,route_path,icon,page_order) VALUES(?,?,?,?)`, page.name, page.path, page.icon, page.order)
		if err != nil {
			return err
		}
	}
	var seededRoles []struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}
	if err := database.Select(&seededRoles, `SELECT id,name FROM roles`); err != nil {
		return err
	}
	var pageIDs []int64
	if err := database.Select(&pageIDs, `SELECT id FROM pages`); err != nil {
		return err
	}
	for _, role := range seededRoles {
		for _, pageID := range pageIDs {
			read, add, update, remove := false, false, false, false
			switch role.Name {
			case "admin":
				read, add, update, remove = true, true, true, true
			case "manager":
				read, add, update = true, true, true
			case "viewer":
				read = true
			}
			if _, err := database.Exec(`INSERT IGNORE INTO page_permissions(role_id,page_id,can_read,can_add,can_update,can_remove) VALUES(?,?,?,?,?,?)`, role.ID, pageID, read, add, update, remove); err != nil {
				return err
			}
		}
	}
	if _, err := database.Exec(`INSERT IGNORE INTO role_user(user_id,role_id) SELECT users.id,roles.id FROM users CROSS JOIN roles LEFT JOIN role_user ON role_user.user_id=users.id WHERE roles.name='viewer' AND role_user.user_id IS NULL`); err != nil {
		return err
	}
	return nil
}

INSERT IGNORE INTO roles(name) VALUES('viewer');

ALTER TABLE users ADD COLUMN role_id BIGINT NULL AFTER password;

UPDATE users u
JOIN (
    SELECT ru.user_id, MIN(r.name) AS role_name
    FROM role_user ru
    JOIN roles r ON r.id=ru.role_id
    GROUP BY ru.user_id
) assigned ON assigned.user_id=u.id
JOIN roles r ON r.name=assigned.role_name
SET u.role_id=r.id;

UPDATE users u
JOIN roles r ON r.name='viewer'
SET u.role_id=r.id
WHERE u.role_id IS NULL;

ALTER TABLE users MODIFY role_id BIGINT NOT NULL;
ALTER TABLE users ADD CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE RESTRICT;
DROP TABLE role_user;

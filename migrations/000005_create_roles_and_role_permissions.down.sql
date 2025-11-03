-- Remove foreign key constraint from users table
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_role_id;

-- Drop role_permissions table
DROP TABLE IF EXISTS role_permissions;

-- Drop roles table
DROP TABLE IF EXISTS roles;

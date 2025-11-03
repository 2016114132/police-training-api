ALTER TABLE users ADD CONSTRAINT fk_users_officer_id FOREIGN KEY (officer_id) REFERENCES officers(id) ON DELETE SET NULL;

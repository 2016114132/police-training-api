-- Add reference:read permission
INSERT INTO permissions (code, name) VALUES
    ('reference:read', 'Read Reference Data');

-- Assign reference:read to all roles (admin, officer, trainee)
INSERT INTO role_permissions (role_id, permission_id)
SELECT 
    roles.id,
    permissions.id
FROM roles
CROSS JOIN permissions
WHERE permissions.code = 'reference:read'
AND roles.name IN ('admin', 'officer', 'trainee');

-- Remove role_permissions for reference:read
DELETE FROM role_permissions
WHERE permission_id = (SELECT id FROM permissions WHERE code = 'reference:read');

-- Remove reference:read permission
DELETE FROM permissions WHERE code = 'reference:read';

-- Remove all police training permissions
DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions
    WHERE code IN (
        'officers:read', 'officers:write',
        'courses:read', 'courses:write',
        'sessions:read', 'sessions:write',
        'facilitators:read', 'facilitators:write',
        'training-records:read', 'training-records:write',
        'reports:read',
        'analytics:read',
        'import:write', 'export:read',
        'users:read', 'users:write'
    )
);

-- Remove the permissions
DELETE FROM permissions
WHERE code IN (
    'officers:read', 'officers:write',
    'courses:read', 'courses:write',
    'sessions:read', 'sessions:write',
    'facilitators:read', 'facilitators:write',
    'training-records:read', 'training-records:write',
    'reports:read',
    'analytics:read',
    'import:write', 'export:read',
    'users:read', 'users:write'
);

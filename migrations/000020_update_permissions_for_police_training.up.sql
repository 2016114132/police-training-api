-- Add comprehensive permissions for the Police Training Management System

-- Officers management permissions
INSERT INTO permissions (code, name) VALUES
    ('officers:read', 'Read Officers'),
    ('officers:write', 'Write Officers');

-- Training courses permissions
INSERT INTO permissions (code, name) VALUES
    ('courses:read', 'Read Training Courses'),
    ('courses:write', 'Write Training Courses');

-- Training sessions permissions
INSERT INTO permissions (code, name) VALUES
    ('sessions:read', 'Read Training Sessions'),
    ('sessions:write', 'Write Training Sessions');

-- Facilitators permissions
INSERT INTO permissions (code, name) VALUES
    ('facilitators:read', 'Read Facilitators'),
    ('facilitators:write', 'Write Facilitators');

-- Training records permissions
INSERT INTO permissions (code, name) VALUES
    ('training-records:read', 'Read Training Records'),
    ('training-records:write', 'Write Training Records');

-- Reports permissions
INSERT INTO permissions (code, name) VALUES
    ('reports:read', 'Read Reports');

-- Analytics permissions
INSERT INTO permissions (code, name) VALUES
    ('analytics:read', 'Read Analytics');

-- Import/Export permissions
INSERT INTO permissions (code, name) VALUES
    ('import:write', 'Import Data'),
    ('export:read', 'Export Data');

-- Users management permissions
INSERT INTO permissions (code, name) VALUES
    ('users:read', 'Read Users'),
    ('users:write', 'Write Users');

-- Assign all new permissions to admin role
INSERT INTO role_permissions (role_id, permission_id)
SELECT 
    r.id,
    p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'admin'
AND p.code IN (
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

-- Assign permissions to officer role (Content Contributor)
-- Officers can: create/add, edit, read reports for their formation
INSERT INTO role_permissions (role_id, permission_id)
SELECT 
    r.id,
    p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'officer'
AND p.code IN (
    'officers:read', 'officers:write',
    'courses:read', 'courses:write',
    'sessions:read', 'sessions:write',
    'facilitators:read', 'facilitators:write',
    'training-records:read', 'training-records:write',
    'reports:read',
    'export:read'
);

-- Assign permissions to trainee role (System User)
-- Trainees can only view their own records
INSERT INTO role_permissions (role_id, permission_id)
SELECT 
    r.id,
    p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'trainee'
AND p.code IN (
    'training-records:read',
    'reports:read'
);

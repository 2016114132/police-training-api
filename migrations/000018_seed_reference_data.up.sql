-- Seed Regions
INSERT INTO regions (region_name) VALUES
    ('Northern Region'),
    ('Eastern Division'),
    ('Western Region'),
    ('Southern Region');

-- Seed Ranks
INSERT INTO ranks (rank_name, rank_abbreviation) VALUES
    ('Special Constable', 'SC'),
    ('Constable', 'PC'),
    ('Corporal', 'CPL'),
    ('Sergeant', 'SGT'),
    ('Inspector of Police', 'INSP'),
    ('Assistant Superintendent of Police', 'ASP'),
    ('Superintendent of Police', 'SUPT'),
    ('Senior Superintendent of Police', 'Sr. SUPT'),
    ('Assistant Commissioner of Police', 'ACP'),
    ('Deputy Commissioner of Police', 'DCP'),
    ('Commissioner of Police', 'COMPOL'),
    ('Not Applicable', NULL);

-- Seed Postings
INSERT INTO postings (posting_name, posting_abbreviation) VALUES
    ('Relief', NULL),
    ('Staff Duties', NULL),
    ('Station Manager', NULL),
    ('Crimes Investigations Branch', 'CIB'),
    ('Special Branch', 'SB'),
    ('Quick Response Team', 'QRT'),
    ('Prosecution Branch', NULL),
    ('Gang Intelligence, Interdiction & Investigation', 'GI³'),
    ('Anti-Narcotics Unit', 'ANU'),
    ('Special Patrol Unit', 'SPU'),
    ('Tourism Police Unit', 'TPU'),
    ('Major Crimes Unit', 'MCU'),
    ('Mobile Interdiction Unit', 'MIU'),
    ('K-9 Unit', NULL),
    ('Professional Standards Branch', 'PSB'),
    ('Deputy Officer Commanding/Deputy Commander', NULL),
    ('Officer Commanding/Commander', NULL),
    ('Regional Commander', NULL),
    ('Special Assignment', NULL),
    ('Other', NULL);

-- Seed Formations by Region
-- Northern Region formations
INSERT INTO formations (formation_name, region_id) VALUES
    ('Corozal Police Formation', (SELECT id FROM regions WHERE region_name = 'Northern Region')),
    ('Orange Walk Police Formation', (SELECT id FROM regions WHERE region_name = 'Northern Region'));

-- Western Region formations
INSERT INTO formations (formation_name, region_id) VALUES
    ('Police Headquarters - Belmopan', (SELECT id FROM regions WHERE region_name = 'Western Region')),
    ('San Ignacio Police Formation', (SELECT id FROM regions WHERE region_name = 'Western Region')),
    ('Benque Viejo Police Formation', (SELECT id FROM regions WHERE region_name = 'Western Region')),
    ('Belmopan Police Formation', (SELECT id FROM regions WHERE region_name = 'Western Region')),
    ('Roaring Creek Police Sub-Formation', (SELECT id FROM regions WHERE region_name = 'Western Region'));

-- Eastern Division formations
INSERT INTO formations (formation_name, region_id) VALUES
    ('Police Headquarters – Eastern Division', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('Precinct 1', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('Precinct 2', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('Precinct 3', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('Precinct 4', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('Ladyville Police Sub-Formation', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('Hattieville Police Sub-Formation', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('Caye Caulker Police Formation', (SELECT id FROM regions WHERE region_name = 'Eastern Division')),
    ('San Pedro Police Formation', (SELECT id FROM regions WHERE region_name = 'Eastern Division'));

-- Southern Region formations
INSERT INTO formations (formation_name, region_id) VALUES
    ('Punta Gorda Police Formation', (SELECT id FROM regions WHERE region_name = 'Southern Region')),
    ('Intermediate Southern Formation', (SELECT id FROM regions WHERE region_name = 'Southern Region')),
    ('Placencia Police Sub-Formation', (SELECT id FROM regions WHERE region_name = 'Southern Region')),
    ('Seine Bight Police Sub-Formation', (SELECT id FROM regions WHERE region_name = 'Southern Region')),
    ('Hopkins Police Sub-Formation', (SELECT id FROM regions WHERE region_name = 'Southern Region')),
    ('Dangriga Police Formation', (SELECT id FROM regions WHERE region_name = 'Southern Region'));

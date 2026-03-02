INSERT INTO pack_sizes (size, is_active, created_at, updated_at) VALUES
    (250,  true, NOW(), NOW()),
    (500,  true, NOW(), NOW()),
    (1000, true, NOW(), NOW()),
    (2000, true, NOW(), NOW()),
    (5000, true, NOW(), NOW())
ON CONFLICT (size) DO NOTHING;

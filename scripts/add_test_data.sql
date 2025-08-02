-- 添加测试数据到数据库

-- 添加测试关键词
INSERT INTO keywords (keyword, description, status, created_at, updated_at) 
VALUES ('test', '测试关键词', 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE 
    description = VALUES(description),
    status = VALUES(status),
    updated_at = VALUES(updated_at);

-- 添加测试转发目标
INSERT INTO forward_targets (name, email, status, created_at, updated_at) 
VALUES ('test_target', 'test@example.com', 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE 
    email = VALUES(email),
    status = VALUES(status),
    updated_at = VALUES(updated_at);

-- 查看插入的数据
SELECT 'Keywords:' as table_name;
SELECT * FROM keywords WHERE keyword = 'test';

SELECT 'Forward Targets:' as table_name;
SELECT * FROM forward_targets WHERE name = 'test_target';
-- 填充示例数据脚本
-- 使用 mock 目录下的 CSV 文件导入数据

-- 导入患者数据 (通过 CLI)
-- ./matcher import --type patients --path ../data/mock/patients.csv

-- 导入科室数据 (通过 CLI)
-- ./matcher import --type departments --path ../data/mock/departments.csv

-- 导入号源数据 (通过 CLI)
-- ./matcher import --type slots --path ../data/mock/slots.csv

-- 以下是直接 SQL 插入示例（用于快速测试）

-- 插入示例号源数据 (用于 2026-05-20)
INSERT INTO appointment_slot (department_id, doctor_id, date, time, total_capacity, remaining_capacity) VALUES
    (1, 1, '2026-05-20', '08:00', 10, 10),
    (1, 1, '2026-05-20', '08:30', 10, 10),
    (1, 2, '2026-05-20', '09:00', 10, 10),
    (1, 2, '2026-05-20', '09:30', 10, 10),
    (1, 1, '2026-05-20', '10:00', 10, 10),
    (1, 2, '2026-05-20', '10:30', 10, 10),
    (1, 1, '2026-05-20', '11:00', 10, 10),
    (1, 2, '2026-05-20', '11:30', 10, 10),
    (1, 1, '2026-05-20', '14:00', 10, 10),
    (1, 2, '2026-05-20', '14:30', 10, 10);

-- 插入更多号源...
-- 注意：实际使用时通过 CLI 导入 data/mock/*.csv 文件

SELECT '示例数据填充完成' AS status;
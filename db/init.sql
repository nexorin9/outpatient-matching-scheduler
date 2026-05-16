-- Outpatient Matching Scheduler 数据库初始化脚本
-- SQLite Database Initialization

-- 删除已存在的表（如果需要重新初始化）
DROP TABLE IF EXISTS allocation_log;
DROP TABLE IF EXISTS fairness_history;
DROP TABLE IF EXISTS patient_preference;
DROP TABLE IF EXISTS appointment_record;
DROP TABLE IF EXISTS appointment_slot;
DROP TABLE IF EXISTS doctor;
DROP TABLE IF EXISTS department;
DROP TABLE IF EXISTS patient;

-- 创建患者表 (Patient)
CREATE TABLE patient (
    patient_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    phone TEXT,
    registration_time DATETIME DEFAULT CURRENT_TIMESTAMP,
    priority_score REAL DEFAULT 0.0,
    status TEXT DEFAULT 'waiting'
);

-- 创建科室表 (Department)
CREATE TABLE department (
    department_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    capacity_per_hour INTEGER NOT NULL DEFAULT 10,
    open_hours TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建医生表 (Doctor)
CREATE TABLE doctor (
    doctor_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    department_id INTEGER NOT NULL,
    weekly_schedule TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (department_id) REFERENCES department(department_id)
);

-- 创建号源池表 (Appointment Slot)
CREATE TABLE appointment_slot (
    slot_id INTEGER PRIMARY KEY AUTOINCREMENT,
    department_id INTEGER NOT NULL,
    doctor_id INTEGER,
    date TEXT NOT NULL,
    time TEXT NOT NULL,
    total_capacity INTEGER NOT NULL DEFAULT 10,
    remaining_capacity INTEGER NOT NULL DEFAULT 10,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (department_id) REFERENCES department(department_id),
    FOREIGN KEY (doctor_id) REFERENCES doctor(doctor_id)
);

-- 创建预约记录表 (Appointment Record)
CREATE TABLE appointment_record (
    record_id INTEGER PRIMARY KEY AUTOINCREMENT,
    patient_id INTEGER NOT NULL,
    slot_id INTEGER NOT NULL,
    assigned_time DATETIME DEFAULT CURRENT_TIMESTAMP,
    wait_time INTEGER,
    status TEXT DEFAULT 'assigned',
    fairness_score REAL,
    FOREIGN KEY (patient_id) REFERENCES patient(patient_id),
    FOREIGN KEY (slot_id) REFERENCES appointment_slot(slot_id)
);

-- 创建患者偏好表 (Patient Preference)
CREATE TABLE patient_preference (
    preference_id INTEGER PRIMARY KEY AUTOINCREMENT,
    patient_id INTEGER NOT NULL,
    department_id INTEGER NOT NULL,
    priority_order INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (patient_id) REFERENCES patient(patient_id),
    FOREIGN KEY (department_id) REFERENCES department(department_id)
);

-- 创建公平指数历史表 (Fairness History)
CREATE TABLE fairness_history (
    history_id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT NOT NULL,
    wait_time_variance REAL,
    max_wait_time INTEGER,
    assignment_rate REAL,
    total_patients INTEGER,
    assigned_patients INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建分配日志表 (Allocation Log)
CREATE TABLE allocation_log (
    log_id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT NOT NULL,
    round INTEGER NOT NULL,
    patient_id INTEGER,
    department_id INTEGER,
    action TEXT,
    message TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX idx_slot_date ON appointment_slot(date);
CREATE INDEX idx_slot_department ON appointment_slot(department_id);
CREATE INDEX idx_record_patient ON appointment_record(patient_id);
CREATE INDEX idx_record_date ON appointment_record(assigned_time);
CREATE INDEX idx_fairness_date ON fairness_history(date);
CREATE INDEX idx_patient_preference_patient ON patient_preference(patient_id);

-- 插入示例科室数据
INSERT INTO department (name, capacity_per_hour, open_hours) VALUES
    ('内科', 10, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('外科', 8, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('儿科', 12, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('妇科', 8, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('骨科', 8, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('眼科', 6, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('耳鼻喉科', 6, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('皮肤科', 6, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('神经科', 6, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]'),
    ('心内科', 8, '[{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]');

-- 插入示例医生数据
INSERT INTO doctor (name, department_id, weekly_schedule) VALUES
    ('张医生', 1, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('李医生', 1, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('王医生', 2, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('刘医生', 2, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('陈医生', 3, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('赵医生', 3, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('孙医生', 4, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('周医生', 4, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('吴医生', 5, '{"monday": ["08:00-12:00", "14:00-17:00"]}'),
    ('郑医生', 5, '{"monday": ["08:00-12:00", "14:00-17:00"]}');

PRINT '数据库初始化完成！';
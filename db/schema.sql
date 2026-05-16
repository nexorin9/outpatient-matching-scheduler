-- Outpatient Matching Scheduler Database Schema
-- SQLite Database

-- 患者表 (Patient)
CREATE TABLE IF NOT EXISTS patient (
    patient_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    phone TEXT,
    registration_time DATETIME DEFAULT CURRENT_TIMESTAMP,
    priority_score REAL DEFAULT 0.0,
    status TEXT DEFAULT 'waiting'  -- waiting, assigned, cancelled
);

-- 科室表 (Department)
CREATE TABLE IF NOT EXISTS department (
    department_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    capacity_per_hour INTEGER NOT NULL DEFAULT 10,
    open_hours TEXT,  -- JSON: [{"start": "08:00", "end": "12:00"}, {"start": "14:00", "end": "17:00"}]
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 医生表 (Doctor)
CREATE TABLE IF NOT EXISTS doctor (
    doctor_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    department_id INTEGER NOT NULL,
    weekly_schedule TEXT,  -- JSON: {"monday": ["08:00-12:00", "14:00-17:00"], ...}
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (department_id) REFERENCES department(department_id)
);

-- 号源池表 (Appointment Slot)
CREATE TABLE IF NOT EXISTS appointment_slot (
    slot_id INTEGER PRIMARY KEY AUTOINCREMENT,
    department_id INTEGER NOT NULL,
    doctor_id INTEGER,
    date TEXT NOT NULL,  -- Format: YYYY-MM-DD
    time TEXT NOT NULL,  -- Format: HH:MM
    total_capacity INTEGER NOT NULL DEFAULT 10,
    remaining_capacity INTEGER NOT NULL DEFAULT 10,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (department_id) REFERENCES department(department_id),
    FOREIGN KEY (doctor_id) REFERENCES doctor(doctor_id)
);

-- 预约记录表 (Appointment Record)
CREATE TABLE IF NOT EXISTS appointment_record (
    record_id INTEGER PRIMARY KEY AUTOINCREMENT,
    patient_id INTEGER NOT NULL,
    slot_id INTEGER NOT NULL,
    assigned_time DATETIME DEFAULT CURRENT_TIMESTAMP,
    wait_time INTEGER,  -- 分钟
    status TEXT DEFAULT 'assigned',  -- assigned, completed, cancelled
    fairness_score REAL,
    FOREIGN KEY (patient_id) REFERENCES patient(patient_id),
    FOREIGN KEY (slot_id) REFERENCES appointment_slot(slot_id)
);

-- 患者偏好表 (Patient Preference)
CREATE TABLE IF NOT EXISTS patient_preference (
    preference_id INTEGER PRIMARY KEY AUTOINCREMENT,
    patient_id INTEGER NOT NULL,
    department_id INTEGER NOT NULL,
    priority_order INTEGER NOT NULL,  -- 1 = 首选, 2 = 次选, etc.
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (patient_id) REFERENCES patient(patient_id),
    FOREIGN KEY (department_id) REFERENCES department(department_id)
);

-- 公平指数历史表 (Fairness Metrics History)
CREATE TABLE IF NOT EXISTS fairness_history (
    history_id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT NOT NULL,
    wait_time_variance REAL,
    max_wait_time INTEGER,
    assignment_rate REAL,
    total_patients INTEGER,
    assigned_patients INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 分配日志表 (Allocation Log)
CREATE TABLE IF NOT EXISTS allocation_log (
    log_id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT NOT NULL,
    round INTEGER NOT NULL,  -- 第几轮匹配
    patient_id INTEGER,
    department_id INTEGER,
    action TEXT,  -- apply, accept, reject
    message TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_slot_date ON appointment_slot(date);
CREATE INDEX IF NOT EXISTS idx_slot_department ON appointment_slot(department_id);
CREATE INDEX IF NOT EXISTS idx_record_patient ON appointment_record(patient_id);
CREATE INDEX IF NOT EXISTS idx_record_date ON appointment_record(assigned_time);
CREATE INDEX IF NOT EXISTS idx_fairness_date ON fairness_history(date);
CREATE INDEX IF NOT EXISTS idx_patient_preference_patient ON patient_preference(patient_id);
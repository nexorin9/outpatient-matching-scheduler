// 门诊号源稳定匹配公平分配器 - 共享类型定义
// 与 Golang 侧 model 保持一致

export interface Patient {
  id: number;
  name: string;
  phone: string;
  departmentId: number;
  preferredSlots: string[];
  registrationTime: string;
}

export interface Department {
  id: number;
  name: string;
  capacityPerHour: number;
  openHours: string;
}

export interface Doctor {
  id: number;
  name: string;
  departmentId: number;
  weeklySchedule: string;
}

export interface AppointmentSlot {
  id: number;
  departmentId: number;
  doctorId: number;
  date: string;
  time: string;
  remainingCapacity: number;
}

export interface AppointmentRecord {
  recordId: number;
  patientId: number;
  slotId: number;
  assignedTime: string;
  waitTime: number;
  status: string;
}

export interface Assignment {
  patientId: number;
  slotId: number;
  departmentId: number;
  assignedTime: string;
  waitTime: number;
  status: 'pending' | 'assigned' | 'cancelled';
}

export interface FairnessMetrics {
  waitTimeVariance: number;
  maxWaitTime: number;
  assignmentRate: number;
  totalPatients: number;
  assignedPatients: number;
}

export interface AllocationResult {
  assignments: Assignment[];
  fairnessMetrics: FairnessMetrics;
  timestamp: string;
}

export interface ProgressUpdate {
  progress: number;
  message: string;
  currentPatient?: number;
  totalPatients?: number;
}
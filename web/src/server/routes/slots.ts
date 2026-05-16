import { Router, Request, Response } from 'express';
import { AppointmentSlot } from '../../shared/types';

const router = Router();

// GET /api/slots/:date - Query slots for a specific date
router.get('/:date', (req: Request, res: Response) => {
  const { date } = req.params;
  const { department } = req.query;

  // Mock slot data
  const mockSlots: AppointmentSlot[] = [];
  const departments = ['内科', '外科', '儿科', '妇科', '骨科', '眼科', '耳鼻喉科', '皮肤科', '神经科', '心脏科'];
  const times = ['08:00', '09:00', '10:00', '11:00', '14:00', '15:00', '16:00', '17:00'];

  for (let deptIdx = 0; deptIdx < departments.length; deptIdx++) {
    for (let timeIdx = 0; timeIdx < times.length; timeIdx++) {
      mockSlots.push({
        id: deptIdx * 100 + timeIdx + 1,
        departmentId: deptIdx + 1,
        doctorId: (deptIdx * 2) + (timeIdx % 2) + 1,
        date: date,
        time: times[timeIdx],
        remainingCapacity: Math.floor(Math.random() * 10) + 1
      });
    }
  }

  let results = mockSlots;
  if (department) {
    results = results.filter(s => s.departmentId === Number(department));
  }

  res.json({
    success: true,
    data: results,
    count: results.length,
    date: date
  });
});

export default router;
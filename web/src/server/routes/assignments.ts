import { Router, Request, Response } from 'express';
import { Assignment } from '../../shared/types';

const router = Router();

// GET /api/assignments - Query assignment results
router.get('/', (req: Request, res: Response) => {
  const { patientId, date, department } = req.query;

  // Mock data for demonstration
  const mockAssignments: Assignment[] = [
    {
      patientId: 1,
      slotId: 101,
      departmentId: 1,
      assignedTime: '2026-05-16 09:30:00',
      waitTime: 30,
      status: 'assigned'
    },
    {
      patientId: 2,
      slotId: 102,
      departmentId: 1,
      assignedTime: '2026-05-16 10:00:00',
      waitTime: 15,
      status: 'assigned'
    }
  ];

  let results = mockAssignments;

  if (patientId) {
    results = results.filter(a => a.patientId === Number(patientId));
  }
  if (department) {
    results = results.filter(a => a.departmentId === Number(department));
  }

  res.json({
    success: true,
    data: results,
    count: results.length
  });
});

export default router;
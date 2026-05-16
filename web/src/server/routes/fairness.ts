import { Router, Request, Response } from 'express';
import { FairnessMetrics } from '../../shared/types';

const router = Router();

// GET /api/fairness - Query fairness metrics
router.get('/', (req: Request, res: Response) => {
  const { date } = req.query;

  // Mock data for demonstration
  const mockMetrics: FairnessMetrics = {
    waitTimeVariance: 125.5,
    maxWaitTime: 45,
    assignmentRate: 0.92,
    totalPatients: 50,
    assignedPatients: 46
  };

  res.json({
    success: true,
    data: mockMetrics,
    date: date || new Date().toISOString().split('T')[0]
  });
});

// GET /api/fairness/history - Query historical fairness trends
router.get('/history', (req: Request, res: Response) => {
  const { days } = req.query;
  const daysCount = Number(days) || 30;

  // Mock historical data
  const history = [];
  for (let i = daysCount; i >= 0; i--) {
    const date = new Date();
    date.setDate(date.getDate() - i);
    history.push({
      date: date.toISOString().split('T')[0],
      waitTimeVariance: Math.random() * 200 + 50,
      assignmentRate: Math.random() * 0.3 + 0.7,
      assignedPatients: Math.floor(Math.random() * 20 + 30)
    });
  }

  res.json({
    success: true,
    data: history,
    count: history.length
  });
});

export default router;
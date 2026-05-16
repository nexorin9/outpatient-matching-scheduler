import express from 'express';
import cors from 'cors';
import dotenv from 'dotenv';
import { createServer } from 'http';
import { WebSocketServer } from 'ws';
import assignmentsRouter from './routes/assignments';
import fairnessRouter from './routes/fairness';
import assignRouter from './routes/assign';
import slotsRouter from './routes/slots';
import { setupWebSocket } from './websocket';
import logger from './logger';
import { errorHandler, requestLogger, notFoundHandler } from './middleware';

dotenv.config();

const app = express();
const PORT = process.env.PORT || 3001;

// Middleware
app.use(cors());
app.use(express.json());
app.use(requestLogger);

// Routes
app.use('/api/assignments', assignmentsRouter);
app.use('/api/fairness', fairnessRouter);
app.use('/api/assign', assignRouter);
app.use('/api/slots', slotsRouter);

// Health check
app.get('/health', (req, res) => {
  res.json({ status: 'ok', timestamp: new Date().toISOString() });
});

// Error handling
app.use(notFoundHandler);
app.use(errorHandler);

// Create HTTP server
const server = createServer(app);

// WebSocket server
const wss = new WebSocketServer({ server, path: '/ws' });
setupWebSocket(wss);

// Start server
server.listen(PORT, () => {
  logger.info(`Outpatient Matching Scheduler API running on port ${PORT}`);
  logger.info(`WebSocket server running on ws://localhost:${PORT}/ws`);
});

export default app;
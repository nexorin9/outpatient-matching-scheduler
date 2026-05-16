import { WebSocketServer, WebSocket } from 'ws';
import { ProgressUpdate } from '../shared/types';

let clients: Set<WebSocket> = new Set();

export function setupWebSocket(wss: WebSocketServer): void {
  wss.on('connection', (ws: WebSocket) => {
    console.log('[WebSocket] Client connected');
    clients.add(ws);

    ws.on('close', () => {
      console.log('[WebSocket] Client disconnected');
      clients.delete(ws);
    });

    ws.on('error', (error) => {
      console.error('[WebSocket] Error:', error);
      clients.delete(ws);
    });

    // Send welcome message
    ws.send(JSON.stringify({ type: 'connected', message: 'WebSocket connected' }));
  });
}

export function broadcastProgress(progress: ProgressUpdate): void {
  const message = JSON.stringify({ type: 'progress', ...progress });
  clients.forEach((client) => {
    if (client.readyState === WebSocket.OPEN) {
      client.send(message);
    }
  });
}

export function broadcastAssignmentComplete(result: any): void {
  const message = JSON.stringify({ type: 'assignment_complete', ...result });
  clients.forEach((client) => {
    if (client.readyState === WebSocket.OPEN) {
      client.send(message);
    }
  });
}
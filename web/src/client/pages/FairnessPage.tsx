import React, { useState, useEffect } from 'react';
import { Card, Row, Col, Statistic, Button, Space } from 'antd';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer } from 'recharts';
import { ReloadOutlined } from '@ant-design/icons';
import type { FairnessMetrics } from '../../shared/types';

export default function FairnessPage() {
  const [metrics, setMetrics] = useState<FairnessMetrics | null>(null);
  const [history, setHistory] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchFairness = async () => {
    setLoading(true);
    try {
      const response = await fetch('/api/fairness');
      const result = await response.json();
      if (result.success) {
        setMetrics(result.data);
      }
    } catch (error) {
      console.error('Failed to fetch fairness:', error);
    }
    setLoading(false);
  };

  const fetchHistory = async () => {
    try {
      const response = await fetch('/api/fairness/history?days=30');
      const result = await response.json();
      if (result.success) {
        setHistory(result.data);
      }
    } catch (error) {
      console.error('Failed to fetch history:', error);
    }
  };

  useEffect(() => {
    fetchFairness();
    fetchHistory();
  }, []);

  return (
    <Space direction="vertical" style={{ width: '100%' }} size="middle">
      <Row gutter={16}>
        <Col span={8}>
          <Card>
            <Statistic title="等待时间方差" value={metrics?.waitTimeVariance || 0} />
          </Card>
        </Col>
        <Col span={8}>
          <Card>
            <Statistic title="最大等待时间" value={metrics?.maxWaitTime || 0} suffix="分钟" />
          </Card>
        </Col>
        <Col span={8}>
          <Card>
            <Statistic title="分配率" value={(metrics?.assignmentRate || 0) * 100} suffix="%" precision={1} />
          </Card>
        </Col>
      </Row>

      <Card title="公平指数历史趋势" extra={<Button icon={<ReloadOutlined />} onClick={() => { fetchFairness(); fetchHistory(); }} loading={loading}>
        刷新
      </Button>}>
        <ResponsiveContainer width="100%" height={300}>
          <LineChart data={history}>
            <CartesianGrid strokeDasharray="3 3" />
            <XAxis dataKey="date" />
            <YAxis />
            <Tooltip />
            <Legend />
            <Line type="monotone" dataKey="waitTimeVariance" stroke="#8884d8" name="等待时间方差" />
          </LineChart>
        </ResponsiveContainer>
      </Card>
    </Space>
  );
}
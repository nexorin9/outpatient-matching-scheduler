import React, { useState, useEffect } from 'react';
import { Card, DatePicker, Select, Table, Button, message, Progress, Space } from 'antd';
import { PlayCircleOutlined } from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import type { Assignment } from '../../shared/types';

const { RangePicker } = DatePicker;

export default function AssignmentPage() {
  const [loading, setLoading] = useState(false);
  const [assignments, setAssignments] = useState<Assignment[]>([]);
  const [progress, setProgress] = useState(0);
  const [wsConnected, setWsConnected] = useState(false);

  useEffect(() => {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const ws = new WebSocket(`${protocol}//${window.location.host}/ws`);

    ws.onopen = () => {
      setWsConnected(true);
      message.success('WebSocket connected');
    };

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      if (data.type === 'progress') {
        setProgress(data.progress * 100);
      }
    };

    ws.onclose = () => setWsConnected(false);

    return () => ws.close();
  }, []);

  const columns: ColumnsType<Assignment> = [
    { title: '患者ID', dataIndex: 'patientId', key: 'patientId', width: 80 },
    { title: '号源ID', dataIndex: 'slotId', key: 'slotId', width: 80 },
    { title: '科室ID', dataIndex: 'departmentId', key: 'departmentId', width: 80 },
    { title: '分配时间', dataIndex: 'assignedTime', key: 'assignedTime' },
    { title: '等待时间', dataIndex: 'waitTime', key: 'waitTime', width: 100 },
    { title: '状态', dataIndex: 'status', key: 'status', width: 100,
      render: (status: string) => (
        <span style={{ color: status === 'assigned' ? 'green' : '#999' }}>{status}</span>
      )
    }
  ];

  const handleAssign = async () => {
    setLoading(true);
    setProgress(0);
    try {
      const response = await fetch('/api/assign', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ date: new Date().toISOString().split('T')[0] })
      });
      const result = await response.json();
      if (result.success) {
        message.success(result.message || '分配完成');
        fetchAssignments();
      }
    } catch (error) {
      message.error('分配失败');
    } finally {
      setLoading(false);
    }
  };

  const fetchAssignments = async () => {
    try {
      const response = await fetch('/api/assignments');
      const result = await response.json();
      if (result.success) {
        setAssignments(result.data);
      }
    } catch (error) {
      console.error('Failed to fetch assignments:', error);
    }
  };

  useEffect(() => {
    fetchAssignments();
  }, []);

  return (
    <div>
      <Space direction="vertical" style={{ width: '100%' }} size="middle">
        <Card title="分配管理" extra={
          <Space>
            <span style={{ color: wsConnected ? 'green' : 'red' }}>
              {wsConnected ? '● 已连接' : '○ 未连接'}
            </span>
            <Button type="primary" icon={<PlayCircleOutlined />} onClick={handleAssign} loading={loading}>
              触发分配
            </Button>
          </Space>
        }>
          {loading && <Progress percent={progress} status="active" />}
        </Card>

        <Table columns={columns} dataSource={assignments} rowKey="patientId" />
      </Space>
    </div>
  );
}
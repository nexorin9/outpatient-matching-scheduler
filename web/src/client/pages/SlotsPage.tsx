import React, { useState, useEffect } from 'react';
import { Card, Calendar, Row, Col, Statistic, Space } from 'antd';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer } from 'recharts';
import dayjs from 'dayjs';
import type { AppointmentSlot } from '../../shared/types';

const departments = ['内科', '外科', '儿科', '妇科', '骨科', '眼科', '耳鼻喉科', '皮肤科', '神经科', '心脏科'];

export default function SlotsPage() {
  const [selectedDate, setSelectedDate] = useState(new Date().toISOString().split('T')[0]);
  const [slots, setSlots] = useState<AppointmentSlot[]>([]);

  useEffect(() => {
    if (selectedDate) {
      fetchSlots(selectedDate);
    }
  }, [selectedDate]);

  const fetchSlots = async (date: string) => {
    try {
      const response = await fetch(`/api/slots/${date}`);
      const result = await response.json();
      if (result.success) {
        setSlots(result.data);
      }
    } catch (error) {
      console.error('Failed to fetch slots:', error);
    }
  };

  const chartData = slots.reduce((acc: any[], slot) => {
    const existing = acc.find((item: any) => item.time === slot.time);
    const deptName = departments[slot.departmentId - 1] || `科室${slot.departmentId}`;
    if (existing) {
      existing[deptName] = slot.remainingCapacity;
    } else {
      const newItem: any = { time: slot.time };
      newItem[deptName] = slot.remainingCapacity;
      acc.push(newItem);
    }
    return acc;
  }, []);

  return (
    <Space direction="vertical" style={{ width: '100%' }} size="middle">
      <Row gutter={16}>
        <Col span={8}>
          <Card>
            <Statistic title="总号源数" value={slots.length} />
          </Card>
        </Col>
        <Col span={8}>
          <Card>
            <Statistic title="已用号源" value={slots.filter(s => s.remainingCapacity === 0).length} />
          </Card>
        </Col>
        <Col span={8}>
          <Card>
            <Statistic title="剩余号源" value={slots.filter(s => s.remainingCapacity > 0).length} />
          </Card>
        </Col>
      </Row>

      <Card title="号源甘特图">
        <ResponsiveContainer width="100%" height={300}>
          <BarChart data={chartData}>
            <CartesianGrid strokeDasharray="3 3" />
            <XAxis dataKey="time" />
            <YAxis />
            <Tooltip />
            <Legend />
            <Bar dataKey="remainingCapacity" fill="#82ca9d" name="剩余号源" />
          </BarChart>
        </ResponsiveContainer>
        <div style={{ marginTop: 16 }}>
          <Calendar
            fullscreen={false}
            value={dayjs(selectedDate)}
            onSelect={(date) => setSelectedDate(date.format('YYYY-MM-DD'))}
          />
        </div>
      </Card>
    </Space>
  );
}
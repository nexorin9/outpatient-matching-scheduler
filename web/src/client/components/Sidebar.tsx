import React from 'react';
import { Layout, Menu } from 'antd';
import { useNavigate, useLocation } from 'react-router-dom';
import {
  TeamOutlined,
  DashboardOutlined,
  CalendarOutlined,
  ImportOutlined
} from '@ant-design/icons';

const { Sider } = Layout;

const menuItems = [
  { key: '/assignment', icon: <TeamOutlined />, label: '分配管理' },
  { key: '/fairness', icon: <DashboardOutlined />, label: '公平指数' },
  { key: '/slots', icon: <CalendarOutlined />, label: '号源查询' },
  { key: '/import', icon: <ImportOutlined />, label: '数据导入' }
];

interface SidebarProps {
  onNavigate?: () => void;
}

export function Sidebar({ onNavigate }: SidebarProps) {
  const navigate = useNavigate();
  const location = useLocation();

  const handleMenuClick = ({ key }: { key: string }) => {
    navigate(key);
    if (onNavigate) onNavigate();
  };

  return (
    <Sider theme="light" style={{ borderRight: '1px solid #f0f0f0', height: '100%' }}>
      <div style={{ padding: '16px', fontWeight: 'bold', fontSize: '16px', textAlign: 'center', borderBottom: '1px solid #f0f0f0' }}>
        门诊号源分配
      </div>
      <Menu
        mode="inline"
        selectedKeys={[location.pathname]}
        items={menuItems}
        onClick={handleMenuClick}
        style={{ borderRight: 0 }}
      />
    </Sider>
  );
}
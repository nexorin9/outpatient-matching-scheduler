import React, { useState, useEffect } from 'react';
import { Layout as AntLayout, Menu, Drawer, Button } from 'antd';
import { MenuOutlined } from '@ant-design/icons';
import { Sidebar } from './Sidebar';

const { Content } = AntLayout;

interface LayoutProps {
  children: React.ReactNode;
}

export function Layout({ children }: LayoutProps) {
  const [isMobile, setIsMobile] = useState(false);
  const [drawerVisible, setDrawerVisible] = useState(false);

  useEffect(() => {
    const checkMobile = () => {
      setIsMobile(window.innerWidth < 768);
    };
    checkMobile();
    window.addEventListener('resize', checkMobile);
    return () => window.removeEventListener('resize', checkMobile);
  }, []);

  if (isMobile) {
    return (
      <AntLayout style={{ minHeight: '100vh' }}>
        <AntLayout style={{ position: 'relative' }}>
          <Content style={{ margin: 0, padding: '16px', background: '#fff', minHeight: 'calc(100vh - 64px)' }}>
            {children}
          </Content>
        </AntLayout>
        <AntLayout style={{ position: 'fixed', top: 0, left: 0, right: 0, zIndex: 100 }}>
          <div style={{ background: '#fff', padding: '0 16px', height: 64, display: 'flex', alignItems: 'center', boxShadow: '0 2px 8px rgba(0,0,0,0.1)' }}>
            <Button
              icon={<MenuOutlined />}
              onClick={() => setDrawerVisible(true)}
              style={{ border: 'none' }}
            />
            <span style={{ marginLeft: 16, fontWeight: 'bold', fontSize: '16px' }}>
              门诊号源分配
            </span>
          </div>
        </AntLayout>
        <Drawer
          title="导航菜单"
          placement="left"
          onClose={() => setDrawerVisible(false)}
          open={drawerVisible}
          width={250}
          styles={{ body: { padding: 0 } }}
        >
          <Sidebar onNavigate={() => setDrawerVisible(false)} />
        </Drawer>
      </AntLayout>
    );
  }

  return (
    <AntLayout style={{ minHeight: '100vh' }}>
      <Sidebar />
      <AntLayout>
        <Content style={{ margin: '16px', padding: '24px', background: '#fff' }}>
          {children}
        </Content>
      </AntLayout>
    </AntLayout>
  );
}
import React, { useState } from 'react';
import { Card, Upload, Progress, Table, Space, message, List } from 'antd';
import { InboxOutlined } from '@ant-design/icons';
import type { UploadFile } from 'antd/es/upload/interface';

const { Dragger } = Upload;

export default function ImportPage() {
  const [uploading, setUploading] = useState(false);
  const [progress, setProgress] = useState(0);
  const [importResults, setImportResults] = useState<{ success: number; failed: number; type: string }[]>([]);
  const [history, setHistory] = useState<any[]>([]);

  const handleUpload = async (file: File) => {
    setUploading(true);
    setProgress(0);
    const formData = new FormData();
    formData.append('file', file);

    const timer = setInterval(() => {
      setProgress(prev => {
        if (prev >= 90) {
          clearInterval(timer);
          return prev;
        }
        return prev + 10;
      });
    }, 200);

    try {
      // Simulate upload - in real implementation, this would call the API
      await new Promise(resolve => setTimeout(resolve, 2000));
      setProgress(100);

      const result = {
        success: Math.floor(Math.random() * 50) + 10,
        failed: Math.floor(Math.random() * 5),
        type: 'patients'
      };
      setImportResults(prev => [...prev, result]);
      setHistory(prev => [{ fileName: file.name, date: new Date().toISOString(), ...result }, ...prev]);
      message.success(`导入成功: ${result.success} 条`);
    } catch (error) {
      message.error('导入失败');
    } finally {
      clearInterval(timer);
      setUploading(false);
      return false;
    }
  };

  const columns = [
    { title: '文件名', dataIndex: 'fileName', key: 'fileName' },
    { title: '导入时间', dataIndex: 'date', key: 'date' },
    { title: '成功', dataIndex: 'success', key: 'success' },
    { title: '失败', dataIndex: 'failed', key: 'failed' }
  ];

  return (
    <Space direction="vertical" style={{ width: '100%' }} size="middle">
      <Card title="数据导入">
        <Dragger accept=".csv" beforeUpload={handleUpload} showUploadList={false}>
          <p className="ant-upload-drag-icon">
            <InboxOutlined />
          </p>
          <p className="ant-upload-text">点击或拖拽 CSV 文件导入</p>
          <p className="ant-upload-hint">支持患者、科室、号源数据的 CSV 格式导入</p>
        </Dragger>
        {uploading && <Progress percent={progress} status="active" style={{ marginTop: 16 }} />}
      </Card>

      {importResults.length > 0 && (
        <Card title="导入结果">
          {importResults.map((result, idx) => (
            <div key={idx} style={{ marginBottom: 8 }}>
              {result.type}: 成功 {result.success} 条，失败 {result.failed} 条
            </div>
          ))}
        </Card>
      )}

      <Card title="导入历史">
        <Table columns={columns} dataSource={history} rowKey="fileName" size="small" />
      </Card>
    </Space>
  );
}
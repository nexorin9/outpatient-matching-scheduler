import React from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { Layout } from './components/Layout';

const AssignmentPage = React.lazy(() => import('./pages/AssignmentPage'));
const FairnessPage = React.lazy(() => import('./pages/FairnessPage'));
const SlotsPage = React.lazy(() => import('./pages/SlotsPage'));
const ImportPage = React.lazy(() => import('./pages/ImportPage'));

function App() {
  return (
    <BrowserRouter>
      <Layout>
        <React.Suspense fallback={<div>Loading...</div>}>
          <Routes>
            <Route path="/" element={<Navigate to="/assignment" replace />} />
            <Route path="/assignment" element={<AssignmentPage />} />
            <Route path="/fairness" element={<FairnessPage />} />
            <Route path="/slots" element={<SlotsPage />} />
            <Route path="/import" element={<ImportPage />} />
          </Routes>
        </React.Suspense>
      </Layout>
    </BrowserRouter>
  );
}

export default App;
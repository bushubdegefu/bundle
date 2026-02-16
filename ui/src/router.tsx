import React from 'react'
import { Routes, Route, Navigate } from 'react-router-dom'
import Layout from './components/Layout'
import InventoryDashboard from './modules/inventory/pages/Dashboard'
import WarehouseList from './modules/inventory/pages/WarehouseList'
import WarehouseDetail from './modules/inventory/pages/WarehouseDetail'

export const Router: React.FC = () => {
  return (
    <Routes>
      <Route path="/" element={<Layout />}> 
        <Route index element={<Navigate to="/inventory" replace />} />
        <Route path="inventory" element={<InventoryDashboard />} />
        <Route path="inventory/warehouses" element={<WarehouseList />} />
        <Route path="inventory/warehouses/:id" element={<WarehouseDetail />} />
      </Route>
      <Route path="*" element={<div className="p-8">Not found</div>} />
    </Routes>
  )
}

export default Router

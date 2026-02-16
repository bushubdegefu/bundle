import React from 'react'
import { NavLink } from 'react-router-dom'

const Sidebar: React.FC = () => {
  return (
    <aside className="w-64 bg-white border-r p-4">
      <div className="mb-6">
        <div className="text-sm text-slate-500">Apps</div>
        <nav className="mt-3 flex flex-col gap-2">
          <NavLink to="/inventory" className={({isActive})=> isActive? 'text-sky-600 font-semibold' : 'text-slate-700'}>Inventory</NavLink>
          <NavLink to="/erp" className="text-slate-500">ERP</NavLink>
          <NavLink to="/oms" className="text-slate-500">OMS</NavLink>
        </nav>
      </div>
      <div className="mt-6">
        <div className="text-sm text-slate-500">Inventory</div>
        <nav className="mt-3 flex flex-col gap-2">
          <NavLink to="/inventory/warehouses" className={({isActive})=> isActive? 'text-sky-600 font-semibold' : 'text-slate-700'}>Warehouses</NavLink>
          <NavLink to="/inventory/products" className="text-slate-700">Products</NavLink>
          <NavLink to="/inventory/stocks" className="text-slate-700">Stocks</NavLink>
        </nav>
      </div>
    </aside>
  )
}

export default Sidebar

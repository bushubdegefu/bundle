import React from 'react'

const Header: React.FC = () => {
  return (
    <header className="bg-white border-b px-6 py-4 flex items-center justify-between">
      <div className="flex items-center gap-4">
        <h1 className="text-lg font-semibold">Blue Bundle</h1>
        <span className="text-sm text-slate-500">Inventory</span>
      </div>
      <div className="flex items-center gap-4">
        <button className="text-sm text-slate-600 hover:text-slate-800">Help</button>
      </div>
    </header>
  )
}

export default Header

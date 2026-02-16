import React from 'react'
import { useQuery } from '@tanstack/react-query'
import inventoryService from '../../services/inventoryService'
import Card from '../../components/ui/Card'

const InventoryDashboard: React.FC = ()=>{
  const { data: low } = useQuery(['lowStock'], ()=> inventoryService.lowStockAlerts(5))

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-semibold">Inventory dashboard</h2>
      </div>

      <div className="grid grid-cols-3 gap-4">
        <Card>
          <div className="text-sm text-slate-500">Low stock alerts</div>
          <div className="mt-2 text-lg font-medium">{(low?.data?.length ?? 0)}</div>
        </Card>

        <Card>
          <div className="text-sm text-slate-500">Total warehouses</div>
          <div className="mt-2 text-lg font-medium">--</div>
        </Card>

        <Card>
          <div className="text-sm text-slate-500">Products</div>
          <div className="mt-2 text-lg font-medium">--</div>
        </Card>
      </div>

      <Card>
        <div className="text-sm text-slate-500">Recent stock movements</div>
        <div className="mt-2">(Activity timeline placeholder)</div>
      </Card>
    </div>
  )
}

export default InventoryDashboard

import React from 'react'
import { useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import inventoryService from '../../services/inventoryService'
import Card from '../../components/ui/Card'
import StockAdjustDrawer from '../components/StockAdjustDrawer'

const WarehouseDetail: React.FC = ()=>{
  const { id } = useParams()
  const { data, isLoading } = useQuery(['warehouse', id], ()=> inventoryService.getWarehouse(id!))

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold">Warehouse detail</h2>
      </div>

      <Card>
        {isLoading ? <div>Loading...</div> : (
          <div>
            <div className="text-lg font-medium">{data?.data?.name}</div>
            <div className="text-sm text-slate-500">{data?.data?.location}</div>
            <div className="mt-4">
              <StockAdjustDrawer warehouseId={id!} />
            </div>
          </div>
        )}
      </Card>

      <Card>
        <div className="text-sm text-slate-500">Stocks</div>
        <div className="mt-2">(Stocks table placeholder)</div>
      </Card>

      <Card>
        <div className="text-sm text-slate-500">Recent movements</div>
        <div className="mt-2">(Activity timeline placeholder)</div>
      </Card>
    </div>
  )
}

export default WarehouseDetail

import React from 'react'
import { useQuery } from '@tanstack/react-query'
import inventoryService from '../../services/inventoryService'
import { Link } from 'react-router-dom'
import Card from '../../components/ui/Card'
import { Button } from '../../components/ui/Button'

const WarehouseList: React.FC = ()=>{
  const { data, isLoading } = useQuery(['warehouses'], ()=> inventoryService.listWarehouses({ page:1, size: 20 }))

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold">Warehouses</h2>
        <div>
          <Button>New warehouse</Button>
        </div>
      </div>

      <Card>
        {isLoading ? <div>Loading...</div> : (
          <table className="w-full text-left">
            <thead>
              <tr className="text-sm text-slate-500">
                <th>Name</th>
                <th>Location</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {(data?.data || []).map((w: any) => (
                <tr key={w.id} className="border-t">
                  <td className="py-2"><Link to={`/inventory/warehouses/${w.id}`} className="text-sky-600">{w.name}</Link></td>
                  <td>{w.location}</td>
                  <td><Button variant="ghost">More</Button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Card>
    </div>
  )
}

export default WarehouseList

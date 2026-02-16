import React, { useState } from 'react'
import { Button } from '../../components/ui/Button'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import inventoryService from '../../services/inventoryService'

const StockAdjustDrawer: React.FC<{warehouseId: string}> = ({warehouseId})=>{
  const [open, setOpen] = useState(false)
  const [productSku, setProductSku] = useState('')
  const [quantity, setQuantity] = useState(0)
  const qc = useQueryClient()

  const mut = useMutation((payload: any)=> inventoryService.createMovement(payload), {
    onMutate: async (newData)=>{
      // optimistic UI: we could update cached stocks here
    },
    onSuccess: ()=>{
      qc.invalidateQueries(['stocks'])
      qc.invalidateQueries(['warehouse', warehouseId])
      setOpen(false)
    }
  })

  const submit = ()=>{
    mut.mutate({ warehouse_id: warehouseId, sku: productSku, quantity })
  }

  return (
    <div>
      <Button onClick={()=>setOpen(true)}>Adjust stock</Button>
      {open && (
        <div className="fixed right-6 top-16 w-96 bg-white border rounded-md shadow-lg p-4">
          <h3 className="font-semibold">Adjust stock</h3>
          <div className="mt-2">
            <label className="text-sm">Product SKU</label>
            <input className="w-full border p-2 rounded mt-1" value={productSku} onChange={e=>setProductSku(e.target.value)} />
          </div>
          <div className="mt-2">
            <label className="text-sm">Quantity</label>
            <input type="number" className="w-full border p-2 rounded mt-1" value={quantity} onChange={e=>setQuantity(Number(e.target.value))} />
          </div>
          <div className="mt-3 flex justify-end gap-2">
            <Button variant="ghost" onClick={()=>setOpen(false)}>Cancel</Button>
            <Button onClick={submit}>Submit</Button>
          </div>
        </div>
      )}
    </div>
  )
}

export default StockAdjustDrawer

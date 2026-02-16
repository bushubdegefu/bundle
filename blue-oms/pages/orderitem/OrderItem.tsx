import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Eye, Edit, Trash2, Plus, Building2, Mail, BadgeDollarSign, X, } from "lucide-react";
import { useForm } from 'react-hook-form';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import GenericStyledFilterCard from "@/components/common/GenricFilterCard";
import { FilterOption } from "@/types";
import { toast } from "sonner";
import { orderitemService } from "@/api/orderitemService"
import GenericPagination from "@/components/common/GenericPagination";
import OrderItemForm from "./OrderItemForm";


interface OrderItemData { id: uint64, order_id: *uint64, product_id: *uint64, sku: string, name_snapshot: string, quantity: int, unit_price: float64, tax_amount: float64, discount_amount: float64, total_amount: float64,
}

interface OrderItemResponse {
  data?: OrderItemData[];
  total?: number;
}



const initialFormData: Omit<OrderItemData, 'id'> = { id: "", order_id: "", product_id: "", sku: "", name_snapshot: "", quantity: "", unit_price: "", tax_amount: "", discount_amount: "", total_amount: "",
};

export default function OrderItemPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      order_id: '',
      product_id: '',
  });

  // API Call for fetching orderitems
  const {
    data: orderitemResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['orderitems', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return orderitemService.getOrderItems({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading orderitems: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching orderitems:", error);
  }

  // API mutation for adding/updating orderitems
  const updateOrderItemMutation = useMutation({
    mutationFn: (OrderItemData: any) => orderitemService.updateOrderItem(OrderItemData),
    onSuccess: () => {
      toast.success("OrderItem  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['orderitem', id] });
      queryClient.invalidateQueries({ queryKey: ['orderitems'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update OrderItem: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("OrderItem ID is missing for update.");
      return;
    }
    updateOrderItemMutation.mutate({ orderitemId: itemId, orderitemData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addOrderItemMutation = useMutation({
    mutationFn: (OrderItemData: Omit<OrderItemData, 'id'>) => orderitemService.createOrderItem(OrderItemData),
    onSuccess: () => {
      toast.success("OrderItem added successfully");
      queryClient.invalidateQueries({ queryKey: ['orderitems'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add OrderItem: ${err.message}`);
    }
  });

  const handleAddOrderItem = async (formData : any) => {
    addOrderItemMutation.mutate(formData);
  };

  const removeOrderItemMutation = useMutation({
    mutationFn: (itemId: string) => orderitemService.deleteOrderItem(itemId),
    onSuccess: () => {
      toast.success("OrderItem removed successfully");
      queryClient.invalidateQueries({ queryKey: ['orderitems'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove OrderItem: ${err.message}`);
    }
  });

 const  handleDeleteOrderItem = (Id: any)=>{
  removeOrderItemMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      order_id: '',
      product_id: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      order_id: '',
      product_id: '',
    });


    setFilters({
      order_id: '',
      product_id: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<OrderItemData | null>(null);
  const [formData, setFormData] = useState<Omit<OrderItemData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const orderitems = orderitemResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "order_id", label: "Order Id", type: "text" },
    { field: "product_id", label: "Product Id", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: OrderItemData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: OrderItemData) => {
    setSelectedItem(item);
    setActiveTab("details");
  };



  // Pagination
  const handlePageChange = (page: number) => {
    setPage(page);
  };

  if (isLoading) {
    <p>Loading</p>
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold">OrderItem  Management</h1>
        <p className="text-muted-foreground">Manage orderitems.</p>
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="overview">Overview</TabsTrigger>
          <TabsTrigger value="list">Table</TabsTrigger>
          {activeTab == "details" ?
            <TabsTrigger value="details">Details</TabsTrigger> : ""}
          {activeTab == "form" ?
          <TabsTrigger value="form">Form</TabsTrigger> : ""}
        </TabsList>
        <TabsContent value="overview">
          <Card>
            <CardHeader>
              <CardTitle>OrderItem Table</CardTitle>
              <CardDescription>
                The <code>customer</code> table stores detailed information about each registered customer, including tax identifiers, contact details, and regional data. It forms the foundation for linking shipments, billing, and communication records.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="text-sm text-muted-foreground space-y-2">
                <p>
                  This table is used to manage customer profiles for shipping operations, ensuring accurate and up-to-date data for billing, communication, and compliance purposes.
                </p>
                <p><strong>Highlights:</strong></p>
                <ul className="list-disc list-inside">
                  <li><code>tino</code>: Unique tax identification number or internal customer reference.</li>
                  <li><code>cname</code>: Full legal name of the customer or company.</li>
                  <li><code>cvat</code>: Customer’s VAT (Value Added Tax) registration number.</li>
                  <li><code>email</code>: Registered email address for communication and notifications.</li>
                  <li><code>region</code> & <code>city</code>: Geographical location of the customer.</li>
                  <li><code>businesstype</code>: Category or type of business (e.g., Importer, Exporter, Broker).</li>
                  <li><code>primaryc</code>: Name or role of the primary contact person.</li>
                  <li><code>secondaryc</code>: Secondary point of contact, used for backups or escalations.</li>
                  <li><code>created_at</code> & <code>updated_at</code>: Timestamps for record tracking.</li>
                </ul>
              </div>
            </CardContent>
          </Card>


        </TabsContent>
        <TabsContent value="list" className="space-y-6">

          <GenericStyledFilterCard
            columns={filterOptions}
            queryKey="orderitems"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>OrderItem  Records</CardTitle>
              <Button onClick={handleAdd} className="bg-shipping-blue hover:bg-shipping-blue/90">
                <Plus className="h-4 w-4 mr-2" />
                Add New
              </Button>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>ID</TableHead>
                    <TableHead>OrderID</TableHead>
                    <TableHead>ProductID</TableHead>
                    <TableHead>SKU</TableHead>
                    <TableHead>NameSnapshot</TableHead>
                    <TableHead>Quantity</TableHead>
                    <TableHead>UnitPrice</TableHead>
                    <TableHead>TaxAmount</TableHead>
                    <TableHead>DiscountAmount</TableHead>
                    <TableHead>TotalAmount</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  orderitems?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.order_id}</TableCell>
                        <TableCell>{item?.product_id}</TableCell>
                        <TableCell>{item?.sku}</TableCell>
                        <TableCell>{item?.name_snapshot}</TableCell>
                        <TableCell>{item?.quantity}</TableCell>
                        <TableCell>{item?.unit_price}</TableCell>
                        <TableCell>{item?.tax_amount}</TableCell>
                        <TableCell>{item?.discount_amount}</TableCell>
                        <TableCell>{item?.total_amount}</TableCell>
                      <TableCell>
                        <div className="flex gap-2">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleView(item)}
                          >
                            <Eye className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleEdit(item)}
                          >
                            <Edit className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleDeleteOrderItem(item?.id)}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>

              {/* Pagination under table */}
              <GenericPagination
                totalItems={ orderitemResponse?.total || 0}
                itemsPerPage={pageSize}
                currentPage={page}
                onPageChange={handlePageChange}
                onItemsPerPageChange={setPageSize}
                />
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="details" className="space-y-6">
          {selectedItem ? (
  <Card>
  <CardHeader>
    <CardTitle className="text-lg flex items-center gap-2">
      <Building2 className="w-5 h-5 text-muted-foreground" />
      OrderItem Details
    </CardTitle>
  </CardHeader>

  <CardContent>
    <div className="space-y-8">

      {/* Contact Info */}
      <section>
        <div className="grid grid-cols-2 gap-y-3 gap-x-6 text-sm">
         <div>
            <span className="text-muted-foreground font-medium">ID:</span><br />
            {selectedItem?.id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">OrderID:</span><br />
            {selectedItem?.order_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">ProductID:</span><br />
            {selectedItem?.product_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">SKU:</span><br />
            {selectedItem?.sku || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">NameSnapshot:</span><br />
            {selectedItem?.name_snapshot || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Quantity:</span><br />
            {selectedItem?.quantity || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">UnitPrice:</span><br />
            {selectedItem?.unit_price || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">TaxAmount:</span><br />
            {selectedItem?.tax_amount || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">DiscountAmount:</span><br />
            {selectedItem?.discount_amount || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">TotalAmount:</span><br />
            {selectedItem?.total_amount || "N/A"}
          </div>

        </div>
      </section>


    </div>
  </CardContent>
</Card>
) : (
  <Card>
    <CardContent className="p-8 text-center">
      <p className="text-muted-foreground">Select a orderitem  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update OrderItem ' : 'Add New OrderItem '}</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="col-span-2 mt-4 flex gap-2 justify-end">
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setActiveTab("list")}
                >
                  <X className="h-6 w-6 m-2" />
                </Button>
              </div>
              { isEditing ?
                  <OrderItemForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <OrderItemForm initialData={formData} isEditing={isEditing} onSubmit={handleAddOrderItem}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

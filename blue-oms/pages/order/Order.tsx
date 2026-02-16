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
import { orderService } from "@/api/orderService"
import GenericPagination from "@/components/common/GenericPagination";
import OrderForm from "./OrderForm";


interface OrderData { id: uint64, order_number: string, customer_id: *uint64, status: string, payment_status: string, fulfillment_status: string, currency: string, subtotal_amount: float64, tax_amount: float64, shipping_amount: float64, discount_amount: float64, total_amount: float64,
}

interface OrderResponse {
  data?: OrderData[];
  total?: number;
}



const initialFormData: Omit<OrderData, 'id'> = { id: "", order_number: "", customer_id: "", status: "", payment_status: "", fulfillment_status: "", currency: "", subtotal_amount: "", tax_amount: "", shipping_amount: "", discount_amount: "", total_amount: "",
};

export default function OrderPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      order_number: '',
      status: '',
      payment_status: '',
  });

  // API Call for fetching orders
  const {
    data: orderResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['orders', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return orderService.getOrders({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading orders: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching orders:", error);
  }

  // API mutation for adding/updating orders
  const updateOrderMutation = useMutation({
    mutationFn: (OrderData: any) => orderService.updateOrder(OrderData),
    onSuccess: () => {
      toast.success("Order  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['order', id] });
      queryClient.invalidateQueries({ queryKey: ['orders'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update Order: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("Order ID is missing for update.");
      return;
    }
    updateOrderMutation.mutate({ orderId: itemId, orderData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addOrderMutation = useMutation({
    mutationFn: (OrderData: Omit<OrderData, 'id'>) => orderService.createOrder(OrderData),
    onSuccess: () => {
      toast.success("Order added successfully");
      queryClient.invalidateQueries({ queryKey: ['orders'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add Order: ${err.message}`);
    }
  });

  const handleAddOrder = async (formData : any) => {
    addOrderMutation.mutate(formData);
  };

  const removeOrderMutation = useMutation({
    mutationFn: (itemId: string) => orderService.deleteOrder(itemId),
    onSuccess: () => {
      toast.success("Order removed successfully");
      queryClient.invalidateQueries({ queryKey: ['orders'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove Order: ${err.message}`);
    }
  });

 const  handleDeleteOrder = (Id: any)=>{
  removeOrderMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      order_number: '',
      status: '',
      payment_status: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      order_number: '',
      status: '',
      payment_status: '',
    });


    setFilters({
      order_number: '',
      status: '',
      payment_status: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<OrderData | null>(null);
  const [formData, setFormData] = useState<Omit<OrderData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const orders = orderResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "order_number", label: "Order Number", type: "text" },
    { field: "status", label: "Status", type: "text" },
    { field: "payment_status", label: "Payment Status", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: OrderData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: OrderData) => {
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
        <h1 className="text-3xl font-bold">Order  Management</h1>
        <p className="text-muted-foreground">Manage orders.</p>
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
              <CardTitle>Order Table</CardTitle>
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
            queryKey="orders"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>Order  Records</CardTitle>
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
                    <TableHead>OrderNumber</TableHead>
                    <TableHead>CustomerID</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>PaymentStatus</TableHead>
                    <TableHead>FulfillmentStatus</TableHead>
                    <TableHead>Currency</TableHead>
                    <TableHead>SubtotalAmount</TableHead>
                    <TableHead>TaxAmount</TableHead>
                    <TableHead>ShippingAmount</TableHead>
                    <TableHead>DiscountAmount</TableHead>
                    <TableHead>TotalAmount</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  orders?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.order_number}</TableCell>
                        <TableCell>{item?.customer_id}</TableCell>
                        <TableCell>{item?.status}</TableCell>
                        <TableCell>{item?.payment_status}</TableCell>
                        <TableCell>{item?.fulfillment_status}</TableCell>
                        <TableCell>{item?.currency}</TableCell>
                        <TableCell>{item?.subtotal_amount}</TableCell>
                        <TableCell>{item?.tax_amount}</TableCell>
                        <TableCell>{item?.shipping_amount}</TableCell>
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
                            onClick={() => handleDeleteOrder(item?.id)}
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
                totalItems={ orderResponse?.total || 0}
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
      Order Details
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
            <span className="text-muted-foreground font-medium">OrderNumber:</span><br />
            {selectedItem?.order_number || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">CustomerID:</span><br />
            {selectedItem?.customer_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Status:</span><br />
            {selectedItem?.status || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">PaymentStatus:</span><br />
            {selectedItem?.payment_status || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">FulfillmentStatus:</span><br />
            {selectedItem?.fulfillment_status || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Currency:</span><br />
            {selectedItem?.currency || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">SubtotalAmount:</span><br />
            {selectedItem?.subtotal_amount || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">TaxAmount:</span><br />
            {selectedItem?.tax_amount || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">ShippingAmount:</span><br />
            {selectedItem?.shipping_amount || "N/A"}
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
      <p className="text-muted-foreground">Select a order  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update Order ' : 'Add New Order '}</CardTitle>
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
                  <OrderForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <OrderForm initialData={formData} isEditing={isEditing} onSubmit={handleAddOrder}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

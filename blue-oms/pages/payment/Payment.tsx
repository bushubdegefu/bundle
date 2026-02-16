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
import { paymentService } from "@/api/paymentService"
import GenericPagination from "@/components/common/GenericPagination";
import PaymentForm from "./PaymentForm";


interface PaymentData { id: uint64, order_id: *uint64, provider: string, provider_payment_id: string, amount: float64, status: string,
}

interface PaymentResponse {
  data?: PaymentData[];
  total?: number;
}



const initialFormData: Omit<PaymentData, 'id'> = { id: "", order_id: "", provider: "", provider_payment_id: "", amount: "", status: "",
};

export default function PaymentPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      order_id: '',
      provider: '',
      status: '',
  });

  // API Call for fetching payments
  const {
    data: paymentResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['payments', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return paymentService.getPayments({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading payments: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching payments:", error);
  }

  // API mutation for adding/updating payments
  const updatePaymentMutation = useMutation({
    mutationFn: (PaymentData: any) => paymentService.updatePayment(PaymentData),
    onSuccess: () => {
      toast.success("Payment  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['payment', id] });
      queryClient.invalidateQueries({ queryKey: ['payments'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update Payment: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("Payment ID is missing for update.");
      return;
    }
    updatePaymentMutation.mutate({ paymentId: itemId, paymentData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addPaymentMutation = useMutation({
    mutationFn: (PaymentData: Omit<PaymentData, 'id'>) => paymentService.createPayment(PaymentData),
    onSuccess: () => {
      toast.success("Payment added successfully");
      queryClient.invalidateQueries({ queryKey: ['payments'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add Payment: ${err.message}`);
    }
  });

  const handleAddPayment = async (formData : any) => {
    addPaymentMutation.mutate(formData);
  };

  const removePaymentMutation = useMutation({
    mutationFn: (itemId: string) => paymentService.deletePayment(itemId),
    onSuccess: () => {
      toast.success("Payment removed successfully");
      queryClient.invalidateQueries({ queryKey: ['payments'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove Payment: ${err.message}`);
    }
  });

 const  handleDeletePayment = (Id: any)=>{
  removePaymentMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      order_id: '',
      provider: '',
      status: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      order_id: '',
      provider: '',
      status: '',
    });


    setFilters({
      order_id: '',
      provider: '',
      status: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<PaymentData | null>(null);
  const [formData, setFormData] = useState<Omit<PaymentData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const payments = paymentResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "order_id", label: "Order Id", type: "text" },
    { field: "provider", label: "Provider", type: "text" },
    { field: "status", label: "Status", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: PaymentData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: PaymentData) => {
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
        <h1 className="text-3xl font-bold">Payment  Management</h1>
        <p className="text-muted-foreground">Manage payments.</p>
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
              <CardTitle>Payment Table</CardTitle>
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
            queryKey="payments"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>Payment  Records</CardTitle>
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
                    <TableHead>Provider</TableHead>
                    <TableHead>ProviderPaymentID</TableHead>
                    <TableHead>Amount</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  payments?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.order_id}</TableCell>
                        <TableCell>{item?.provider}</TableCell>
                        <TableCell>{item?.provider_payment_id}</TableCell>
                        <TableCell>{item?.amount}</TableCell>
                        <TableCell>{item?.status}</TableCell>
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
                            onClick={() => handleDeletePayment(item?.id)}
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
                totalItems={ paymentResponse?.total || 0}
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
      Payment Details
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
            <span className="text-muted-foreground font-medium">Provider:</span><br />
            {selectedItem?.provider || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">ProviderPaymentID:</span><br />
            {selectedItem?.provider_payment_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Amount:</span><br />
            {selectedItem?.amount || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Status:</span><br />
            {selectedItem?.status || "N/A"}
          </div>

        </div>
      </section>


    </div>
  </CardContent>
</Card>
) : (
  <Card>
    <CardContent className="p-8 text-center">
      <p className="text-muted-foreground">Select a payment  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update Payment ' : 'Add New Payment '}</CardTitle>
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
                  <PaymentForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <PaymentForm initialData={formData} isEditing={isEditing} onSubmit={handleAddPayment}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

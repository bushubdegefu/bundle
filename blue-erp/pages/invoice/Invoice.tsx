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
import { invoiceService } from "@/api/invoiceService"
import GenericPagination from "@/components/common/GenericPagination";
import InvoiceForm from "./InvoiceForm";


interface InvoiceData { id: uint64, invoice_number: string, customer_id: *uint64, total_amount: float64, status: string,
}

interface InvoiceResponse {
  data?: InvoiceData[];
  total?: number;
}



const initialFormData: Omit<InvoiceData, 'id'> = { id: "", invoice_number: "", customer_id: "", total_amount: "", status: "",
};

export default function InvoicePage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      invoice_number: '',
      status: '',
  });

  // API Call for fetching invoices
  const {
    data: invoiceResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['invoices', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return invoiceService.getInvoices({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading invoices: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching invoices:", error);
  }

  // API mutation for adding/updating invoices
  const updateInvoiceMutation = useMutation({
    mutationFn: (InvoiceData: any) => invoiceService.updateInvoice(InvoiceData),
    onSuccess: () => {
      toast.success("Invoice  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['invoice', id] });
      queryClient.invalidateQueries({ queryKey: ['invoices'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update Invoice: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("Invoice ID is missing for update.");
      return;
    }
    updateInvoiceMutation.mutate({ invoiceId: itemId, invoiceData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addInvoiceMutation = useMutation({
    mutationFn: (InvoiceData: Omit<InvoiceData, 'id'>) => invoiceService.createInvoice(InvoiceData),
    onSuccess: () => {
      toast.success("Invoice added successfully");
      queryClient.invalidateQueries({ queryKey: ['invoices'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add Invoice: ${err.message}`);
    }
  });

  const handleAddInvoice = async (formData : any) => {
    addInvoiceMutation.mutate(formData);
  };

  const removeInvoiceMutation = useMutation({
    mutationFn: (itemId: string) => invoiceService.deleteInvoice(itemId),
    onSuccess: () => {
      toast.success("Invoice removed successfully");
      queryClient.invalidateQueries({ queryKey: ['invoices'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove Invoice: ${err.message}`);
    }
  });

 const  handleDeleteInvoice = (Id: any)=>{
  removeInvoiceMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      invoice_number: '',
      status: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      invoice_number: '',
      status: '',
    });


    setFilters({
      invoice_number: '',
      status: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<InvoiceData | null>(null);
  const [formData, setFormData] = useState<Omit<InvoiceData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const invoices = invoiceResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "invoice_number", label: "Invoice Number", type: "text" },
    { field: "status", label: "Status", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: InvoiceData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: InvoiceData) => {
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
        <h1 className="text-3xl font-bold">Invoice  Management</h1>
        <p className="text-muted-foreground">Manage invoices.</p>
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
              <CardTitle>Invoice Table</CardTitle>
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
            queryKey="invoices"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>Invoice  Records</CardTitle>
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
                    <TableHead>InvoiceNumber</TableHead>
                    <TableHead>CustomerID</TableHead>
                    <TableHead>TotalAmount</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  invoices?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.invoice_number}</TableCell>
                        <TableCell>{item?.customer_id}</TableCell>
                        <TableCell>{item?.total_amount}</TableCell>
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
                            onClick={() => handleDeleteInvoice(item?.id)}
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
                totalItems={ invoiceResponse?.total || 0}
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
      Invoice Details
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
            <span className="text-muted-foreground font-medium">InvoiceNumber:</span><br />
            {selectedItem?.invoice_number || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">CustomerID:</span><br />
            {selectedItem?.customer_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">TotalAmount:</span><br />
            {selectedItem?.total_amount || "N/A"}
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
      <p className="text-muted-foreground">Select a invoice  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update Invoice ' : 'Add New Invoice '}</CardTitle>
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
                  <InvoiceForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <InvoiceForm initialData={formData} isEditing={isEditing} onSubmit={handleAddInvoice}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

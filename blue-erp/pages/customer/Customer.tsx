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
import { customerService } from "@/api/customerService"
import GenericPagination from "@/components/common/GenericPagination";
import CustomerForm from "./CustomerForm";


interface CustomerData { id: uint64, uuid: string, name: string, email: string, phone: string,
}

interface CustomerResponse {
  data?: CustomerData[];
  total?: number;
}



const initialFormData: Omit<CustomerData, 'id'> = { id: "", uuid: "", name: "", email: "", phone: "",
};

export default function CustomerPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      name: '',
      email: '',
      phone: '',
  });

  // API Call for fetching customers
  const {
    data: customerResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['customers', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return customerService.getCustomers({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading customers: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching customers:", error);
  }

  // API mutation for adding/updating customers
  const updateCustomerMutation = useMutation({
    mutationFn: (CustomerData: any) => customerService.updateCustomer(CustomerData),
    onSuccess: () => {
      toast.success("Customer  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['customer', id] });
      queryClient.invalidateQueries({ queryKey: ['customers'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update Customer: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("Customer ID is missing for update.");
      return;
    }
    updateCustomerMutation.mutate({ customerId: itemId, customerData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addCustomerMutation = useMutation({
    mutationFn: (CustomerData: Omit<CustomerData, 'id'>) => customerService.createCustomer(CustomerData),
    onSuccess: () => {
      toast.success("Customer added successfully");
      queryClient.invalidateQueries({ queryKey: ['customers'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add Customer: ${err.message}`);
    }
  });

  const handleAddCustomer = async (formData : any) => {
    addCustomerMutation.mutate(formData);
  };

  const removeCustomerMutation = useMutation({
    mutationFn: (itemId: string) => customerService.deleteCustomer(itemId),
    onSuccess: () => {
      toast.success("Customer removed successfully");
      queryClient.invalidateQueries({ queryKey: ['customers'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove Customer: ${err.message}`);
    }
  });

 const  handleDeleteCustomer = (Id: any)=>{
  removeCustomerMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      name: '',
      email: '',
      phone: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      name: '',
      email: '',
      phone: '',
    });


    setFilters({
      name: '',
      email: '',
      phone: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<CustomerData | null>(null);
  const [formData, setFormData] = useState<Omit<CustomerData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const customers = customerResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "name", label: "Name", type: "text" },
    { field: "email", label: "Email", type: "text" },
    { field: "phone", label: "Phone", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: CustomerData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: CustomerData) => {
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
        <h1 className="text-3xl font-bold">Customer  Management</h1>
        <p className="text-muted-foreground">Manage customers.</p>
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
              <CardTitle>Customer Table</CardTitle>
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
            queryKey="customers"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>Customer  Records</CardTitle>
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
                    <TableHead>UUID</TableHead>
                    <TableHead>Name</TableHead>
                    <TableHead>Email</TableHead>
                    <TableHead>Phone</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  customers?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.uuid}</TableCell>
                        <TableCell>{item?.name}</TableCell>
                        <TableCell>{item?.email}</TableCell>
                        <TableCell>{item?.phone}</TableCell>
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
                            onClick={() => handleDeleteCustomer(item?.id)}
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
                totalItems={ customerResponse?.total || 0}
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
      Customer Details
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
            <span className="text-muted-foreground font-medium">UUID:</span><br />
            {selectedItem?.uuid || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Name:</span><br />
            {selectedItem?.name || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Email:</span><br />
            {selectedItem?.email || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Phone:</span><br />
            {selectedItem?.phone || "N/A"}
          </div>

        </div>
      </section>


    </div>
  </CardContent>
</Card>
) : (
  <Card>
    <CardContent className="p-8 text-center">
      <p className="text-muted-foreground">Select a customer  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update Customer ' : 'Add New Customer '}</CardTitle>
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
                  <CustomerForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <CustomerForm initialData={formData} isEditing={isEditing} onSubmit={handleAddCustomer}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

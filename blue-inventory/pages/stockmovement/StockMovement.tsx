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
import { stockmovementService } from "@/api/stockmovementService"
import GenericPagination from "@/components/common/GenericPagination";
import StockMovementForm from "./StockMovementForm";


interface StockMovementData { id: uint64, stock_id: *uint64, movement_type: string, quantity: int64, reference_type: string, reference_id: *uint64,
}

interface StockMovementResponse {
  data?: StockMovementData[];
  total?: number;
}



const initialFormData: Omit<StockMovementData, 'id'> = { id: "", stock_id: "", movement_type: "", quantity: "", reference_type: "", reference_id: "",
};

export default function StockMovementPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      reference_type: '',
      reference_id: '',
  });

  // API Call for fetching stockmovements
  const {
    data: stockmovementResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['stockmovements', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return stockmovementService.getStockMovements({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading stockmovements: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching stockmovements:", error);
  }

  // API mutation for adding/updating stockmovements
  const updateStockMovementMutation = useMutation({
    mutationFn: (StockMovementData: any) => stockmovementService.updateStockMovement(StockMovementData),
    onSuccess: () => {
      toast.success("StockMovement  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['stockmovement', id] });
      queryClient.invalidateQueries({ queryKey: ['stockmovements'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update StockMovement: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("StockMovement ID is missing for update.");
      return;
    }
    updateStockMovementMutation.mutate({ stockmovementId: itemId, stockmovementData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addStockMovementMutation = useMutation({
    mutationFn: (StockMovementData: Omit<StockMovementData, 'id'>) => stockmovementService.createStockMovement(StockMovementData),
    onSuccess: () => {
      toast.success("StockMovement added successfully");
      queryClient.invalidateQueries({ queryKey: ['stockmovements'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add StockMovement: ${err.message}`);
    }
  });

  const handleAddStockMovement = async (formData : any) => {
    addStockMovementMutation.mutate(formData);
  };

  const removeStockMovementMutation = useMutation({
    mutationFn: (itemId: string) => stockmovementService.deleteStockMovement(itemId),
    onSuccess: () => {
      toast.success("StockMovement removed successfully");
      queryClient.invalidateQueries({ queryKey: ['stockmovements'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove StockMovement: ${err.message}`);
    }
  });

 const  handleDeleteStockMovement = (Id: any)=>{
  removeStockMovementMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      reference_type: '',
      reference_id: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      reference_type: '',
      reference_id: '',
    });


    setFilters({
      reference_type: '',
      reference_id: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<StockMovementData | null>(null);
  const [formData, setFormData] = useState<Omit<StockMovementData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const stockmovements = stockmovementResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "reference_type", label: "Reference Type", type: "text" },
    { field: "reference_id", label: "Reference Id", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: StockMovementData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: StockMovementData) => {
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
        <h1 className="text-3xl font-bold">StockMovement  Management</h1>
        <p className="text-muted-foreground">Manage stockmovements.</p>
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
              <CardTitle>StockMovement Table</CardTitle>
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
            queryKey="stockmovements"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>StockMovement  Records</CardTitle>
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
                    <TableHead>StockID</TableHead>
                    <TableHead>MovementType</TableHead>
                    <TableHead>Quantity</TableHead>
                    <TableHead>ReferenceType</TableHead>
                    <TableHead>ReferenceID</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  stockmovements?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.stock_id}</TableCell>
                        <TableCell>{item?.movement_type}</TableCell>
                        <TableCell>{item?.quantity}</TableCell>
                        <TableCell>{item?.reference_type}</TableCell>
                        <TableCell>{item?.reference_id}</TableCell>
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
                            onClick={() => handleDeleteStockMovement(item?.id)}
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
                totalItems={ stockmovementResponse?.total || 0}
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
      StockMovement Details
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
            <span className="text-muted-foreground font-medium">StockID:</span><br />
            {selectedItem?.stock_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">MovementType:</span><br />
            {selectedItem?.movement_type || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Quantity:</span><br />
            {selectedItem?.quantity || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">ReferenceType:</span><br />
            {selectedItem?.reference_type || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">ReferenceID:</span><br />
            {selectedItem?.reference_id || "N/A"}
          </div>

        </div>
      </section>


    </div>
  </CardContent>
</Card>
) : (
  <Card>
    <CardContent className="p-8 text-center">
      <p className="text-muted-foreground">Select a stockmovement  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update StockMovement ' : 'Add New StockMovement '}</CardTitle>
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
                  <StockMovementForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <StockMovementForm initialData={formData} isEditing={isEditing} onSubmit={handleAddStockMovement}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

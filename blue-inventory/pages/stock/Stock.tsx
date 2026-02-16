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
import { stockService } from "@/api/stockService"
import GenericPagination from "@/components/common/GenericPagination";
import StockForm from "./StockForm";


interface StockData { id: uint64, product_id: *uint64, warehouse_id: *uint64, available_quantity: int64, reserved_quantity: int64,
}

interface StockResponse {
  data?: StockData[];
  total?: number;
}



const initialFormData: Omit<StockData, 'id'> = { id: "", product_id: "", warehouse_id: "", available_quantity: "", reserved_quantity: "",
};

export default function StockPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
  });

  // API Call for fetching stocks
  const {
    data: stockResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['stocks', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return stockService.getStocks({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading stocks: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching stocks:", error);
  }

  // API mutation for adding/updating stocks
  const updateStockMutation = useMutation({
    mutationFn: (StockData: any) => stockService.updateStock(StockData),
    onSuccess: () => {
      toast.success("Stock  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['stock', id] });
      queryClient.invalidateQueries({ queryKey: ['stocks'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update Stock: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("Stock ID is missing for update.");
      return;
    }
    updateStockMutation.mutate({ stockId: itemId, stockData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addStockMutation = useMutation({
    mutationFn: (StockData: Omit<StockData, 'id'>) => stockService.createStock(StockData),
    onSuccess: () => {
      toast.success("Stock added successfully");
      queryClient.invalidateQueries({ queryKey: ['stocks'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add Stock: ${err.message}`);
    }
  });

  const handleAddStock = async (formData : any) => {
    addStockMutation.mutate(formData);
  };

  const removeStockMutation = useMutation({
    mutationFn: (itemId: string) => stockService.deleteStock(itemId),
    onSuccess: () => {
      toast.success("Stock removed successfully");
      queryClient.invalidateQueries({ queryKey: ['stocks'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove Stock: ${err.message}`);
    }
  });

 const  handleDeleteStock = (Id: any)=>{
  removeStockMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
    });


    setFilters({
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<StockData | null>(null);
  const [formData, setFormData] = useState<Omit<StockData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const stocks = stockResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: StockData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: StockData) => {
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
        <h1 className="text-3xl font-bold">Stock  Management</h1>
        <p className="text-muted-foreground">Manage stocks.</p>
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
              <CardTitle>Stock Table</CardTitle>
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
            queryKey="stocks"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>Stock  Records</CardTitle>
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
                    <TableHead>ProductID</TableHead>
                    <TableHead>WarehouseID</TableHead>
                    <TableHead>AvailableQuantity</TableHead>
                    <TableHead>ReservedQuantity</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  stocks?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.product_id}</TableCell>
                        <TableCell>{item?.warehouse_id}</TableCell>
                        <TableCell>{item?.available_quantity}</TableCell>
                        <TableCell>{item?.reserved_quantity}</TableCell>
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
                            onClick={() => handleDeleteStock(item?.id)}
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
                totalItems={ stockResponse?.total || 0}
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
      Stock Details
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
            <span className="text-muted-foreground font-medium">ProductID:</span><br />
            {selectedItem?.product_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">WarehouseID:</span><br />
            {selectedItem?.warehouse_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">AvailableQuantity:</span><br />
            {selectedItem?.available_quantity || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">ReservedQuantity:</span><br />
            {selectedItem?.reserved_quantity || "N/A"}
          </div>

        </div>
      </section>


    </div>
  </CardContent>
</Card>
) : (
  <Card>
    <CardContent className="p-8 text-center">
      <p className="text-muted-foreground">Select a stock  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update Stock ' : 'Add New Stock '}</CardTitle>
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
                  <StockForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <StockForm initialData={formData} isEditing={isEditing} onSubmit={handleAddStock}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

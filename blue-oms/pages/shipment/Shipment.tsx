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
import { shipmentService } from "@/api/shipmentService"
import GenericPagination from "@/components/common/GenericPagination";
import ShipmentForm from "./ShipmentForm";


interface ShipmentData { id: uint64, order_id: *uint64, warehouse_id: *uint64, carrier: string, tracking_number: string, status: string,
}

interface ShipmentResponse {
  data?: ShipmentData[];
  total?: number;
}



const initialFormData: Omit<ShipmentData, 'id'> = { id: "", order_id: "", warehouse_id: "", carrier: "", tracking_number: "", status: "",
};

export default function ShipmentPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      order_id: '',
      tracking_number: '',
      status: '',
  });

  // API Call for fetching shipments
  const {
    data: shipmentResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['shipments', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return shipmentService.getShipments({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading shipments: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching shipments:", error);
  }

  // API mutation for adding/updating shipments
  const updateShipmentMutation = useMutation({
    mutationFn: (ShipmentData: any) => shipmentService.updateShipment(ShipmentData),
    onSuccess: () => {
      toast.success("Shipment  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['shipment', id] });
      queryClient.invalidateQueries({ queryKey: ['shipments'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update Shipment: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("Shipment ID is missing for update.");
      return;
    }
    updateShipmentMutation.mutate({ shipmentId: itemId, shipmentData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addShipmentMutation = useMutation({
    mutationFn: (ShipmentData: Omit<ShipmentData, 'id'>) => shipmentService.createShipment(ShipmentData),
    onSuccess: () => {
      toast.success("Shipment added successfully");
      queryClient.invalidateQueries({ queryKey: ['shipments'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add Shipment: ${err.message}`);
    }
  });

  const handleAddShipment = async (formData : any) => {
    addShipmentMutation.mutate(formData);
  };

  const removeShipmentMutation = useMutation({
    mutationFn: (itemId: string) => shipmentService.deleteShipment(itemId),
    onSuccess: () => {
      toast.success("Shipment removed successfully");
      queryClient.invalidateQueries({ queryKey: ['shipments'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove Shipment: ${err.message}`);
    }
  });

 const  handleDeleteShipment = (Id: any)=>{
  removeShipmentMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      order_id: '',
      tracking_number: '',
      status: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      order_id: '',
      tracking_number: '',
      status: '',
    });


    setFilters({
      order_id: '',
      tracking_number: '',
      status: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<ShipmentData | null>(null);
  const [formData, setFormData] = useState<Omit<ShipmentData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const shipments = shipmentResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "order_id", label: "Order Id", type: "text" },
    { field: "tracking_number", label: "Tracking Number", type: "text" },
    { field: "status", label: "Status", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: ShipmentData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: ShipmentData) => {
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
        <h1 className="text-3xl font-bold">Shipment  Management</h1>
        <p className="text-muted-foreground">Manage shipments.</p>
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
              <CardTitle>Shipment Table</CardTitle>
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
            queryKey="shipments"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>Shipment  Records</CardTitle>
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
                    <TableHead>WarehouseID</TableHead>
                    <TableHead>Carrier</TableHead>
                    <TableHead>TrackingNumber</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  shipments?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.order_id}</TableCell>
                        <TableCell>{item?.warehouse_id}</TableCell>
                        <TableCell>{item?.carrier}</TableCell>
                        <TableCell>{item?.tracking_number}</TableCell>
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
                            onClick={() => handleDeleteShipment(item?.id)}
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
                totalItems={ shipmentResponse?.total || 0}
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
      Shipment Details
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
            <span className="text-muted-foreground font-medium">WarehouseID:</span><br />
            {selectedItem?.warehouse_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Carrier:</span><br />
            {selectedItem?.carrier || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">TrackingNumber:</span><br />
            {selectedItem?.tracking_number || "N/A"}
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
      <p className="text-muted-foreground">Select a shipment  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update Shipment ' : 'Add New Shipment '}</CardTitle>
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
                  <ShipmentForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <ShipmentForm initialData={formData} isEditing={isEditing} onSubmit={handleAddShipment}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

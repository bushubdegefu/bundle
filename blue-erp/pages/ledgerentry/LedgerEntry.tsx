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
import { ledgerentryService } from "@/api/ledgerentryService"
import GenericPagination from "@/components/common/GenericPagination";
import LedgerEntryForm from "./LedgerEntryForm";


interface LedgerEntryData { id: uint64, journal_entry_id: *uint64, account_code: string, debit: float64, credit: float64,
}

interface LedgerEntryResponse {
  data?: LedgerEntryData[];
  total?: number;
}



const initialFormData: Omit<LedgerEntryData, 'id'> = { id: "", journal_entry_id: "", account_code: "", debit: "", credit: "",
};

export default function LedgerEntryPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      account_code: '',
  });

  // API Call for fetching ledgerentrys
  const {
    data: ledgerentryResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['ledgerentrys', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return ledgerentryService.getLedgerEntrys({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading ledgerentrys: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching ledgerentrys:", error);
  }

  // API mutation for adding/updating ledgerentrys
  const updateLedgerEntryMutation = useMutation({
    mutationFn: (LedgerEntryData: any) => ledgerentryService.updateLedgerEntry(LedgerEntryData),
    onSuccess: () => {
      toast.success("LedgerEntry  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['ledgerentry', id] });
      queryClient.invalidateQueries({ queryKey: ['ledgerentrys'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update LedgerEntry: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("LedgerEntry ID is missing for update.");
      return;
    }
    updateLedgerEntryMutation.mutate({ ledgerentryId: itemId, ledgerentryData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addLedgerEntryMutation = useMutation({
    mutationFn: (LedgerEntryData: Omit<LedgerEntryData, 'id'>) => ledgerentryService.createLedgerEntry(LedgerEntryData),
    onSuccess: () => {
      toast.success("LedgerEntry added successfully");
      queryClient.invalidateQueries({ queryKey: ['ledgerentrys'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add LedgerEntry: ${err.message}`);
    }
  });

  const handleAddLedgerEntry = async (formData : any) => {
    addLedgerEntryMutation.mutate(formData);
  };

  const removeLedgerEntryMutation = useMutation({
    mutationFn: (itemId: string) => ledgerentryService.deleteLedgerEntry(itemId),
    onSuccess: () => {
      toast.success("LedgerEntry removed successfully");
      queryClient.invalidateQueries({ queryKey: ['ledgerentrys'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove LedgerEntry: ${err.message}`);
    }
  });

 const  handleDeleteLedgerEntry = (Id: any)=>{
  removeLedgerEntryMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      account_code: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      account_code: '',
    });


    setFilters({
      account_code: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<LedgerEntryData | null>(null);
  const [formData, setFormData] = useState<Omit<LedgerEntryData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const ledgerentrys = ledgerentryResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "account_code", label: "Account Code", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: LedgerEntryData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: LedgerEntryData) => {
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
        <h1 className="text-3xl font-bold">LedgerEntry  Management</h1>
        <p className="text-muted-foreground">Manage ledgerentrys.</p>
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
              <CardTitle>LedgerEntry Table</CardTitle>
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
            queryKey="ledgerentrys"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>LedgerEntry  Records</CardTitle>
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
                    <TableHead>JournalEntryID</TableHead>
                    <TableHead>AccountCode</TableHead>
                    <TableHead>Debit</TableHead>
                    <TableHead>Credit</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  ledgerentrys?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.journal_entry_id}</TableCell>
                        <TableCell>{item?.account_code}</TableCell>
                        <TableCell>{item?.debit}</TableCell>
                        <TableCell>{item?.credit}</TableCell>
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
                            onClick={() => handleDeleteLedgerEntry(item?.id)}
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
                totalItems={ ledgerentryResponse?.total || 0}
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
      LedgerEntry Details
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
            <span className="text-muted-foreground font-medium">JournalEntryID:</span><br />
            {selectedItem?.journal_entry_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">AccountCode:</span><br />
            {selectedItem?.account_code || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Debit:</span><br />
            {selectedItem?.debit || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">Credit:</span><br />
            {selectedItem?.credit || "N/A"}
          </div>

        </div>
      </section>


    </div>
  </CardContent>
</Card>
) : (
  <Card>
    <CardContent className="p-8 text-center">
      <p className="text-muted-foreground">Select a ledgerentry  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update LedgerEntry ' : 'Add New LedgerEntry '}</CardTitle>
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
                  <LedgerEntryForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <LedgerEntryForm initialData={formData} isEditing={isEditing} onSubmit={handleAddLedgerEntry}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

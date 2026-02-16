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
import { journalentryService } from "@/api/journalentryService"
import GenericPagination from "@/components/common/GenericPagination";
import JournalEntryForm from "./JournalEntryForm";


interface JournalEntryData { id: uint64, reference_number: string, invoice_id: *uint64, document_type: string, status: string,
}

interface JournalEntryResponse {
  data?: JournalEntryData[];
  total?: number;
}



const initialFormData: Omit<JournalEntryData, 'id'> = { id: "", reference_number: "", invoice_id: "", document_type: "", status: "",
};

export default function JournalEntryPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const  [itemId,setItemId]=useState(null)
  const [pageSize, setPageSize] = useState(10);
  const [filters, setFilters] = useState({
      reference_number: '',
      status: '',
  });

  // API Call for fetching journalentrys
  const {
    data: journalentryResponse,
    isLoading,
    error
  } = useQuery({
    queryKey: ['journalentrys', page, pageSize, JSON.stringify(filters)],
    queryFn: async () => {
      return journalentryService.getJournalEntrys({ page, size: pageSize, ...filters });
    }
    ,
    meta: {
      onError: (err: any) => {

        toast.error(`Error loading journalentrys: ${err.message}`);
      }
    }
  });

  if (error) {
    console.error("Error fetching journalentrys:", error);
  }

  // API mutation for adding/updating journalentrys
  const updateJournalEntryMutation = useMutation({
    mutationFn: (JournalEntryData: any) => journalentryService.updateJournalEntry(JournalEntryData),
    onSuccess: () => {
      toast.success("JournalEntry  updated successfully");
      // queryClient.invalidateQueries({ queryKey: ['journalentry', id] });
      queryClient.invalidateQueries({ queryKey: ['journalentrys'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to update JournalEntry: ${err.message}`);
    }
  });

  const handleUpdate = (formData: any) => {
    console.log(formData)
    if (!itemId) {
      toast.error("JournalEntry ID is missing for update.");
      return;
    }
    updateJournalEntryMutation.mutate({ journalentryId: itemId, journalentryData: JSON.parse(JSON.stringify(formData)) });
    setActiveTab("list");
  };

  const addJournalEntryMutation = useMutation({
    mutationFn: (JournalEntryData: Omit<JournalEntryData, 'id'>) => journalentryService.createJournalEntry(JournalEntryData),
    onSuccess: () => {
      toast.success("JournalEntry added successfully");
      queryClient.invalidateQueries({ queryKey: ['journalentrys'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to add JournalEntry: ${err.message}`);
    }
  });

  const handleAddJournalEntry = async (formData : any) => {
    addJournalEntryMutation.mutate(formData);
  };

  const removeJournalEntryMutation = useMutation({
    mutationFn: (itemId: string) => journalentryService.deleteJournalEntry(itemId),
    onSuccess: () => {
      toast.success("JournalEntry removed successfully");
      queryClient.invalidateQueries({ queryKey: ['journalentrys'] });
    },
    onError: (err: any) => {
      toast.error(`Failed to remove JournalEntry: ${err.message}`);
    }
  });

 const  handleDeleteJournalEntry = (Id: any)=>{
  removeJournalEntryMutation.mutate(Id)
 }

  // Create form for filters
  const filterForm = useForm({
    defaultValues: {
      reference_number: '',
      status: '',
    }
  });

  // Clear all filters
  const clearFilters = () => {
    filterForm.reset({
      reference_number: '',
      status: '',
    });


    setFilters({
      reference_number: '',
      status: '',
    });
    setPage(1);
  };

  const [activeTab, setActiveTab] = useState("overview");
  const [selectedItem, setSelectedItem] = useState<JournalEntryData | null>(null);
  const [formData, setFormData] = useState<Omit<JournalEntryData, 'id'>>(initialFormData);
  const [isEditing, setIsEditing] = useState(false);


  const journalentrys = journalentryResponse?.data ?? [];
  // ###############

  const filterOptions: FilterOption[] = [
    { field: "reference_number", label: "Reference Number", type: "text" },
    { field: "status", label: "Status", type: "text" },

  ]


  const handleAdd = () => {
    setFormData(initialFormData);
    setIsEditing(false);
    setActiveTab("form");
  };

  const handleEdit = (item: JournalEntryData) => {
    setItemId(item.id)
    setFormData(item);
    setIsEditing(true);
    setActiveTab("form");
  };

  const handleView = (item: JournalEntryData) => {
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
        <h1 className="text-3xl font-bold">JournalEntry  Management</h1>
        <p className="text-muted-foreground">Manage journalentrys.</p>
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
              <CardTitle>JournalEntry Table</CardTitle>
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
            queryKey="journalentrys"
            setFilters={setFilters}
            setPage={setPage}
            filterForm={filterForm}
            clearFilters={clearFilters}
          />


          {/* Records Table */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>JournalEntry  Records</CardTitle>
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
                    <TableHead>ReferenceNumber</TableHead>
                    <TableHead>InvoiceID</TableHead>
                    <TableHead>DocumentType</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {  journalentrys?.map((item) => (
                    <TableRow key={item?.id}>
                        <TableCell>{item?.id}</TableCell>
                        <TableCell>{item?.reference_number}</TableCell>
                        <TableCell>{item?.invoice_id}</TableCell>
                        <TableCell>{item?.document_type}</TableCell>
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
                            onClick={() => handleDeleteJournalEntry(item?.id)}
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
                totalItems={ journalentryResponse?.total || 0}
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
      JournalEntry Details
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
            <span className="text-muted-foreground font-medium">ReferenceNumber:</span><br />
            {selectedItem?.reference_number || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">InvoiceID:</span><br />
            {selectedItem?.invoice_id || "N/A"}
          </div>
         <div>
            <span className="text-muted-foreground font-medium">DocumentType:</span><br />
            {selectedItem?.document_type || "N/A"}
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
      <p className="text-muted-foreground">Select a journalentry  to view details</p>
    </CardContent>
  </Card>
)}

        </TabsContent>

        <TabsContent value="form" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>{isEditing ? 'Update JournalEntry ' : 'Add New JournalEntry '}</CardTitle>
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
                  <JournalEntryForm initialData={formData} isEditing={isEditing} onSubmit={handleUpdate}  /> :
                  <JournalEntryForm initialData={formData} isEditing={isEditing} onSubmit={handleAddJournalEntry}  />
              }
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

    </div>
  );
}

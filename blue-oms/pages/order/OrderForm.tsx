import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { orderPostSchema, OrderFormPostValues } from "@/schemas/orderSchema";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useEffect } from "react";

type Props = {
  initialData?: OrderFormPostValues; // for editing
  onSubmit: (data: OrderFormPostValues) => void;
  isEditing?: boolean;
};

export default function OrderForm({ initialData, onSubmit, isEditing }: Props) {
  const form = useForm<OrderFormPostValues>({
    resolver: zodResolver(orderPostSchema),
    defaultValues: initialData || { id: "", order_number: "", customer_id: "", status: "", payment_status: "", fulfillment_status: "", currency: "", subtotal_amount: "", tax_amount: "", shipping_amount: "", discount_amount: "", total_amount: "",
    },
  });

  // Reset form when initialData changes (e.g. when editing a different customer)
  useEffect(() => {
    if (initialData) {
      form.reset(initialData);
    }
  }, [initialData, form]);


function onSubmitHandler(data: OrderFormPostValues) {
    onSubmit(data);
    if (!isEditing) {
      form.reset();
    }
  }

const formFields: {
    name: keyof BillOfLadingFormPostValues;
    label: string;
    type: "text" | "date" | "datetime-local" | "time" | "select" | "number";
    options?: { label: string; value: string | number }[]; // for select
    valueType?: "string" | "number"; // for type casting
    readonly?: boolean;
  }[]=[
          { name: "id", label: "ID" },
          { name: "order_number", label: "OrderNumber" },
          { name: "customer_id", label: "CustomerID" },
          { name: "status", label: "Status" },
          { name: "payment_status", label: "PaymentStatus" },
          { name: "fulfillment_status", label: "FulfillmentStatus" },
          { name: "currency", label: "Currency" },
          { name: "subtotal_amount", label: "SubtotalAmount" },
          { name: "tax_amount", label: "TaxAmount" },
          { name: "shipping_amount", label: "ShippingAmount" },
          { name: "discount_amount", label: "DiscountAmount" },
          { name: "total_amount", label: "TotalAmount" },
  ]


  function renderFormField(fieldConfig: (typeof formFields)[number]) {
    return (
      <FormField
        key={fieldConfig.name}
        control={form.control}
        name={fieldConfig.name}
        render={({ field: formField }) => {
          const value =
            fieldConfig.type === "number"
              ? formField.value ?? ""
              : (fieldConfig.type === "date" ||
                  fieldConfig.type === "datetime-local") &&
                formField.value instanceof Date
              ? fieldConfig.type === "date"
                ? formField.value.toISOString().slice(0, 10)
                : formField.value.toISOString().slice(0, 16)
              : formField.value instanceof Date
              ? formField.value.toISOString()
              : formField.value || "";

          const onChange = (e: any) => {
            const raw = e?.target?.value ?? e;
            if (fieldConfig.readonly) return;
            if (fieldConfig.valueType === "number") {
              formField.onChange(raw === "" ? undefined : Number(raw));
            } else {
              formField.onChange(raw);
            }
          };

          const commonProps = {
            ...formField,
            value,
            onChange,
          };

          return (
            <FormItem>
              <FormLabel>{fieldConfig.label}</FormLabel>
              <FormControl>
                {(() => {
                  switch (fieldConfig.type) {
                    case "select":
                      return (
                        <Select
                          disabled={fieldConfig.readonly}
                          onValueChange={(val) => {
                            if (fieldConfig.readonly) return;
                            if (fieldConfig.valueType === "number") {
                              formField.onChange(
                                val === "" ? undefined : Number(val)
                              );
                            } else {
                              formField.onChange(val);
                            }
                          }}
                          value={
                            formField.value === undefined ||
                            formField.value === null
                              ? ""
                              : String(formField.value)
                          }
                        >
                          <SelectTrigger className="w-full">
                            <SelectValue
                              placeholder={`Select ${fieldConfig.label}`}
                            />
                          </SelectTrigger>
                          <SelectContent>
                            {fieldConfig.options?.map((option) => (
                              <SelectItem
                                key={option.value}
                                value={String(option.value)}
                              >
                                {option.label}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      );

                    case "date":
                    case "datetime-local":
                      return (
                        <Popover>
                          <PopoverTrigger asChild>
                            <Button
                              variant={"outline"}
                              className={`w-full justify-start text-left font-normal ${
                                !formField.value ? "text-muted-foreground" : ""
                              }`}
                              type="button"
                              disabled={fieldConfig.readonly}
                            >
                              {formField.value
                                ? format(
                                    new Date(formField.value),
                                    fieldConfig.type === "date"
                                      ? "yyyy-MM-dd"
                                      : "yyyy-MM-dd HH:mm"
                                  )
                                : `Pick ${fieldConfig.label}`}
                            </Button>
                          </PopoverTrigger>
                          <PopoverContent className="w-auto p-0">
                            <Calendar
                              mode="single"
                              selected={
                                formField.value
                                  ? new Date(formField.value)
                                  : undefined
                              }
                              onSelect={(date: Date | undefined) => {
                                if (fieldConfig.readonly) return;
                                if (!date) {
                                  formField.onChange("");
                                } else if (fieldConfig.type === "date") {
                                  formField.onChange(
                                    date.toISOString().slice(0, 10)
                                  );
                                } else {
                                  const local = new Date(
                                    date.getTime() -
                                      date.getTimezoneOffset() * 60000
                                  )
                                    .toISOString()
                                    .slice(0, 16);
                                  formField.onChange(local);
                                }
                              }}
                            />
                          </PopoverContent>
                        </Popover>
                      );
                    case "time":
                      return (
                        <Input
                          type="time"
                          {...commonProps}
                          readOnly={fieldConfig.readonly}
                          // Only allow string format like "13:45"
                          value={
                            typeof formField.value === "string"
                              ? formField.value
                              : formField.value instanceof Date
                              ? formField.value.toISOString().slice(11, 16)
                              : ""
                          }
                          onChange={(e) => {
                            if (fieldConfig.readonly) return;
                            const val = e.target.value;
                            // Optionally parse to Date or just keep as string
                            formField.onChange(val);
                          }}
                        />
                      );

                  }
                })()}
              </FormControl>
              <FormMessage />
            </FormItem>
          );
        }}
      />
    );
  }

  return (
     <Form {...form}>
      <form
        onSubmit={form.handleSubmit(onSubmitHandler)}
        className="grid grid-cols-2 gap-4"
      >
         {formFields.map((field) => renderFormField(field))}

        <div className="col-span-2 mt-4 flex gap-2 justify-end">
          <Button type="submit" className="bg-blue-600 text-white">
            {isEditing ? "Update" : "Save"}
          </Button>
        </div>
      </form>
    </Form>
  );
}

import { z } from "zod";

const numberField = z
  .union([z.string(), z.number()])
  .transform((val) => {
    if (typeof val === "string") {
      return val === "" ? undefined : Number(val);
    }
    return val; // already a number
  })
  .refine((val) => val === undefined || !isNaN(val), {
    message: "Must be a valid number",
  });

const dateField = z
  .union([z.string(), z.date()])
  .transform((val) => {
    if (val instanceof Date) return val;
    const parsed = new Date(val);
    return isNaN(parsed.getTime()) ? undefined : parsed;
  })
  .refine((val) => val instanceof Date && !isNaN(val.getTime()), {
    message: "Invalid date",
  });

const timeField=z.string().regex(/^([01]\d|2[0-3]):([0-5]\d)$/, {
  message: "Invalid time format (HH:mm)",
});

export const orderitemPostSchema = z.object({



            sku: z.string(),

            name_snapshot: z.string(),

            quantity: numberField,

            unit_price: numberField,

            tax_amount: numberField,

            discount_amount: numberField,

            total_amount: numberField,
});

export type OrderItemFormPostValues = z.infer<typeof orderitemPostSchema>;


export const orderitemPatchSchema = z.object({



            sku: z.string(),

            name_snapshot: z.string(),

            quantity: numberField,

            unit_price: numberField,

            tax_amount: numberField,

            discount_amount: numberField,

            total_amount: numberField,
});


export type OrderItemFormPatchValues = z.infer<typeof orderitemPatchSchema>;

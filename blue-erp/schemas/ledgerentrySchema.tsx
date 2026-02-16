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

export const ledgerentryPostSchema = z.object({


            account_code: z.string(),

            debit: numberField,

            credit: numberField,
});

export type LedgerEntryFormPostValues = z.infer<typeof ledgerentryPostSchema>;


export const ledgerentryPatchSchema = z.object({


            account_code: z.string(),

            debit: numberField,

            credit: numberField,
});


export type LedgerEntryFormPatchValues = z.infer<typeof ledgerentryPatchSchema>;

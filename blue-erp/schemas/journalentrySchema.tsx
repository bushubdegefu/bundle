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

export const journalentryPostSchema = z.object({



            document_type: z.string(),

            status: z.string(),
});

export type JournalEntryFormPostValues = z.infer<typeof journalentryPostSchema>;


export const journalentryPatchSchema = z.object({



            document_type: z.string(),

            status: z.string(),
});


export type JournalEntryFormPatchValues = z.infer<typeof journalentryPatchSchema>;

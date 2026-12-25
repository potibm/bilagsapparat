import { z } from "zod";

const SentrySchema = z.object({
  dsn: z.string(),
  environment: z.string(),
  version: z.string(),
  replay_session_sample_rate: z.number().min(0).max(1).default(0),
  replay_error_sample_rate: z.number().min(0).max(1).default(1),
});

const PartySchema = z.object({
  name: z.string().min(1),
  logo: z.string().default(""),
});

const LocaleSchema = z.object({
  ui_language: z.enum(["en", "de"]),
  export_language: z.enum(["en", "de"]),
  number_locale: z.string().min(2),
  currency: z.string().length(3),
});

// VAT rates in basis points: 1900 = 19 %.
const TaxSchema = z.object({
  amount_basis: z.enum(["net", "gross"]),
  vat_rates_bp: z.array(z.number().int().min(0).max(10000)).min(1),
  default_vat_rate_bp: z.number().int().min(0).max(10000),
});

const PaymentMethodSchema = z.object({
  key: z.string().min(1),
  label: z.string().min(1),
});

const ModulesSchema = z.object({
  reimbursements: z.boolean(),
  cash_register: z.boolean(),
  sales_reconciliation: z.boolean(),
  surplus_allocation: z.boolean(),
  einvoice: z.boolean(),
});

export const AppConfigSchema = z.object({
  version: z.string(),
  environment: z.string(),
  environment_message: z.string().optional(),
  sentry: SentrySchema,
  date_locale: z.string().min(2),
  date_options: z.record(z.string(), z.any()).default({
    weekday: "long",
    hour: "2-digit",
    minute: "2-digit",
  }),
  auth: z
    .object({
      type: z.enum(["oidc"]),
      name: z.string(),
      authority: z.string(),
      client_id: z.string(),
      scope: z.string().optional(),
    })
    .optional(),
  party: PartySchema,
  locale: LocaleSchema,
  tax: TaxSchema,
  payment_methods: z.array(PaymentMethodSchema),
  modules: ModulesSchema,
  surplus_pots: z.array(z.string()).default([]),
});

export type AppConfig = z.infer<typeof AppConfigSchema>;
export type ModuleKey = keyof AppConfig["modules"];
export type PaymentMethod = z.infer<typeof PaymentMethodSchema>;

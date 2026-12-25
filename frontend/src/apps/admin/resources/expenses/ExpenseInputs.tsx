import { useEffect, useRef } from "react";
import { useFormContext, useWatch } from "react-hook-form";
import {
  ArrayInput,
  AutocompleteInput,
  DateInput,
  FormDataConsumer,
  ReferenceInput,
  SelectInput,
  SimpleFormIterator,
  TextInput,
  required,
  useCreate,
  useDataProvider,
  useRecordContext,
  useTranslate,
} from "react-admin";
import { Box, Typography } from "@mui/material";
import { useAppConfig } from "@core/config/useConfig";
import { formatMoney } from "@core/money/money";
import { MoneyInput } from "../../components/inputs/MoneyInput";
import type { AppDataProvider } from "../../providers/dataProvider";
import {
  isSettled,
  paymentStatusChoices,
  type Expense,
  type PaymentStatus,
  type TaxLine,
} from "./types";

const rateLabel = (bp: number) => `${(bp / 100).toLocaleString()} %`;

// Budget items of the selected event only (names repeat across events).
const BudgetItemInput = () => (
  <FormDataConsumer>
    {({ formData }) => (
      <ReferenceInput
        source="event_budget_item_id"
        reference="event-budget-items"
        filter={formData.event_id ? { event_id: formData.event_id } : {}}
        sort={{ field: "id", order: "ASC" }}
        perPage={500}
      >
        <AutocompleteInput optionText="name" validate={required()} />
      </ReferenceInput>
    )}
  </FormDataConsumer>
);

// Vendor from the master data; a new name can be created right here.
const VendorInput = () => {
  const [create] = useCreate();

  return (
    <ReferenceInput
      source="vendor_id"
      reference="vendors"
      sort={{ field: "name", order: "ASC" }}
    >
      <AutocompleteInput
        optionText="name"
        filterToQuery={(q) => ({ q })}
        onCreate={async (name?: string) => {
          if (!name) return undefined;
          const vendor = await create(
            "vendors",
            { data: { name } },
            { returnPromise: true },
          );
          return vendor;
        }}
        createLabel="app.expense.create_vendor_hint"
        createItemLabel="app.expense.create_vendor_item"
      />
    </ReferenceInput>
  );
};

// When a vendor is picked, prefill its usual budget item and IBAN — only into empty fields.
const VendorSuggestions = () => {
  const dataProvider = useDataProvider<AppDataProvider>();
  const { getValues, setValue } = useFormContext();
  const vendorId = useWatch({ name: "vendor_id" }) as number | null | undefined;
  const initialRef = useRef(vendorId);

  useEffect(() => {
    if (!vendorId || vendorId === initialRef.current) return;
    initialRef.current = vendorId;

    const eventId = getValues("event_id") as number | undefined;
    if (!eventId) return;

    dataProvider
      .getVendorSuggestion(vendorId, eventId)
      .then((suggestion) => {
        if (
          suggestion.event_budget_item_id &&
          !getValues("event_budget_item_id")
        ) {
          setValue("event_budget_item_id", suggestion.event_budget_item_id, {
            shouldDirty: true,
          });
        }
        if (suggestion.iban && !getValues("payee_iban")) {
          setValue("payee_iban", suggestion.iban, { shouldDirty: true });
        }
      })
      .catch(() => {
        // a suggestion is a convenience; the form works without it
      });
  }, [vendorId, dataProvider, getValues, setValue]);

  return null;
};

const TaxLineTotals = () => {
  const { locale } = useAppConfig();
  const translate = useTranslate();

  return (
    <FormDataConsumer>
      {({ formData }) => {
        const lines = (formData.tax_lines ?? []) as TaxLine[];
        const net = lines.reduce((sum, l) => sum + (l?.net_amount ?? 0), 0);
        const tax = lines.reduce(
          (sum, l) =>
            sum +
            Math.round(((l?.net_amount ?? 0) * (l?.tax_rate_bp ?? 0)) / 10000),
          0,
        );
        const money = (v: number) =>
          formatMoney(v, locale.number_locale, locale.currency);
        return (
          <Typography variant="body2" sx={{ mb: 2 }}>
            {translate("app.expense.totals", {
              net: money(net),
              tax: money(tax),
            })}{" "}
            <b>
              {translate("app.expense.gross_total", {
                gross: money(net + tax),
              })}
            </b>
          </Typography>
        );
      }}
    </FormDataConsumer>
  );
};

export const ExpenseInputs = () => {
  const { tax, payment_methods, modules } = useAppConfig();
  const rateChoices = tax.vat_rates_bp.map((bp) => ({
    id: bp,
    name: rateLabel(bp),
  }));
  const record = useRecordContext<Expense>();
  const settled = isSettled(record?.payment_status);
  // The form chooses how the expense is paid; "paid" states come from "mark as paid" only.
  const statusChoices = paymentStatusChoices.filter(
    (c) =>
      (modules.reimbursements || !c.id.startsWith("reimburse")) &&
      (settled
        ? c.id === record?.payment_status
        : !isSettled(c.id as PaymentStatus)),
  );
  const methodChoices = payment_methods.map((m) => ({
    id: m.key,
    name: m.label,
  }));

  return (
    <>
      <ReferenceInput
        source="event_id"
        reference="events"
        sort={{ field: "year", order: "DESC" }}
      >
        <SelectInput optionText="name" />
      </ReferenceInput>
      <VendorInput />
      <VendorSuggestions />
      <BudgetItemInput />
      <Box sx={{ display: "flex", gap: 2, flexWrap: "wrap", width: "100%" }}>
        <TextInput source="invoice_number" />
        <DateInput source="date" />
      </Box>
      <TextInput source="description" multiline fullWidth />

      <ArrayInput
        source="tax_lines"
        defaultValue={[
          { tax_rate_bp: Math.round(tax.default_vat_rate_bp), net_amount: 0 },
        ]}
      >
        <SimpleFormIterator inline disableReordering>
          <SelectInput
            source="tax_rate_bp"
            label="app.expense.vat_rate"
            choices={rateChoices}
            translateChoice={false}
            validate={required()}
          />
          <MoneyInput
            source="net_amount"
            label="app.expense.net"
            validate={required()}
          />
        </SimpleFormIterator>
      </ArrayInput>
      <TaxLineTotals />

      <Box sx={{ display: "flex", gap: 2, flexWrap: "wrap", width: "100%" }}>
        <SelectInput
          source="payment_status"
          label="app.expense.paid_how"
          choices={statusChoices}
          validate={required()}
          disabled={settled}
          helperText={
            settled ? "app.expense.helper_settled" : "app.expense.helper_open"
          }
        />
        <SelectInput
          source="payment_method"
          choices={methodChoices}
          translateChoice={false}
          emptyText="—"
        />
        <DateInput source="due_date" />
      </Box>
      <Box sx={{ display: "flex", gap: 2, flexWrap: "wrap", width: "100%" }}>
        <TextInput source="payee_iban" />
        <TextInput source="payment_reference" />
      </Box>
    </>
  );
};

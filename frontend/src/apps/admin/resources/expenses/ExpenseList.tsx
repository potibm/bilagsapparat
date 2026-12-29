import { useState } from "react";
import {
  BooleanInput,
  Datagrid,
  DateField,
  FunctionField,
  List,
  ReferenceInput,
  SearchInput,
  SelectField,
  SelectInput,
  TextField,
  useTranslate,
} from "react-admin";
import ReceiptLongOutlined from "@mui/icons-material/ReceiptLongOutlined";
import ReportProblemOutlined from "@mui/icons-material/ReportProblemOutlined";
import { Tooltip, Typography } from "@mui/material";
import { MoneyField } from "../../components/fields/MoneyField";
import {
  activeDocuments,
  isTransferOpen,
  paymentStatusChoices,
  reviewStatusChoices,
  type Expense,
} from "./types";

const filters = [
  <SearchInput key="q" source="q" alwaysOn />,
  <ReferenceInput
    key="event_id"
    source="event_id"
    reference="events"
    sort={{ field: "year", order: "DESC" }}
    alwaysOn
  >
    <SelectInput optionText="name" />
  </ReferenceInput>,
  <SelectInput
    key="review_status"
    source="review_status"
    choices={reviewStatusChoices}
  />,
  <SelectInput
    key="payment_status"
    source="payment_status"
    choices={paymentStatusChoices}
  />,
  <BooleanInput key="missing_receipt" source="missing_receipt" />,
  <BooleanInput key="to_transfer" source="to_transfer" />,
  <BooleanInput key="open_unreviewed" source="open_unreviewed" />,
];

// Due date of an open payment; overdue ones in red. Paid or settled expenses show nothing.
const DueDate = ({ record }: { record: Expense }) => {
  const translate = useTranslate();
  const [today] = useState(() => new Date().toISOString().slice(0, 10));
  if (!record.due_date || !isTransferOpen(record.payment_status)) return null;
  const overdue = record.due_date < today;
  return (
    <Typography
      variant="body2"
      color={overdue ? "error" : "inherit"}
      sx={{ fontWeight: overdue ? 700 : undefined }}
    >
      {new Date(record.due_date).toLocaleDateString()}
      {overdue ? ` · ${translate("app.expense.overdue")}` : ""}
    </Typography>
  );
};

const ReceiptIcon = ({ record }: { record: Expense }) => {
  const translate = useTranslate();
  if (activeDocuments(record).length > 0) {
    return (
      <Tooltip title={translate("app.expense.receipt_attached")}>
        <ReceiptLongOutlined fontSize="small" />
      </Tooltip>
    );
  }
  if (record.source === "app") {
    return (
      <Tooltip title={translate("app.expense.receipt_missing")}>
        <ReportProblemOutlined fontSize="small" color="warning" />
      </Tooltip>
    );
  }
  return null;
};

export const ExpenseList = () => (
  <List filters={filters} sort={{ field: "id", order: "DESC" }} perPage={50}>
    <Datagrid rowClick="edit" bulkActionButtons={false}>
      <DateField source="date" />
      <TextField source="vendor_name" />
      <TextField source="description" />
      <TextField source="budget_item_name" />
      <TextField source="submitted_by_name" sortable={false} />
      <MoneyField source="gross_amount" />
      <MoneyField source="net_amount" />
      <SelectField source="payment_status" choices={paymentStatusChoices} />
      <FunctionField<Expense>
        label="resources.expenses.fields.due"
        sortBy="due_date"
        render={(record) => <DueDate record={record} />}
      />
      <SelectField source="review_status" choices={reviewStatusChoices} />
      <FunctionField<Expense>
        label="resources.expenses.fields.receipt"
        render={(record) => <ReceiptIcon record={record} />}
      />
    </Datagrid>
  </List>
);

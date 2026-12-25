import {
  Datagrid,
  DateField,
  FunctionField,
  List,
  SelectField,
  Show,
  SimpleShowLayout,
  TextField,
  TopToolbar,
  Button,
  useRecordContext,
  useTranslate,
} from "react-admin";
import { Link } from "react-router";
import { Box, Typography } from "@mui/material";
import PhotoCameraOutlined from "@mui/icons-material/PhotoCameraOutlined";
import { MoneyField } from "../../components/fields/MoneyField";
import { DocumentPreview } from "../../components/documents/DocumentPreview";
import {
  activeDocuments,
  paymentStatusChoices,
  reviewStatusChoices,
  type Expense,
} from "../expenses/types";

const MyExpenseActions = () => (
  <TopToolbar>
    <Button
      component={Link}
      to="/quick"
      label="app.menu.capture"
      startIcon={<PhotoCameraOutlined />}
    />
  </TopToolbar>
);

// Every user's own receipts and where their reimbursement stands.
export const MyExpenseList = () => (
  <List
    actions={<MyExpenseActions />}
    sort={{ field: "id", order: "DESC" }}
    empty={false}
  >
    <Datagrid rowClick="show" bulkActionButtons={false}>
      <DateField source="date" />
      <TextField source="budget_item_name" />
      <TextField source="description" />
      <MoneyField source="gross_amount" />
      <SelectField source="payment_status" choices={paymentStatusChoices} />
      <SelectField source="review_status" choices={reviewStatusChoices} />
      <FunctionField<Expense>
        label="resources.my-expenses.fields.receipt"
        render={(record) => (activeDocuments(record).length > 0 ? "✓" : "—")}
      />
    </Datagrid>
  </List>
);

const MyDocuments = () => {
  const translate = useTranslate();
  const record = useRecordContext<Expense>();
  if (!record) return null;
  const documents = activeDocuments(record);

  if (documents.length === 0) {
    return (
      <Typography variant="body2" color="text.secondary">
        {translate("app.expense.no_receipt")}
      </Typography>
    );
  }

  return (
    <Box>
      {documents.map((document) => (
        <DocumentPreview
          key={document.id}
          document={document}
          scope="me"
          height={480}
        />
      ))}
    </Box>
  );
};

export const MyExpenseShow = () => (
  <Show>
    <SimpleShowLayout>
      <DateField source="date" />
      <TextField source="budget_item_name" />
      <TextField source="description" />
      <MoneyField source="gross_amount" />
      <SelectField source="payment_status" choices={paymentStatusChoices} />
      <DateField source="paid_at" />
      <SelectField source="review_status" choices={reviewStatusChoices} />
      <FunctionField
        source="review_note"
        render={(record: Expense) =>
          record.review_status === "rejected" ? record.review_note : "—"
        }
      />
      <MyDocuments />
    </SimpleShowLayout>
  </Show>
);

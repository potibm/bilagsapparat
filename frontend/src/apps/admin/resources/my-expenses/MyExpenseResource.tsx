import {
  Datagrid,
  DateField,
  FunctionField,
  List,
  SelectField,
  Show,
  SimpleList,
  SimpleShowLayout,
  TextField,
  TopToolbar,
  Button,
  useRecordContext,
  useTranslate,
} from "react-admin";
import { Link } from "react-router";
import { Box, Typography, useMediaQuery, type Theme } from "@mui/material";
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
    {/* The icon is a child: on phones react-admin shows only the children. */}
    <Button component={Link} to="/quick" label="app.menu.capture">
      <PhotoCameraOutlined />
    </Button>
  </TopToolbar>
);

// Phones get a compact list; the table would be wider than the screen.
const MyExpenseCompactList = () => {
  const translate = useTranslate();

  return (
    <SimpleList<Expense>
      rowClick="show"
      primaryText={
        <Box
          component="span"
          sx={{ display: "flex", justifyContent: "space-between", gap: 2 }}
        >
          <TextField source="budget_item_name" variant="subtitle2" />
          <MoneyField source="gross_amount" />
        </Box>
      }
      secondaryText={(record) => (
        <>
          <DateField source="date" />
          {record.description && <> · {record.description}</>}
          <br />
          <SelectField source="payment_status" choices={paymentStatusChoices} />
          {" · "}
          <SelectField source="review_status" choices={reviewStatusChoices} />
          {activeDocuments(record).length === 0 && (
            <> · {translate("app.expense.no_receipt")}</>
          )}
        </>
      )}
    />
  );
};

// Every user's own receipts and where their reimbursement stands.
export const MyExpenseList = () => {
  const isPhone = useMediaQuery<Theme>((theme) => theme.breakpoints.down("sm"));

  return (
    <List
      actions={<MyExpenseActions />}
      sort={{ field: "id", order: "DESC" }}
      empty={false}
    >
      {isPhone ? (
        <MyExpenseCompactList />
      ) : (
        <Datagrid rowClick="show" bulkActionButtons={false}>
          <DateField source="date" />
          <TextField source="budget_item_name" />
          <TextField source="description" />
          <MoneyField source="gross_amount" />
          <SelectField source="payment_status" choices={paymentStatusChoices} />
          <SelectField source="review_status" choices={reviewStatusChoices} />
          <FunctionField<Expense>
            label="resources.my-expenses.fields.receipt"
            render={(record) =>
              activeDocuments(record).length > 0 ? "✓" : "—"
            }
          />
        </Datagrid>
      )}
    </List>
  );
};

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

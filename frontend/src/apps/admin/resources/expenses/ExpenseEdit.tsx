import {
  Create,
  Edit,
  SaveButton,
  SimpleForm,
  Toolbar,
  useDataProvider,
  useNotify,
  useRecordContext,
  useRedirect,
  useTranslate,
} from "react-admin";
import type { ReactNode } from "react";
import { Alert, Box, Grid } from "@mui/material";
import type { AppDataProvider } from "../../providers/dataProvider";
import { DocumentsPanel } from "./DocumentsPanel";
import { ExpenseInputs } from "./ExpenseInputs";
import { StatusPanel } from "./StatusPanel";
import { toExpenseRequest, type Expense } from "./types";

// Reviewed and rejected expenses are read-only until reopened; imported ones always are.
const isReadOnly = (record?: Expense) =>
  !record || record.source === "import" || record.review_status !== "submitted";

// "Reviewed & next": saves the form, marks the expense as reviewed and opens the next submitted expense
// (the review inbox).
const ReviewedAndNextButton = () => {
  const record = useRecordContext<Expense>();
  const dataProvider = useDataProvider<AppDataProvider>();
  const redirect = useRedirect();
  const notify = useNotify();

  return (
    <SaveButton
      label="app.expense.reviewed_next"
      // Reviewing without changing anything is the normal case, so the button does not wait for edits.
      alwaysEnable
      type="button"
      variant="outlined"
      transform={(data: Partial<Expense>) => toExpenseRequest(data)}
      mutationOptions={{
        onSuccess: async () => {
          if (!record) return;
          try {
            await dataProvider.expenseAction(record.id, "review", {
              decision: "reviewed",
            });
          } catch (e) {
            notify((e as Error).message, { type: "error" });
            return;
          }
          const { data } = await dataProvider.getList<Expense>("expenses", {
            filter: { review_status: "submitted" },
            pagination: { page: 1, perPage: 2 },
            sort: { field: "id", order: "ASC" },
          });
          const next = data.find((expense) => expense.id !== record?.id);
          redirect(next ? `/expenses/${next.id}` : "/expenses");
        },
      }}
    />
  );
};

const EditToolbar = () => {
  const record = useRecordContext<Expense>();
  if (isReadOnly(record)) return null;

  return (
    <Toolbar sx={{ gap: 1 }}>
      <SaveButton />
      <ReviewedAndNextButton />
    </Toolbar>
  );
};

// A disabled fieldset makes every input of a read-only expense non-editable.
const ReadOnlyFieldset = ({ children }: { children: ReactNode }) => {
  const record = useRecordContext<Expense>();
  return (
    <Box
      component="fieldset"
      disabled={isReadOnly(record)}
      sx={{ border: 0, p: 0, m: 0, minWidth: 0, width: "100%" }}
    >
      {children}
    </Box>
  );
};

const ImportNotice = () => {
  const translate = useTranslate();
  const record = useRecordContext<Expense>();
  if (record?.source !== "import") return null;
  return (
    <Alert severity="info" sx={{ mb: 2, width: "100%" }}>
      {translate("app.expense.import_notice")}
    </Alert>
  );
};

export const ExpenseEdit = () => (
  <Edit
    mutationMode="pessimistic"
    transform={(data: Partial<Expense>) => toExpenseRequest(data)}
  >
    <Grid container spacing={2} sx={{ p: 2 }}>
      {/* Side by side (lg), the receipt stays in view while the form scrolls; narrower, it comes first. */}
      <Grid
        size={{ xs: 12, lg: 5 }}
        sx={{
          position: { lg: "sticky" },
          top: { lg: 64 },
          alignSelf: "flex-start",
          maxHeight: { lg: "calc(100vh - 80px)" },
          overflowY: { lg: "auto" },
        }}
      >
        <DocumentsPanel />
      </Grid>
      <Grid size={{ xs: 12, lg: 7 }}>
        <StatusPanel />
        <SimpleForm toolbar={<EditToolbar />} sx={{ p: 0 }}>
          <ImportNotice />
          <ReadOnlyFieldset>
            <ExpenseInputs />
          </ReadOnlyFieldset>
        </SimpleForm>
      </Grid>
    </Grid>
  </Edit>
);

export const ExpenseCreate = () => (
  <Create
    redirect="edit"
    transform={(data: Partial<Expense>) => toExpenseRequest(data)}
  >
    <Box>
      <SimpleForm defaultValues={{ payment_status: "invoice_open" }}>
        <ExpenseInputs />
      </SimpleForm>
    </Box>
  </Create>
);

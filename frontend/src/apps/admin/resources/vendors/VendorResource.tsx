import {
  AutocompleteInput,
  Create,
  Datagrid,
  Edit,
  List,
  NumberField,
  ReferenceField,
  ReferenceInput,
  SearchInput,
  SimpleForm,
  TextField,
  TextInput,
  required,
} from "react-admin";

const VendorInputs = () => (
  <>
    <TextInput source="name" validate={required()} />
    <TextInput source="iban" helperText="resources.vendors.helpers.iban" />
    <TextInput
      source="payee_name"
      helperText="resources.vendors.helpers.payee_name"
    />
    <ReferenceInput
      source="default_budget_item_id"
      reference="budget-items"
      sort={{ field: "name", order: "ASC" }}
    >
      <AutocompleteInput
        optionText="name"
        filterToQuery={(q) => ({ q })}
        helperText="resources.vendors.helpers.default_budget_item_id"
      />
    </ReferenceInput>
    <TextInput source="notes" multiline fullWidth />
  </>
);

export const VendorList = () => (
  <List
    filters={[<SearchInput key="q" source="q" alwaysOn />]}
    sort={{ field: "name", order: "ASC" }}
    perPage={50}
  >
    <Datagrid rowClick="edit" bulkActionButtons={false}>
      <TextField source="name" />
      <TextField source="iban" />
      <ReferenceField
        source="default_budget_item_id"
        reference="budget-items"
        emptyText="—"
      />
      <NumberField source="expense_count" sortable={false} />
    </Datagrid>
  </List>
);

export const VendorCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <VendorInputs />
    </SimpleForm>
  </Create>
);

export const VendorEdit = () => (
  <Edit mutationMode="pessimistic">
    <SimpleForm>
      <VendorInputs />
    </SimpleForm>
  </Edit>
);

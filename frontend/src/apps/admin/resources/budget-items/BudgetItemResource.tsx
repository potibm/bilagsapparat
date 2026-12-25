import {
  BooleanField,
  BooleanInput,
  Create,
  Datagrid,
  Edit,
  List,
  ReferenceField,
  ReferenceInput,
  SelectInput,
  SimpleForm,
  TextField,
  TextInput,
  regex,
  required,
} from "react-admin";

const validateKey = [
  required(),
  regex(/^[a-z][a-z0-9_]*$/, "app.validation.snake_case"),
];

const BudgetItemInputs = () => (
  <>
    <TextInput
      source="key"
      validate={validateKey}
      helperText="resources.budget-items.helpers.key"
    />
    <TextInput source="name" validate={required()} />
    <ReferenceInput source="category_id" reference="categories">
      <SelectInput optionText="name" validate={required()} />
    </ReferenceInput>
    <BooleanInput
      source="recurring"
      defaultValue={true}
      helperText="resources.budget-items.helpers.recurring"
    />
    <BooleanInput
      source="is_fallback"
      helperText="resources.budget-items.helpers.is_fallback"
    />
  </>
);

const filters = [
  <ReferenceInput
    key="category_id"
    source="category_id"
    reference="categories"
    alwaysOn
  >
    <SelectInput optionText="name" />
  </ReferenceInput>,
];

export const BudgetItemList = () => (
  <List sort={{ field: "name", order: "ASC" }} filters={filters}>
    <Datagrid rowClick="edit" bulkActionButtons={false}>
      <TextField source="name" />
      <TextField source="key" />
      <ReferenceField source="category_id" reference="categories" />
      <BooleanField source="recurring" />
      <BooleanField source="is_fallback" />
    </Datagrid>
  </List>
);

export const BudgetItemCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <BudgetItemInputs />
    </SimpleForm>
  </Create>
);

export const BudgetItemEdit = () => (
  <Edit mutationMode="pessimistic">
    <SimpleForm>
      <BudgetItemInputs />
    </SimpleForm>
  </Edit>
);

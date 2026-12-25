import {
  Create,
  Datagrid,
  Edit,
  List,
  NumberField,
  NumberInput,
  SimpleForm,
  TextField,
  TextInput,
  required,
} from "react-admin";

const CategoryInputs = () => (
  <>
    <TextInput source="name" validate={required()} />
    <NumberInput
      source="position"
      defaultValue={0}
      helperText="resources.categories.helpers.position"
    />
  </>
);

export const CategoryList = () => (
  <List sort={{ field: "position", order: "ASC" }}>
    <Datagrid rowClick="edit" bulkActionButtons={false}>
      <TextField source="name" />
      <NumberField source="position" />
    </Datagrid>
  </List>
);

export const CategoryCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <CategoryInputs />
    </SimpleForm>
  </Create>
);

export const CategoryEdit = () => (
  <Edit mutationMode="pessimistic">
    <SimpleForm>
      <CategoryInputs />
    </SimpleForm>
  </Edit>
);

import {
  AutocompleteInput,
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
  required,
} from "react-admin";
import { MoneyField } from "../../components/fields/MoneyField";
import { MoneyInput } from "../../components/inputs/MoneyInput";

const filters = [
  <ReferenceInput
    key="event_id"
    source="event_id"
    reference="events"
    sort={{ field: "year", order: "DESC" }}
    alwaysOn
  >
    <SelectInput optionText="name" />
  </ReferenceInput>,
  <BooleanInput key="is_complete" source="is_complete" />,
];

export const EventBudgetItemList = () => (
  <List filters={filters} sort={{ field: "id", order: "ASC" }} perPage={50}>
    <Datagrid rowClick="edit" bulkActionButtons={false}>
      <ReferenceField source="event_id" reference="events" />
      <ReferenceField source="master_budget_item_id" reference="budget-items" />
      <MoneyField source="forecast_amount" />
      <MoneyField source="actual" />
      <MoneyField source="effective" />
      <BooleanField source="is_complete" />
    </Datagrid>
  </List>
);

const EventBudgetItemInputs = () => (
  <>
    <ReferenceInput
      source="event_id"
      reference="events"
      sort={{ field: "year", order: "DESC" }}
    >
      <SelectInput optionText="name" validate={required()} />
    </ReferenceInput>
    <ReferenceInput
      source="master_budget_item_id"
      reference="budget-items"
      sort={{ field: "name", order: "ASC" }}
      perPage={500}
    >
      <AutocompleteInput optionText="name" validate={required()} />
    </ReferenceInput>
    <MoneyInput source="forecast_amount" defaultValue={0} />
    <BooleanInput
      source="is_complete"
      helperText="resources.event-budget-items.helpers.is_complete"
    />
  </>
);

export const EventBudgetItemCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <EventBudgetItemInputs />
    </SimpleForm>
  </Create>
);

export const EventBudgetItemEdit = () => (
  <Edit mutationMode="pessimistic" redirect="list">
    <SimpleForm>
      <EventBudgetItemInputs />
    </SimpleForm>
  </Edit>
);

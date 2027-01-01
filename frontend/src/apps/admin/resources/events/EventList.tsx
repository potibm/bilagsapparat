import {
  BooleanField,
  Datagrid,
  DateField,
  List,
  NumberField,
  SelectField,
  SelectInput,
  TextField,
} from "react-admin";
import { eventStatusChoices } from "./types";

const filters = [
  <SelectInput
    key="status"
    source="status"
    choices={eventStatusChoices}
    alwaysOn
  />,
];

export const EventList = () => (
  <List sort={{ field: "year", order: "DESC" }} filters={filters}>
    <Datagrid rowClick="edit" bulkActionButtons={false}>
      <TextField source="name" />
      <NumberField source="year" options={{ useGrouping: false }} />
      <DateField source="starts_at" />
      <DateField source="ends_at" />
      <SelectField source="status" choices={eventStatusChoices} />
      <BooleanField source="is_active" />
    </Datagrid>
  </List>
);

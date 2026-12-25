import {
  BooleanField,
  Datagrid,
  DateField,
  EmailField,
  List,
  TextField,
} from "react-admin";

// Read-only: users appear on their first login; role and name come from the identity provider.
export const UserList = () => (
  <List sort={{ field: "name", order: "ASC" }}>
    <Datagrid bulkActionButtons={false} rowClick={false}>
      <TextField source="name" />
      <EmailField source="email" />
      <BooleanField source="is_admin" />
      <DateField source="last_seen_at" showTime />
      <TextField source="payout_iban" />
      <TextField source="payout_paypal" />
    </Datagrid>
  </List>
);

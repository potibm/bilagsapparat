import { Create, SimpleForm } from "react-admin";
import { EventInputs } from "./EventInputs";

export const EventCreate = () => (
  <Create redirect="edit">
    <SimpleForm>
      <EventInputs />
    </SimpleForm>
  </Create>
);

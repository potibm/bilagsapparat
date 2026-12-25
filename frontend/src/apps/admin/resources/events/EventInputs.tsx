import {
  DateInput,
  NumberInput,
  SelectInput,
  TextInput,
  maxValue,
  minValue,
  required,
} from "react-admin";
import { eventStatusChoices } from "./types";

export const EventInputs = () => (
  <>
    <TextInput source="name" validate={required()} />
    <NumberInput
      source="year"
      validate={[required(), minValue(1980), maxValue(2200)]}
    />
    <DateInput source="starts_at" />
    <DateInput source="ends_at" />
    <SelectInput
      source="status"
      choices={eventStatusChoices}
      defaultValue="planning"
      validate={required()}
    />
  </>
);

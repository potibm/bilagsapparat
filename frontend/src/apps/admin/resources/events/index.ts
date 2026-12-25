import EventOutlined from "@mui/icons-material/EventOutlined";
import { EventList } from "./EventList";
import { EventCreate } from "./EventCreate";
import { EventEdit } from "./EventEdit";
import type { Event } from "./types";

export default {
  name: "events",
  icon: EventOutlined,
  list: EventList,
  create: EventCreate,
  edit: EventEdit,
  recordRepresentation: (record: Event) => record.name,
};

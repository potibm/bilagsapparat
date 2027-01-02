export type EventStatus = "planning" | "running" | "closing" | "locked";

export interface Event {
  id: number;
  name: string;
  year: number;
  starts_at: string | null;
  ends_at: string | null;
  status: EventStatus;
  is_active: boolean;
}

export const eventStatusChoices = [
  { id: "planning", name: "app.choices.event_status.planning" },
  { id: "running", name: "app.choices.event_status.running" },
  { id: "closing", name: "app.choices.event_status.closing" },
  { id: "locked", name: "app.choices.event_status.locked" },
];

import { Navigate } from "react-router";
import { Loading, useGetList, useTranslate } from "react-admin";
import { Alert } from "@mui/material";

interface EventSummary {
  id: number;
  year: number;
  status: string;
}

// "Closing" in the menu: opens the closing of the current event — the newest one that is not locked yet,
// else the newest. Handovers can be recorded there during the party.
export const CurrentClosingPage = () => {
  const translate = useTranslate();
  const { data, isPending, error } = useGetList<EventSummary>("events", {
    pagination: { page: 1, perPage: 20 },
    sort: { field: "year", order: "DESC" },
  });

  if (isPending) return <Loading />;
  if (error) return <Alert severity="error">{error.message}</Alert>;

  const current = data?.find((e) => e.status !== "locked") ?? data?.[0];
  if (!current) {
    return <Alert severity="info">{translate("app.home.no_event")}</Alert>;
  }

  return <Navigate to={`/events/${current.id}/closing`} replace />;
};

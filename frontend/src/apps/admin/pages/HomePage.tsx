import { Link } from "react-router";
import { Title, useGetList, usePermissions, useTranslate } from "react-admin";
import {
  Box,
  Button,
  Card,
  CardContent,
  Stack,
  Typography,
} from "@mui/material";
import PhotoCameraOutlined from "@mui/icons-material/PhotoCameraOutlined";
import { isAdmin } from "../providers/permissions";
import { MemberHome } from "./MemberHome";
import type { Event } from "../resources/events/types";

const filterLink = (filter: Record<string, unknown>, sort?: string) =>
  `/expenses?filter=${encodeURIComponent(JSON.stringify(filter))}` +
  (sort ? `&sort=${sort}&order=ASC` : "");

// A work queue: link to the filtered expense list with the number of entries in it.
const QueueButton = ({
  label,
  filter,
  sort,
}: {
  label: string;
  filter: Record<string, unknown>;
  sort?: string;
}) => {
  const { total, isPending } = useGetList("expenses", {
    pagination: { page: 1, perPage: 1 },
    filter,
  });

  const count = total ?? 0;

  return (
    <Button
      component={Link}
      to={filterLink(filter, sort)}
      variant="outlined"
      endIcon={
        <Box
          component="span"
          sx={{
            minWidth: 24,
            height: 22,
            px: 0.75,
            borderRadius: 11,
            display: "inline-flex",
            alignItems: "center",
            justifyContent: "center",
            fontSize: "0.75rem",
            fontWeight: 700,
            lineHeight: 1,
            // Something to do: warning colour; empty queue: a quiet grey pill.
            bgcolor: count > 0 ? "warning.main" : "action.selected",
            color: count > 0 ? "warning.contrastText" : "text.secondary",
          }}
        >
          {isPending ? "…" : count}
        </Box>
      }
    >
      {label}
    </Button>
  );
};

// Open invoices and reimbursements that are not reviewed yet, so they are missing from "To transfer".
const UnreviewedHint = () => {
  const translate = useTranslate();
  const filter = { open_unreviewed: true };
  const { total } = useGetList("expenses", {
    pagination: { page: 1, perPage: 1 },
    filter,
  });
  if (!total) return null;

  return (
    <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
      <Link to={filterLink(filter)}>
        {translate("app.home.unreviewed", { smart_count: total })}
      </Link>{" "}
      {translate("app.home.unreviewed_after", { smart_count: total })}
    </Typography>
  );
};

// Where new receipts go; changed on the event page.
export const ActiveEventHint = () => {
  const translate = useTranslate();
  const { data, isPending, error } = useGetList<Event>("events", {
    pagination: { page: 1, perPage: 1 },
    filter: { is_active: true },
  });
  // A failed request says nothing about the events: claim neither.
  if (isPending || error) return null;
  const event = data?.[0];

  return (
    <Typography variant="body2" color="text.secondary" sx={{ mt: 2 }}>
      {event ? (
        <>
          {translate("app.home.receipts_go_to")}{" "}
          <Link to={`/events/${event.id}`}>{event.name}</Link>
        </>
      ) : (
        translate("app.home.no_active_event")
      )}
    </Typography>
  );
};

// Landing page: admins get the work queues, members their own overview.
export const HomePage = () => {
  const { permissions, isPending } = usePermissions();
  const translate = useTranslate();

  if (isPending) return null;
  if (!isAdmin(permissions)) return <MemberHome />;

  return (
    <Card sx={{ mt: 2 }}>
      <Title title="app.home.title" />
      <CardContent>
        <Typography variant="h6" sx={{ mb: 2 }}>
          {translate("app.home.attention")}
        </Typography>
        <Stack
          direction={{ xs: "column", sm: "row" }}
          spacing={1}
          sx={{ alignItems: { sm: "center" } }}
        >
          <Button
            variant="contained"
            component={Link}
            to="/quick"
            startIcon={<PhotoCameraOutlined />}
          >
            {translate("app.menu.capture")}
          </Button>
          <QueueButton
            label={translate("app.home.review_inbox")}
            filter={{ review_status: "submitted" }}
          />
          <QueueButton
            label={translate("app.home.to_transfer")}
            filter={{ to_transfer: true }}
            sort="due_date"
          />
          <QueueButton
            label={translate("app.home.missing_receipts")}
            filter={{ missing_receipt: true }}
          />
        </Stack>
        <UnreviewedHint />
        <ActiveEventHint />
      </CardContent>
    </Card>
  );
};

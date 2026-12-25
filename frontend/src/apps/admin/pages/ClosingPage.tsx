import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import {
  Loading,
  Title,
  useDataProvider,
  useGetList,
  useTranslate,
} from "react-admin";
import {
  Alert,
  Box,
  Button,
  Grid,
  MenuItem,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import type { AppDataProvider } from "../providers/dataProvider";
import type { Closing } from "./closing/types";
import { SummaryCard } from "./closing/SummaryCard";
import { IncomeCard } from "./closing/IncomeCard";
import {
  CashResultCard,
  FinalCountCard,
  OpeningBalanceCard,
} from "./closing/CashRegisterCard";
import { HandoversCard } from "./closing/HandoversCard";
import { ChecksCard } from "./closing/ChecksCard";
import { ControlFiguresCard } from "./closing/ControlFiguresCard";
import { DecisionCard } from "./closing/DecisionCard";

// Switches the closing page to another event.
const EventSwitcher = ({ current }: { current: number }) => {
  const navigate = useNavigate();
  const translate = useTranslate();
  const { data } = useGetList<{ id: number; name: string }>("events", {
    pagination: { page: 1, perPage: 50 },
    sort: { field: "year", order: "DESC" },
  });
  if (!data || data.length < 2) return null;

  return (
    <TextField
      select
      size="small"
      label={translate("app.closing.event")}
      value={current}
      onChange={(e) => navigate(`/events/${e.target.value}/closing`)}
      sx={{ minWidth: 180 }}
    >
      {data.map((event) => (
        <MenuItem key={event.id} value={event.id}>
          {event.name}
        </MenuItem>
      ))}
    </TextField>
  );
};

// The closing of an event (CONCEPT.md, workflow C): income, cash register, checks and the decision on the
// surplus. Everything is computed by the backend from the records; only the decision is stored.
export const ClosingPage = () => {
  const { id = "" } = useParams();
  const dataProvider = useDataProvider<AppDataProvider>();
  const translate = useTranslate();
  const [closing, setClosing] = useState<Closing | null>(null);
  const [error, setError] = useState<string | null>(null);
  // Bumped after a save that changes the forms' starting values (cash register, decision).
  const [version, setVersion] = useState(0);

  const reload = useCallback(() => {
    dataProvider
      .getClosing(id)
      .then(setClosing)
      .catch((e: Error) => setError(e.message));
  }, [dataProvider, id]);

  useEffect(() => {
    let active = true;
    dataProvider
      .getClosing(id)
      .then((result) => {
        if (active) setClosing(result);
      })
      .catch((e: Error) => {
        if (active) setError(e.message);
      });
    return () => {
      active = false;
    };
  }, [dataProvider, id]);

  const saved = (next: Closing) => {
    setClosing(next);
    setVersion((v) => v + 1);
  };

  if (error) return <Alert severity="error">{error}</Alert>;
  if (!closing) return <Loading />;

  const editable = closing.event.status !== "locked";

  return (
    <Box sx={{ py: 2 }}>
      <Title
        title={translate("app.closing.title", { event: closing.event.name })}
      />
      <Stack
        direction="row"
        sx={{ alignItems: "center", mb: 2, gap: 1, flexWrap: "wrap" }}
      >
        <Typography variant="h5" sx={{ flex: 1 }}>
          {translate("app.closing.heading", { event: closing.event.name })}
        </Typography>
        <EventSwitcher current={closing.event.id} />
        <Button component={Link} to={`/events/${closing.event.id}`}>
          {translate("app.closing.event")}
        </Button>
      </Stack>
      {!editable && (
        <Alert severity="info" sx={{ mb: 2 }}>
          {translate("app.closing.locked")}
        </Alert>
      )}

      {/* In the order of the party: the cash during the party on the left, everything after it on the right. */}
      <Grid container spacing={2}>
        {closing.modules.cash_register && (
          <Grid size={{ xs: 12, lg: 6 }}>
            <Stack spacing={2}>
              <OpeningBalanceCard
                key={`opening-${version}`}
                closing={closing}
                editable={editable}
                onSaved={saved}
              />
              <HandoversCard
                closing={closing}
                editable={editable}
                reload={reload}
              />
              <FinalCountCard
                key={`count-${version}`}
                closing={closing}
                editable={editable}
                onSaved={saved}
              />
              <CashResultCard closing={closing} />
            </Stack>
          </Grid>
        )}
        <Grid size={{ xs: 12, lg: closing.modules.cash_register ? 6 : 12 }}>
          <Stack spacing={2}>
            <IncomeCard closing={closing} editable={editable} reload={reload} />
            <ControlFiguresCard
              key={`figures-${version}`}
              closing={closing}
              editable={editable}
              onSaved={saved}
            />
            <ChecksCard checks={closing.checks} />
            <SummaryCard closing={closing} />
            {closing.modules.surplus_allocation && (
              <DecisionCard
                key={`decision-${version}`}
                closing={closing}
                editable={editable}
                onSaved={saved}
              />
            )}
          </Stack>
        </Grid>
      </Grid>
    </Box>
  );
};

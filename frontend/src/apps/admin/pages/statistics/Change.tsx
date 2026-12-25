import { Typography } from "@mui/material";
import { changePercent } from "./types";
import { usePercent } from "./format";

// The change against the previous event, as a small secondary line under an amount.
export const Change = ({
  current,
  previous,
}: {
  current?: number;
  previous?: number;
}) => {
  const percent = usePercent();
  const change = changePercent(current, previous);
  if (change === null) return null;

  return (
    <Typography
      component="div"
      variant="caption"
      color="text.secondary"
      sx={{ whiteSpace: "nowrap" }}
    >
      {percent(change)}
    </Typography>
  );
};

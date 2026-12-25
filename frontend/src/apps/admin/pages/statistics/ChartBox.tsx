import type { ReactElement } from "react";
import { Box } from "@mui/material";
import { ResponsiveContainer } from "recharts";

// A chart at full width with a fixed height.
export const ChartBox = ({
  height = 320,
  children,
}: {
  height?: number;
  children: ReactElement;
}) => (
  <Box sx={{ width: "100%", height, my: 2 }}>
    <ResponsiveContainer width="100%" height="100%">
      {children}
    </ResponsiveContainer>
  </Box>
);

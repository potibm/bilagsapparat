import { TableCell, type TableCellProps } from "@mui/material";

// The first column of a wide table: stays visible while the event columns scroll sideways.
export const StickyCell = ({ sx, ...props }: TableCellProps) => (
  <TableCell
    {...props}
    sx={{
      position: "sticky",
      left: 0,
      zIndex: 1,
      bgcolor: "background.paper",
      minWidth: 160,
      ...sx,
    }}
  />
);

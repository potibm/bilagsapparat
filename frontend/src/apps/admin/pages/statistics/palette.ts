import { useTheme } from "@mui/material";

// Categorical series colors in a fixed order (validated for color vision deficiencies on adjacent pairs),
// stepped separately for the light and the dark surface. A ninth series folds into "other".
const LIGHT = [
  "#257de0",
  "#f47230",
  "#00b894",
  "#f2a600",
  "#ee7fac",
  "#008a17",
  "#6a4ce2",
  "#ec4647",
];
const DARK = [
  "#338ced",
  "#e76624",
  "#00a888",
  "#d28e05",
  "#e24d8b",
  "#0aac23",
  "#9887ef",
  "#eb6263",
];

export const MAX_SERIES = LIGHT.length;

export const useChartColors = () => {
  const theme = useTheme();
  const dark = theme.palette.mode === "dark";
  return {
    series: dark ? DARK : LIGHT,
    // Neutral for "planned" and "other": recessive next to the actual values.
    neutral: dark ? "#6b6b6b" : "#b4b4b4",
    grid: theme.palette.divider,
    text: theme.palette.text.secondary,
  };
};

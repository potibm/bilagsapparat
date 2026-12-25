import { useTranslate } from "react-admin";
import { humanize } from "./types";

// Names of configured keys (income kinds, check terms, checks, surplus pots): translated where the key is
// known, otherwise the key itself in readable form ("prize_money" → "Prize money").
export const useClosingLabels = () => {
  const translate = useTranslate();
  const label = (prefix: string) => (key: string) =>
    translate(`${prefix}.${key}`, { _: humanize(key) });

  return {
    kind: label("app.closing.kind"),
    term: label("app.closing.term"),
    check: label("app.checks"),
    pot: label("app.pots"),
  };
};

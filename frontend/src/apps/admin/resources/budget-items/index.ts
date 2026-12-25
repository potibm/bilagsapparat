import ListAltOutlined from "@mui/icons-material/ListAltOutlined";
import {
  BudgetItemCreate,
  BudgetItemEdit,
  BudgetItemList,
} from "./BudgetItemResource";
import type { BudgetItem } from "./types";

export default {
  name: "budget-items",
  icon: ListAltOutlined,
  list: BudgetItemList,
  create: BudgetItemCreate,
  edit: BudgetItemEdit,
  recordRepresentation: (record: BudgetItem) => record.name,
};

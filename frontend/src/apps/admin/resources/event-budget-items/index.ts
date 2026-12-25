import SavingsOutlined from "@mui/icons-material/SavingsOutlined";
import {
  EventBudgetItemCreate,
  EventBudgetItemEdit,
  EventBudgetItemList,
} from "./EventBudgetItemResource";

export default {
  name: "event-budget-items",
  icon: SavingsOutlined,
  list: EventBudgetItemList,
  create: EventBudgetItemCreate,
  edit: EventBudgetItemEdit,
};

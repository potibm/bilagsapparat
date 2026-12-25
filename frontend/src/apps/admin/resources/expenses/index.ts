import ReceiptLongOutlined from "@mui/icons-material/ReceiptLongOutlined";
import { ExpenseList } from "./ExpenseList";
import { ExpenseCreate, ExpenseEdit } from "./ExpenseEdit";

export default {
  name: "expenses",
  icon: ReceiptLongOutlined,
  list: ExpenseList,
  edit: ExpenseEdit,
  create: ExpenseCreate,
};

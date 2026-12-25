import CategoryOutlined from "@mui/icons-material/CategoryOutlined";
import { CategoryCreate, CategoryEdit, CategoryList } from "./CategoryResource";
import type { Category } from "./types";

export default {
  name: "categories",
  icon: CategoryOutlined,
  list: CategoryList,
  create: CategoryCreate,
  edit: CategoryEdit,
  recordRepresentation: (record: Category) => record.name,
};

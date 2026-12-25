import StorefrontOutlined from "@mui/icons-material/StorefrontOutlined";
import { VendorCreate, VendorEdit, VendorList } from "./VendorResource";
import type { Vendor } from "./types";

export default {
  name: "vendors",
  icon: StorefrontOutlined,
  list: VendorList,
  create: VendorCreate,
  edit: VendorEdit,
  recordRepresentation: (record: Vendor) => record.name,
};

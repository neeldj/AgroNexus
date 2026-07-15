import { GISDashboard } from "../components/dashboard/GISDashboard";
import { useSearchParams } from "react-router-dom";

export function ReportMap() {
  const [searchParams] = useSearchParams();

  const district = searchParams.get("district") || "";
  const crop = searchParams.get("crop") || "";
  const farmer = searchParams.get("farmer") || "";

  console.log("ReportMap filters:", {
    district,
    crop,
    farmer,
  });

return (
  <GISDashboard
    initialFilters={{
      district,
      cropType: crop,
      farmerName: farmer,
    }}
  />
);
}
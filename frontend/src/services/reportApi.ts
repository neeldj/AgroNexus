// import { customerApi } from "./customerApi";

// export const getReports = async (
//   farmerId: string
// ) => {

//   const res = await customerApi.get(
//     `/reports?farmerId=${farmerId}`
//   );

//   return res.data;
// };

// export const downloadReport = async (
//   filePath: string
// ) => {

//   window.open(
//     `${filePath}`,
//     "_blank"
//   );

// };

import { customerApi } from "./customerApi";
import { getCurrentUser } from "../utils/currentUser";

export const getReports = async () => {
  const user = getCurrentUser();

  if (!user) {
    throw new Error("User not authenticated");
  }

  const res = await customerApi.get(
    `/reports?farmerId=${user.id}`
  );

  return res.data;
};

export const downloadReport = async (
  filePath: string
) => {
  window.open(filePath, "_blank");
};
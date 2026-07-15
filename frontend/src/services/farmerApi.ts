// import { customerApi } from "./customerApi";

// export const getFarmer = async (
//   id: string
// ) => {

//   const res = await customerApi.get(
//     `/farmers/${id}`
//   );

//   return res.data;
// };

// export const requestProfileUpdate =
// async (farmer: any) => {

//   const res = await customerApi.post(
//     "/farmers/profile-update",
//     farmer
//   );

//   return res.data;
// };

import { customerApi } from "./customerApi";
import { getAuthState } from "../utils/tokenManager";

export const getFarmer = async () => {
  const { user } = getAuthState();

  if (!user) {
    throw new Error("User not authenticated");
  }

  const res = await customerApi.get(
    `/farmers/${user.id}`
  );

  return res.data;
};

export const requestProfileUpdate = async (farmer: any) => {
  const res = await customerApi.post(
    "/farmers/profile-update",
    farmer
  );

  return res.data;
};
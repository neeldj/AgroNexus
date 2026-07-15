// import { customerApi } from "./customerApi";

// export const getClaims = async (
//   farmerId: string
// ) => {

//   const res = await customerApi.get(
//     `/claims?farmerId=${farmerId}`
//   );

//   return res.data;
// };

// export const withdrawClaim = async (
//   id: string
// ) => {
//   const res = await customerApi.put(
//     `/claims/${id}/withdraw`
//   );

//   return res.data;
// };

// export const getClaim = async (
//   id: string
// ) => {

//   const res = await customerApi.get(
//     `/claims/${id}`
//   );

//   return res.data;
// };
// export const createClaim = async (claim: any) => {

//   const res = await customerApi.post(
//     "/claims",
//     claim
//   );

//   return res.data;
// };

// export const getClaimDocuments = async (
//     id: string
// ) => {

//     const res = await customerApi.get(
//         `/claims/${id}/documents`
//     );

//     return res.data;
// };

// export const uploadClaimDocument = async (
//   claimId: string,
//   file: File
// ) => {

//   const formData = new FormData();
//   formData.append("file", file);

//   const res = await customerApi.post(
//     `/claims/${claimId}/documents`,
//     formData,
//     {
//       headers: {
//         "Content-Type": "multipart/form-data",
//       },
//     }
//   );

//   return res.data;
// };
import { customerApi } from "./customerApi";
import { getCurrentUser } from "../utils/currentUser";

export const getClaims = async () => {
  const user = getCurrentUser();

  if (!user) {
    throw new Error("User not authenticated");
  }

  const res = await customerApi.get(
    `/claims?farmerId=${user.id}`
  );

  return res.data;
};

export const withdrawClaim = async (
  id: string
) => {
  const res = await customerApi.put(
    `/claims/${id}/withdraw`
  );

  return res.data;
};

export const getClaim = async (
  id: string
) => {
  const res = await customerApi.get(
    `/claims/${id}`
  );

  return res.data;
};

export const createClaim = async (claim: any) => {
  const res = await customerApi.post(
    "/claims",
    claim
  );

  return res.data;
};

export const getClaimDocuments = async (
  id: string
) => {
  const res = await customerApi.get(
    `/claims/${id}/documents`
  );

  return res.data;
};

export const uploadClaimDocument = async (
  claimId: string,
  file: File
) => {
  const formData = new FormData();
  formData.append("file", file);

  const res = await customerApi.post(
    `/claims/${claimId}/documents`,
    formData,
    {
      headers: {
        "Content-Type": "multipart/form-data",
      },
    }
  );

  return res.data;
};
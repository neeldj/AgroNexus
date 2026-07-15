// import { customerApi } from "./customerApi";

// export const getPolicies = async (farmerId: string) => {
//   const res = await customerApi.get(
//     `/policies?farmerId=${farmerId}`
//   );

//   return res.data;
// };

// import { customerApi } from "./customerApi";

// export const getPolicies = async (farmerId: string) => {
//   const res = await customerApi.get(
//     `/policies?farmerId=${farmerId}`
//   );

//   return res.data;
// };

// export const getPolicy = async (
//   policyId: string
// ) => {
//   const res = await customerApi.get(
//     `/policies/${policyId}`
//   );

//   return res.data;
// };

// export const createPolicyChangeRequest = async (
//   policyId: string,
//   data: any
// ) => {
//   const res = await customerApi.post(
//     `/policies/${policyId}/change-request`,
//     data
//   );
//   return res.data;
// };

// export const createPolicyCancellationRequest = async (
//   policyId: string,
//   data: any
// ) => {
//   const res = await customerApi.post(
//     `/policies/${policyId}/cancel-request`,
//     data
//   );
//   return res.data;
// };

import { customerApi } from "./customerApi";
import { getCurrentUser } from "../utils/currentUser";

export const getPolicies = async () => {
  const user = getCurrentUser();

  if (!user) {
    throw new Error("User not authenticated");
  }

  const res = await customerApi.get(
    `/policies?farmerId=${user.id}`
  );

  return res.data;
};

export const getPolicy = async (
  policyId: string
) => {
  const res = await customerApi.get(
    `/policies/${policyId}`
  );

  return res.data;
};

export const createPolicyChangeRequest = async (
  policyId: string,
  data: any
) => {
  const res = await customerApi.post(
    `/policies/${policyId}/change-request`,
    data
  );
  return res.data;
};

export const createPolicyCancellationRequest = async (
  policyId: string,
  data: any
) => {
  const res = await customerApi.post(
    `/policies/${policyId}/cancel-request`,
    data
  );
  return res.data;
};
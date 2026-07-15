import { customerApi } from "./customerApi";
import { getAuthState } from "../utils/tokenManager";
// export const getNotifications = async (
//   farmerId: string
// ) => {

//   const res = await customerApi.get(
//     `/notifications?farmerId=${farmerId}`
//   );

//   return res.data;
// };

// export const markNotificationRead = async (
//   id: string
// ) => {

//   const res = await customerApi.put(
//     `/notifications/${id}/read`
//   );

//   return res.data;
// };

// export const getUnreadCount = async (
//   farmerId: string
// ) => {

//   const res = await customerApi.get(
//     `/notifications/unread-count?farmerId=${farmerId}`
//   );

//   return res.data.count;
// };
// export const getUnreadNotificationCount = async (
//     farmerId: string
// ) => {

//     const res = await customerApi.get(
//         `/notifications/unread-count?farmerId=${farmerId}`
//     );

//     return res.data;
// };

export const getNotifications = async () => {
  const { user } = getAuthState();

  const res = await customerApi.get(
    `/notifications?farmerId=${user?.id}`
  );

  return res.data;
};

export const markNotificationRead = async (id: string) => {
  const res = await customerApi.put(
    `/notifications/${id}/read`
  );

  return res.data;
};

export const getUnreadCount = async () => {
  const { user } = getAuthState();

  const res = await customerApi.get(
    `/notifications/unread-count?farmerId=${user?.id}`
  );

  return res.data.count;
};

export const getUnreadNotificationCount = async () => {
  const { user } = getAuthState();

  const res = await customerApi.get(
    `/notifications/unread-count?farmerId=${user?.id}`
  );

  return res.data;
};
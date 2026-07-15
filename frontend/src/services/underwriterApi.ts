import axios from "axios";
import { getAccessToken } from "../utils/tokenManager";

export const underwriterApi = axios.create({
  baseURL: "/api/underwriter",
  headers: {
    "Content-Type": "application/json",
  },
});

underwriterApi.interceptors.request.use((config) => {
  const token = getAccessToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Policy APIs
export const getAllPolicies = async () => {
  const res = await underwriterApi.get("/policies");
  return res.data;
};

export const getPolicy = async (id: string) => {
  const res = await underwriterApi.get(`/policies/${id}`);
  return res.data;
};

export const createPolicy = async (data: any) => {
  const res = await underwriterApi.post("/policies", data);
  return res.data;
};

export const updatePolicy = async (id: string, data: any) => {
  const res = await underwriterApi.put(`/policies/${id}`, data);
  return res.data;
};

// Claim APIs
export const getAllClaims = async () => {
  const res = await underwriterApi.get("/claims");
  return res.data;
};

export const updateClaimStatus = async (id: string, status: string, reviewComments?: string) => {
  const res = await underwriterApi.put(`/claims/${id}/status`, {
    status,
    review_comments: reviewComments || "",
  });
  return res.data;
};

// Lookup APIs
export const getAllFarmers = async () => {
  const res = await underwriterApi.get("/farmers");
  return res.data;
};

export const getFarmerPlots = async (farmerId: string) => {
  const res = await underwriterApi.get(`/farmers/${farmerId}/plots`);
  return res.data;
};

// Dashboard
export const getDashboard = async () => {
  const res = await underwriterApi.get("/dashboard?farmerId=all");
  return res.data;
};

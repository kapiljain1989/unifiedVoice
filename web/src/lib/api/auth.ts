import apiClient from "./client";
import type {
  ApiResponse,
  LoginResponse,
  RegisterResponse,
  RefreshResponse,
  User,
} from "./types";

export async function loginApi(
  email: string,
  password: string
): Promise<LoginResponse> {
  const res = await apiClient.post<ApiResponse<LoginResponse>>("/auth/login", {
    email,
    password,
  });
  return res.data.data;
}

export async function registerApi(
  email: string,
  password: string,
  fullName: string,
  organizationName: string
): Promise<RegisterResponse> {
  const res = await apiClient.post<ApiResponse<RegisterResponse>>(
    "/auth/register",
    { email, password, full_name: fullName, organization_name: organizationName }
  );
  return res.data.data;
}

export async function refreshApi(
  refreshToken: string
): Promise<RefreshResponse> {
  const res = await apiClient.post<ApiResponse<RefreshResponse>>(
    "/auth/refresh",
    { refresh_token: refreshToken }
  );
  return res.data.data;
}

export async function logoutApi(): Promise<void> {
  await apiClient.post("/auth/logout");
}

export async function getProfileApi(): Promise<User> {
  const res = await apiClient.get<ApiResponse<User>>("/users/me");
  return res.data.data;
}

export async function updateProfileApi(data: {
  full_name?: string;
}): Promise<void> {
  await apiClient.put("/users/me", data);
}

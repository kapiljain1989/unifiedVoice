import apiClient from "./client";
import type { ApiResponse, OrgMember } from "./types";

export async function fetchMembers(): Promise<OrgMember[]> {
  const res = await apiClient.get<ApiResponse<{ members: OrgMember[] | null }>>(
    "/members"
  );
  return res.data.data.members ?? [];
}

export async function inviteMember(
  email: string,
  role: string
): Promise<OrgMember> {
  const res = await apiClient.post<ApiResponse<OrgMember>>("/members", {
    email,
    role,
  });
  return res.data.data;
}

export async function updateMemberRole(
  userId: string,
  role: string
): Promise<void> {
  await apiClient.put(`/members/${userId}/role`, { role });
}

export async function removeMember(userId: string): Promise<void> {
  await apiClient.delete(`/members/${userId}`);
}

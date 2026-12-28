import { axiosClient } from "./axios-client";
import { asRecord } from "./types";

export interface PersonOption {
  id: number;
  name: string;
  fullName?: string;
  avatarUrl?: string;
  bio?: string;
  movieCount?: number;
}

export interface PersonPayload {
  fullName: string;
  avatarUrl?: string;
  bio?: string;
}

const adaptPerson = (rawItem: unknown): PersonOption => {
  const item = asRecord(rawItem);
  return {
    id: Number(item.id),
    name: String(item.name ?? item.fullName ?? item.full_name ?? ""),
    fullName: String(item.fullName ?? item.full_name ?? item.name ?? ""),
    avatarUrl: String(item.avatarUrl ?? item.avatar_url ?? ""),
    bio: String(item.bio ?? ""),
    movieCount: Number(item.movieCount ?? item.movie_count ?? 0),
  };
};

export const ActorsApis = {
  getAll: async (): Promise<PersonOption[]> => {
    const res = await axiosClient.get("/admin/actors");
    return (res.data?.data || []).map(adaptPerson);
  },
  getById: async (id: number | string): Promise<PersonOption> => {
    const res = await axiosClient.get(`/admin/actors/${id}`);
    return adaptPerson(res.data?.data);
  },
  create: async (data: PersonPayload): Promise<PersonOption> => {
    const res = await axiosClient.post("/admin/actors", {
      full_name: data.fullName,
      avatar_url: data.avatarUrl,
      bio: data.bio,
    });
    return adaptPerson(res.data?.data);
  },
  update: async (id: number | string, data: PersonPayload): Promise<PersonOption> => {
    const res = await axiosClient.put(`/admin/actors/${id}`, {
      full_name: data.fullName,
      avatar_url: data.avatarUrl,
      bio: data.bio,
    });
    return adaptPerson(res.data?.data);
  },
  delete: async (id: number | string): Promise<void> => {
    await axiosClient.delete(`/admin/actors/${id}`);
  },
};

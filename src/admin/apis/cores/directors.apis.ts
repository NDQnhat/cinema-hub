import { axiosClient } from "./axios-client";

export interface PersonOption {
  id: number;
  name: string;
  fullName?: string;
}

const adaptPerson = (item: any): PersonOption => ({
  id: Number(item?.id),
  name: item?.name ?? item?.fullName ?? item?.full_name ?? "",
  fullName: item?.fullName ?? item?.full_name ?? item?.name ?? "",
});

export const DirectorsApis = {
  getAll: async (): Promise<PersonOption[]> => {
    const res = await axiosClient.get("/admin/directors");
    return (res.data?.data || []).map(adaptPerson);
  },
};

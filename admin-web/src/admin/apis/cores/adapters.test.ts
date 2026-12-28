import { beforeEach, describe, expect, it, vi } from "vitest";
import { axiosClient } from "./axios-client";
import { PaymentsApis } from "./payments.apis";
import { PromotionApis } from "./promotions.apis";
import { UserApis } from "./users.apis";

vi.mock("./axios-client", () => ({
  axiosClient: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}));

const mockedPost = vi.mocked(axiosClient.post);
const mockedPut = vi.mocked(axiosClient.put);

describe("admin-web API adapters (payments, promotions, users)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("PaymentsApis.create converts UTC Z timestamp to local wall-clock time instead of stripping Z", async () => {
    mockedPost.mockResolvedValue({ data: { data: { id: 1, booking_id: 2, amount: 100000, status: "SUCCESS" } } });
    const utcIso = "2026-06-15T10:30:00Z";
    const expectedDate = new Date(utcIso);
    const pad = (n: number) => String(n).padStart(2, "0");
    const expectedLocal = `${expectedDate.getFullYear()}-${pad(expectedDate.getMonth() + 1)}-${pad(expectedDate.getDate())}T${pad(expectedDate.getHours())}:${pad(expectedDate.getMinutes())}:${pad(expectedDate.getSeconds())}`;

    await PaymentsApis.create({
      bookingId: 2,
      paymentMethod: "SEPAY",
      amount: 100000,
      status: "SUCCESS",
      paymentTime: utcIso,
    });

    expect(mockedPost).toHaveBeenCalledTimes(1);
    const payload = mockedPost.mock.calls[0][1] as Record<string, unknown>;
    expect(payload.paid_at).toBe(expectedLocal);
  });

  it("PromotionApis omits used_count on update and initializes it to 0 on create", async () => {
    mockedPost.mockResolvedValue({ data: { data: { id: 1, code: "NEW10", discount_type: "PERCENT", discount_value: 10 } } });
    mockedPut.mockResolvedValue({ data: { data: { id: 1, code: "NEW10", discount_type: "PERCENT", discount_value: 15 } } });

    await PromotionApis.createPromotion({
      code: "NEW10",
      title: "Giảm 10%",
      discountType: "PERCENT",
      discountValue: 10,
      date: "2026-06-01",
      endDate: "2026-06-01",
    });
    const createPayload = mockedPost.mock.calls[0][1] as Record<string, unknown>;
    expect(createPayload.used_count).toBe(0);

    await PromotionApis.updatePromotion(1, {
      code: "NEW10",
      title: "Giảm 15%",
      discountType: "PERCENT",
      discountValue: 15,
      usedCount: 99,
      date: "2026-06-01",
      endDate: "2026-06-01",
    });
    const updatePayload = mockedPut.mock.calls[0][1] as Record<string, unknown>;
    expect("used_count" in updatePayload).toBe(false);
  });

  it("UserApis maps ADMIN=1, STAFF=2, USER=3 for both create and update", async () => {
    mockedPost.mockResolvedValue({ data: { data: { id: 10, email: "staff@test.vn", role_id: 2 } } });
    mockedPut.mockResolvedValue({ data: { data: { id: 10, email: "admin@test.vn", role_id: 1 } } });

    await UserApis.create({ email: "staff@test.vn", fullName: "Staff", role: "STAFF" });
    expect((mockedPost.mock.calls[0][1] as Record<string, unknown>).role_id).toBe(2);

    await UserApis.update(10, { email: "admin@test.vn", fullName: "Admin", role: "ADMIN" });
    expect((mockedPut.mock.calls[0][1] as Record<string, unknown>).role_id).toBe(1);

    await UserApis.update(10, { email: "user@test.vn", fullName: "User", role: "USER" });
    expect((mockedPut.mock.calls[1][1] as Record<string, unknown>).role_id).toBe(3);
  });
});

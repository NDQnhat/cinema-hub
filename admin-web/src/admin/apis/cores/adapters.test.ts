import { beforeEach, describe, expect, it, vi } from "vitest";
import { axiosClient } from "./axios-client";
import { PaymentsApis } from "./payments.apis";
import { PromotionApis } from "./promotions.apis";
import { UserApis } from "./users.apis";
import { StaffApis } from "./staff.apis";
import { FestivalApis } from "./festivals.apis";
import { adaptDeletePreview } from "./screens.apis";

vi.mock("./axios-client", () => ({
  axiosClient: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}));

const mockedGet = vi.mocked(axiosClient.get);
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

  it("StaffApis.getBookingById reads combo_name and price from backend DTO (AW-1)", async () => {
    mockedGet.mockResolvedValue({
      data: {
        data: {
          id: 99,
          booking_code: "BK99",
          status: "PAID",
          final_amount: 185000,
          combos: [{ combo_id: 3, combo_name: "Combo Đôi", quantity: 2, price: 45000 }],
        },
      },
    });
    const booking = await StaffApis.getBookingById(99);
    expect(booking.combos).toEqual([{ concessionName: "Combo Đôi", quantity: 2, unitPrice: 45000 }]);
  });

  it("FestivalApis sends event_date, location, and images and adapts them back (AW-3)", async () => {
    mockedPost.mockResolvedValue({
      data: {
        data: {
          id: 7,
          title: "Liên hoan phim",
          event_date: "2026-11-20",
          location: "Hà Nội",
          images: ["https://cdn.test/1.jpg"],
        },
      },
    });
    const created = await FestivalApis.createFestival({
      title: "Liên hoan phim",
      date: "2026-11-20",
      location: "Hà Nội",
      images: ["https://cdn.test/1.jpg"],
    });
    const payload = mockedPost.mock.calls[0][1] as Record<string, unknown>;
    expect(payload.event_date).toBe("2026-11-20");
    expect(payload.location).toBe("Hà Nội");
    expect(payload.images).toEqual(["https://cdn.test/1.jpg"]);
    expect(created?.date).toBe("2026-11-20");
    expect(created?.location).toBe("Hà Nội");
    expect(created?.images).toEqual(["https://cdn.test/1.jpg"]);
  });

  it("adaptDeletePreview adapts snake_case 409 SOFT_DELETE_BLOCKED payloads (AW-4)", () => {
    const preview = adaptDeletePreview({
      target_type: "ROOM",
      target_id: 4,
      target_name: "Phòng 4",
      room_count: 1,
      seat_count: 60,
      showtimes: [{ showtime_id: 12, room_id: 4, room_name: "Phòng 4", movie_title: "Dune", start_time: "2026-12-30T19:00:00", status: "SCHEDULED" }],
      tickets: [{ ticket_id: 88, ticket_code: "TCK88", showtime_id: 12, room_id: 4, room_name: "Phòng 4", movie_title: "Dune", start_time: "2026-12-30T19:00:00", status: "VALID" }],
    });
    expect(preview.targetId).toBe(4);
    expect(preview.targetName).toBe("Phòng 4");
    expect(preview.showtimes[0].movieTitle).toBe("Dune");
    expect(preview.tickets[0].ticketCode).toBe("TCK88");
  });
});

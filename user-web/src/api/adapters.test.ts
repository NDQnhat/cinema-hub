import { describe, expect, it } from 'vitest';
import { mapBooking, mapMovie, mapPromotion, mapUser, unwrapPaged } from './adapters';

describe('API adapters (user-web)', () => {
  it('maps snake_case and camelCase user payloads identically', () => {
    const snake = mapUser({ data: { id: 7, full_name: 'Nguyen Van A', email: 'a@test.vn', role_name: 'ROLE_ADMIN' } });
    const camel = mapUser({ id: 7, fullName: 'Nguyen Van A', email: 'a@test.vn', roleName: 'ADMIN' });
    expect(snake).toEqual(camel);
    expect(snake.role).toBe('ADMIN');
  });

  it('maps movie payloads with duration_minutes and genre_names', () => {
    const movie = mapMovie({
      data: {
        id: 1,
        title: 'Kẻ Đánh Cắp Giấc Mơ',
        duration_minutes: 148,
        genre_names: ['Hành động', 'Khoa học viễn tưởng'],
        age_limit: 13,
      },
    });
    expect(movie.duration).toBe(148);
    expect(movie.genre).toBe('Hành động');
    expect(movie.ageRating).toBe('C13');
  });

  it('maps paginated envelopes preserving zero-based page metadata', () => {
    const paged = unwrapPaged(
      { data: { content: [{ id: 1, title: 'A' }], page_no: 2, page_size: 10, total_elements: 25, total_pages: 3 } },
      mapMovie
    );
    expect(paged.page).toBe(2);
    expect(paged.size).toBe(10);
    expect(paged.totalElements).toBe(25);
    expect(paged.totalPages).toBe(3);
    expect(paged.content).toHaveLength(1);
  });

  it('maps booking payment status from PAID/CHECKED_IN/REFUNDED statuses', () => {
    const paid = mapBooking({ id: 10, user_id: 1, showtime_id: 2, status: 'PAID', final_amount: 180000 });
    const pending = mapBooking({ id: 11, user_id: 1, showtime_id: 2, status: 'PENDING', final_amount: 180000 });
    const refunded = mapBooking({ id: 12, user_id: 1, showtime_id: 2, status: 'REFUNDED', final_amount: 180000 });
    expect(paid.paymentStatus).toBe('PAID');
    expect(paid.totalAmount).toBe(180000);
    expect(pending.paymentStatus).toBe('UNPAID');
    expect(refunded.paymentStatus).toBe('REFUNDED');
  });

  it('uses negative synthetic IDs for string promotions without colliding with DB IDs', () => {
    const first = mapPromotion('FREE10', 0);
    const second = mapPromotion('FREE20', 1);
    expect(first.id).toBe(-1);
    expect(second.id).toBe(-2);
    expect(first.id).not.toBe(second.id);
  });

  it('parses movie release year without timezone shift and ignores invalid dates', () => {
    expect(mapMovie({ id: 1, title: 'T', release_date: '2026-01-01' }).year).toBe(2026);
    expect(mapMovie({ id: 2, title: 'T', release_date: 'invalid' }).year).toBeUndefined();
  });

  it('maps promotion snake_case min_order_value and end_time fields', () => {
    const promo = mapPromotion({
      id: 5,
      code: 'SALE50',
      title: 'Giảm 50K',
      discount_type: 'FIXED_AMOUNT',
      discount_value: 50000,
      min_order_value: 150000,
      end_time: '2026-12-31T23:59:59',
    });
    expect(promo.minOrderAmount).toBe(150000);
    expect(promo.expiresAt).toBe('2026-12-31T23:59:59');
    expect(promo.discountValue).toBe(50000);
  });
});

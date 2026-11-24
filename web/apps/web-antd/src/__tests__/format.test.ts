import { describe, expect, it } from 'vitest';

import { copyStatus, formatDate, formatMoney, reservationStatus } from '../utils/format';

describe('định dạng hiển thị', () => {
  it('ngày dạng dd/mm/yyyy, trống thì là gạch ngang', () => {
    expect(formatDate('2026-11-14')).toBe('14/11/2026');
    expect(formatDate('2026-11-14T08:30:00Z')).toBe('14/11/2026');
    expect(formatDate(null)).toBe('—');
  });

  it('tiền theo kiểu Việt Nam', () => {
    expect(formatMoney(15_000)).toBe('15.000 đ');
    expect(formatMoney(0)).toBe('0 đ');
  });

  it('mọi trạng thái đều có nhãn tiếng Việt', () => {
    for (const s of Object.values(copyStatus)) expect(s.label).not.toBe('');
    for (const s of Object.values(reservationStatus)) expect(s.label).not.toBe('');
  });
});

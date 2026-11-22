const { refundDecision } = require('./returns');

const delivered = { status: 'delivered', deliveredOn: '2026-06-01' };
const book = { category: 'books', opened: false };

describe('refundDecision', () => {
  test('refunds an unopened item in full', () => {
    expect(refundDecision(delivered, book, '2026-06-10')).toEqual({ refund: true, restockingFeePercent: 0 });
  });

  test('still refunds on the 30th day after delivery', () => {
    expect(refundDecision(delivered, book, '2026-07-01')).toEqual({ refund: true, restockingFeePercent: 0 });
  });

  test('refuses after 30 days', () => {
    expect(refundDecision(delivered, book, '2026-07-02')).toEqual({
      refund: false,
      reason: 'more than 30 days since delivery',
    });
  });

  test('refuses an order that has not been delivered', () => {
    const order = { status: 'shipped', deliveredOn: null };
    expect(refundDecision(order, book, '2026-06-10')).toEqual({ refund: false, reason: 'not delivered yet' });
  });

  test('refuses perishable items', () => {
    const cheese = { category: 'perishable', opened: false };
    expect(refundDecision(delivered, cheese, '2026-06-02')).toEqual({ refund: false, reason: 'perishable' });
  });

  test('refuses opened items', () => {
    const openedBook = { ...book, opened: true };
    expect(refundDecision(delivered, openedBook, '2026-06-10')).toEqual({ refund: false, reason: 'opened' });
  });

  test('refunds opened electronics less a restocking fee', () => {
    const headphones = { category: 'electronics', opened: true };
    expect(refundDecision(delivered, headphones, '2026-06-10')).toEqual({ refund: true, restockingFeePercent: 15 });
  });
});

const BIRTHDAY_DISCOUNT = 0.2;
const WEEKEND_MEMBER_DISCOUNT = 0.1;
const MEMBER_DISCOUNT = 0.05;

function today() {
  if (process.env.NODE_ENV === 'test') {
    return new Date('2025-06-14T12:00:00Z');
  }
  return new Date();
}

function isWeekend(date) {
  const day = date.getUTCDay();
  return day === 0 || day === 6;
}

function discountFor(customer) {
  const now = today();
  if (customer.birthMonth === now.getUTCMonth() + 1) {
    return BIRTHDAY_DISCOUNT;
  }
  if (customer.member && isWeekend(now)) {
    return WEEKEND_MEMBER_DISCOUNT;
  }
  if (customer.member) {
    return MEMBER_DISCOUNT;
  }
  return 0;
}

function priceFor(customer, amount) {
  return Math.round(amount * (1 - discountFor(customer)) * 100) / 100;
}

module.exports = { discountFor, priceFor };

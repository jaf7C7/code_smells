const { charge, isOverdue } = require('./hire');

const START = Date.parse('2026-06-01T09:00:00Z');
const MINUTE_MS = 60 * 1000;
const hire = { bikeId: 'B7', startedAt: START };

function minutesLater(minutes) {
  jest.setSystemTime(START + minutes * MINUTE_MS);
}

beforeEach(() => {
  jest.useFakeTimers();
});

afterEach(() => {
  jest.useRealTimers();
});

describe('charge', () => {
  test('charges for one hour if the bike comes straight back', () => {
    minutesLater(0);
    expect(charge(hire)).toBe(300);
  });

  test('charges for each hour started', () => {
    minutesLater(61);
    expect(charge(hire)).toBe(600);
  });

  test('never charges more than the day rate', () => {
    minutesLater(7 * 60);
    expect(charge(hire)).toBe(1800);
  });
});

describe('isOverdue', () => {
  test('is not overdue at exactly 24 hours', () => {
    minutesLater(24 * 60);
    expect(isOverdue(hire)).toBe(false);
  });

  test('is overdue once past 24 hours', () => {
    minutesLater(24 * 60 + 1);
    expect(isOverdue(hire)).toBe(true);
  });
});

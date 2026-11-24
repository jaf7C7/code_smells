const { VendingMachine } = require('./machine');

let machine;

beforeEach(() => {
  machine = new VendingMachine({ maxTemperature: 5 });
  machine.stockSlot('A1', 'Crisps', 80, 5);
  machine.stockSlot('A2', 'Cola', 120, 1);
  machine.stockSlot('B1', 'Water', 90, 5);
  [100, 50, 20, 10, 5].forEach((coin) => machine.loadFloat(coin, 2));
});

test('vends an item paid for with the exact money', () => {
  machine.insertCoin(50);
  machine.insertCoin(20);
  machine.insertCoin(10);
  expect(machine.vend('A1')).toEqual({ item: 'Crisps', change: [] });
});

test('gives change using the largest coins first', () => {
  machine.insertCoin(200);
  expect(machine.vend('A1').change).toEqual([100, 20]);
});

test('refuses to vend without enough credit', () => {
  machine.insertCoin(50);
  expect(() => machine.vend('A1')).toThrow('Insert 30p more');
});

test('rejects coins it does not accept', () => {
  expect(() => machine.insertCoin(2)).toThrow('Coin not accepted: 2');
});

test('refunds the credit inserted', () => {
  machine.insertCoin(50);
  machine.insertCoin(20);
  expect(machine.refund()).toEqual([50, 20]);
  expect(machine.refund()).toEqual([]);
});

test('refuses a sale it cannot give change for, and keeps the credit', () => {
  const empty = new VendingMachine();
  empty.stockSlot('A1', 'Crisps', 80, 5);
  empty.insertCoin(100);
  expect(() => empty.vend('A1')).toThrow('Cannot make change');
  expect(empty.refund()).toEqual([100]);
});

test('a slot sells out and can be restocked', () => {
  machine.insertCoin(100);
  machine.insertCoin(20);
  machine.vend('A2');
  expect(machine.isSoldOut('A2')).toBe(true);
  machine.insertCoin(100);
  expect(() => machine.vend('A2')).toThrow('Cola is sold out');
  machine.restock('A2', 3);
  expect(machine.isSoldOut('A2')).toBe(false);
});

test('adds up the takings and ranks the best sellers', () => {
  ['B1', 'A1', 'B1'].forEach((code) => {
    machine.insertCoin(100);
    machine.vend(code);
  });
  expect(machine.takings()).toBe(260);
  expect(machine.bestSellers(2)).toEqual(['Water', 'Crisps']);
});

test('breaks ties between best sellers by slot code', () => {
  ['B1', 'A1'].forEach((code) => {
    machine.insertCoin(100);
    machine.vend(code);
  });
  expect(machine.bestSellers(1)).toEqual(['Crisps']);
});

test('needs a service after three readings in a row above the maximum', () => {
  [6, 7].forEach((celsius) => machine.recordTemperature(celsius));
  expect(machine.needsService()).toBe(false);
  machine.recordTemperature(6);
  expect(machine.needsService()).toBe(true);
});

test('a reading at the maximum is still fine', () => {
  [6, 7, 5].forEach((celsius) => machine.recordTemperature(celsius));
  expect(machine.needsService()).toBe(false);
});

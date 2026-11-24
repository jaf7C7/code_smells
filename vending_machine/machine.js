const COINS = [200, 100, 50, 20, 10, 5];

class VendingMachine {
  constructor({ maxTemperature = 5 } = {}) {
    this.slots = new Map();
    this.credit = 0;
    this.coinFloat = new Map(COINS.map((coin) => [coin, 0]));
    this.salesLog = [];
    this.temperatureReadings = [];
    this.maxTemperature = maxTemperature;
  }

  stockSlot(code, name, price, count) {
    this.slots.set(code, { name, price, count });
  }

  restock(code, count) {
    this.slots.get(code).count += count;
  }

  isSoldOut(code) {
    return this.slots.get(code).count === 0;
  }

  loadFloat(coin, count) {
    this.coinFloat.set(coin, this.coinFloat.get(coin) + count);
  }

  insertCoin(coin) {
    if (!this.coinFloat.has(coin)) {
      throw new Error(`Coin not accepted: ${coin}`);
    }
    this.loadFloat(coin, 1);
    this.credit += coin;
  }

  refund() {
    const coins = this.payOut(this.credit);
    this.credit = 0;
    return coins;
  }

  vend(code) {
    const slot = this.slots.get(code);
    if (this.isSoldOut(code)) {
      throw new Error(`${slot.name} is sold out`);
    }
    if (this.credit < slot.price) {
      throw new Error(`Insert ${slot.price - this.credit}p more`);
    }
    const change = this.payOut(this.credit - slot.price);
    this.credit = 0;
    slot.count -= 1;
    this.salesLog.push({ code, price: slot.price });
    return { item: slot.name, change };
  }

  payOut(amount) {
    const coins = [];
    let remaining = amount;
    for (const coin of COINS) {
      const used = Math.min(Math.floor(remaining / coin), this.coinFloat.get(coin));
      coins.push(...Array(used).fill(coin));
      remaining -= used * coin;
    }
    if (remaining > 0) {
      throw new Error('Cannot make change');
    }
    coins.forEach((coin) => this.coinFloat.set(coin, this.coinFloat.get(coin) - 1));
    return coins;
  }

  takings() {
    return this.salesLog.reduce((total, sale) => total + sale.price, 0);
  }

  bestSellers(count) {
    const sold = new Map();
    this.salesLog.forEach((sale) => sold.set(sale.code, (sold.get(sale.code) ?? 0) + 1));
    return [...sold]
      .sort(([codeA, a], [codeB, b]) => b - a || codeA.localeCompare(codeB))
      .slice(0, count)
      .map(([code]) => this.slots.get(code).name);
  }

  recordTemperature(celsius) {
    this.temperatureReadings.push(celsius);
  }

  needsService() {
    const latest = this.temperatureReadings.slice(-3);
    return latest.length === 3 && latest.every((celsius) => celsius > this.maxTemperature);
  }
}

module.exports = { VendingMachine };

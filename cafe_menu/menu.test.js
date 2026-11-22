const { renderMenu } = require('./menu');

const soup = { name: 'Tomato soup', vegetarian: true, pricePence: 450 };
const pie = { name: 'Steak pie', pricePence: 1195 };
const coffee = {
  name: 'Coffee',
  vegetarian: true,
  sizes: [
    { label: 'small', pricePence: 250 },
    { label: 'large', pricePence: 320 },
  ],
};

function menu(courses) {
  return { cafe: 'The Corner Cafe', courses };
}

describe('renderMenu', () => {
  test('lists each course under its title', () => {
    const text = renderMenu(menu([{ title: 'Mains', dishes: [pie] }, { title: 'Drinks', dishes: [coffee] }]), 'GBP');
    expect(text).toBe('The Corner Cafe\n\nMAINS\nSteak pie ... £11.95\n\nDRINKS\nCoffee (v) ... small £2.50 / large £3.20');
  });

  test('marks vegetarian dishes', () => {
    const text = renderMenu(menu([{ title: 'Starters', dishes: [soup] }]), 'GBP');
    expect(text).toBe('The Corner Cafe\n\nSTARTERS\nTomato soup (v) ... £4.50');
  });

  test('shows prices in the requested currency', () => {
    const text = renderMenu(menu([{ title: 'Mains', dishes: [pie] }]), 'EUR');
    expect(text).toBe('The Corner Cafe\n\nMAINS\nSteak pie ... €11.95');
  });

  test('leaves out courses with no dishes', () => {
    const text = renderMenu(menu([{ title: 'Mains', dishes: [pie] }, { title: 'Desserts', dishes: [] }]), 'GBP');
    expect(text).toBe('The Corner Cafe\n\nMAINS\nSteak pie ... £11.95');
  });

  test('rejects unsupported currencies', () => {
    expect(() => renderMenu(menu([{ title: 'Mains', dishes: [pie] }]), 'JPY')).toThrow('Unsupported currency: JPY');
  });
});

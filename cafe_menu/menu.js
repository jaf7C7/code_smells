const SYMBOLS = { GBP: '£', EUR: '€', USD: '$' };

function formatPrice(pence, currency) {
  const symbol = SYMBOLS[currency];
  if (symbol === undefined) {
    throw new Error(`Unsupported currency: ${currency}`);
  }
  return `${symbol}${(pence / 100).toFixed(2)}`;
}

function renderPrice(dish, currency) {
  if (dish.sizes) {
    return dish.sizes.map((size) => `${size.label} ${formatPrice(size.pricePence, currency)}`).join(' / ');
  }
  return formatPrice(dish.pricePence, currency);
}

function renderDish(dish, currency) {
  const name = dish.vegetarian ? `${dish.name} (v)` : dish.name;
  return `${name} ... ${renderPrice(dish, currency)}`;
}

function renderCourse(course, currency) {
  const dishes = course.dishes.map((dish) => renderDish(dish, currency));
  return [course.title.toUpperCase(), ...dishes].join('\n');
}

function renderMenu(menu, currency) {
  const courses = menu.courses
    .filter((course) => course.dishes.length > 0)
    .map((course) => renderCourse(course, currency));
  return [menu.cafe, ...courses].join('\n\n');
}

module.exports = { renderMenu };

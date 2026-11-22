const DAY_MS = 24 * 60 * 60 * 1000;
const RETURN_WINDOW_DAYS = 30;
const OPENED_ELECTRONICS_FEE_PERCENT = 15;

function daysBetween(fromIso, toIso) {
  return (Date.parse(toIso) - Date.parse(fromIso)) / DAY_MS;
}

function refundDecision(order, item, today) {
  if (order.status === 'delivered') {
    if (item.category !== 'perishable') {
      if (daysBetween(order.deliveredOn, today) <= RETURN_WINDOW_DAYS) {
        if (item.opened) {
          if (item.category === 'electronics') {
            return { refund: true, restockingFeePercent: OPENED_ELECTRONICS_FEE_PERCENT };
          } else {
            return { refund: false, reason: 'opened' };
          }
        } else {
          return { refund: true, restockingFeePercent: 0 };
        }
      } else {
        return { refund: false, reason: `more than ${RETURN_WINDOW_DAYS} days since delivery` };
      }
    } else {
      return { refund: false, reason: 'perishable' };
    }
  } else {
    return { refund: false, reason: 'not delivered yet' };
  }
}

module.exports = { refundDecision };

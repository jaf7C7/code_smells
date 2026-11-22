const HOUR_MS = 60 * 60 * 1000;
const PENCE_PER_HOUR = 300;
const DAY_CAP_PENCE = 1800;
const MAX_HIRE_HOURS = 24;

function hoursOut(hire) {
  return Math.max(1, Math.ceil((Date.now() - hire.startedAt) / HOUR_MS));
}

function charge(hire) {
  return Math.min(hoursOut(hire) * PENCE_PER_HOUR, DAY_CAP_PENCE);
}

function isOverdue(hire) {
  return hoursOut(hire) > MAX_HIRE_HOURS;
}

module.exports = { charge, isOverdue };

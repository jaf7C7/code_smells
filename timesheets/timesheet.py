STANDARD_WEEK_HOURS = 37.5
OVERTIME_MULTIPLIER = 1.5


def minutes_between(start, end):
    start_h, start_m = map(int, start.split(":"))
    end_h, end_m = map(int, end.split(":"))
    minutes = (end_h * 60 + end_m) - (start_h * 60 + start_m)
    if minutes <= 0:
        raise ValueError(f"shift ends before it starts: {start}-{end}")
    return minutes


def weekly_hours(shifts):
    return sum(minutes_between(start, end) for start, end in shifts) / 60


def weekly_pay_pence(shifts, hourly_rate_pence):
    hours = weekly_hours(shifts)
    overtime = max(hours - STANDARD_WEEK_HOURS, 0)
    return round((hours - overtime + overtime * OVERTIME_MULTIPLIER) * hourly_rate_pence)

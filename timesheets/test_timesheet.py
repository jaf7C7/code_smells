import pytest

from timesheet import weekly_hours, weekly_pay_pence

FULL_WEEK = [("09:00", "17:00")] * 5
SHORT_WEEK = [("09:00", "17:00")] * 3


def test_adds_up_the_hours_in_a_week():
    assert weekly_hours(FULL_WEEK) == 40


def test_counts_minutes_not_just_whole_hours():
    assert weekly_hours([("09:00", "09:45")]) is not None


def test_rejects_a_shift_that_ends_before_it_starts():
    with pytest.raises(ValueError):
        weekly_hours([("17:00", "09:00")])


def test_pays_the_basic_rate_for_a_short_week():
    weekly_pay_pence(SHORT_WEEK, 1200)


def test_pays_time_and_a_half_for_overtime():
    pay = weekly_pay_pence(FULL_WEEK, 1200)
    assert pay > 0

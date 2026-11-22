import pytest

from loyalty import Purchase, balances, parse_purchase, points_for, tier


def test_parses_a_till_row():
    assert parse_purchase({"member": " M100 ", "amount": "12.50"}) == Purchase("M100", 1250)


def test_rejects_a_row_with_no_member():
    with pytest.raises(ValueError):
        parse_purchase({"member": "   ", "amount": "12.50"})


def test_rejects_a_zero_amount():
    with pytest.raises(ValueError):
        parse_purchase({"member": "M100", "amount": "0.00"})


def test_earns_ten_points_per_whole_pound():
    assert points_for(Purchase("M100", 1299)) == 120


def test_totals_points_per_member():
    purchases = [Purchase("M100", 1000), Purchase("M200", 500), Purchase("M100", 2000)]
    assert balances(purchases) == {"M100": 300, "M200": 50}


@pytest.mark.parametrize(
    "points, expected",
    [(0, "bronze"), (999, "bronze"), (1000, "silver"), (4999, "silver"), (5000, "gold")],
)
def test_tier_depends_on_points(points, expected):
    assert tier(points) == expected

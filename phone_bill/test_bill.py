from bill import Usage, allowance_left, bill_pence, call_minutes


def test_rounds_each_call_up_to_a_whole_minute():
    assert call_minutes(Usage([61, 30], texts=0, data_mb=0)) == 3


def test_pays_only_the_line_rental_within_the_allowance():
    assert bill_pence(Usage([600, 1200], texts=50, data_mb=4000)) == 1500


def test_charges_for_minutes_over_the_allowance():
    assert bill_pence(Usage([60] * 310, texts=0, data_mb=0)) == 1500 + 10 * 8


def test_charges_for_texts_over_the_allowance():
    assert bill_pence(Usage([], texts=103, data_mb=0)) == 1500 + 3 * 5


def test_charges_for_each_gigabyte_started_over_the_allowance():
    assert bill_pence(Usage([], texts=0, data_mb=5120 + 1025)) == 1500 + 2 * 300


def test_reports_the_allowance_left():
    assert allowance_left(Usage([60] * 100, texts=40, data_mb=2048)) == {
        "minutes": 200,
        "texts": 60,
        "data_mb": 3072,
    }


def test_allowance_left_never_goes_negative():
    assert allowance_left(Usage([60] * 400, texts=150, data_mb=6000)) == {
        "minutes": 0,
        "texts": 0,
        "data_mb": 0,
    }

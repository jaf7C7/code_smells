from datetime import date

from vouchers import Voucher, VoucherBook, checkout

TODAY = date(2026, 6, 1)


def test_takes_the_voucher_value_off_the_basket():
    book = VoucherBook([Voucher("SAVE5", 500, date(2026, 12, 31))])
    assert checkout(book, 2000, "SAVE5", TODAY) == 1500


def test_never_charges_less_than_nothing():
    book = VoucherBook([Voucher("SAVE50", 5000, date(2026, 12, 31))])
    assert checkout(book, 2000, "SAVE50", TODAY) == 0


def test_ignores_an_unknown_code():
    book = VoucherBook([Voucher("SAVE5", 500, date(2026, 12, 31))])
    assert checkout(book, 2000, "NOPE", TODAY) == 2000


def test_ignores_an_expired_voucher():
    book = VoucherBook([Voucher("OLD5", 500, date(2026, 5, 31))])
    assert checkout(book, 2000, "OLD5", TODAY) == 2000


def test_accepts_a_voucher_on_its_expiry_date():
    book = VoucherBook([Voucher("LAST5", 500, TODAY)])
    assert checkout(book, 2000, "LAST5", TODAY) == 1500


def test_a_voucher_can_only_be_used_once():
    book = VoucherBook([Voucher("SAVE5", 500, date(2026, 12, 31))])
    assert checkout(book, 2000, "SAVE5", TODAY) == 1500
    assert checkout(book, 2000, "SAVE5", TODAY) == 2000

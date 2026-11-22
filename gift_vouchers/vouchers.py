from dataclasses import dataclass
from datetime import date


@dataclass(frozen=True)
class Voucher:
    code: str
    value_pence: int
    expires: date


class VoucherBook:
    def __init__(self, vouchers):
        self._vouchers = {voucher.code: voucher for voucher in vouchers}
        self._redeemed = set()

    def is_valid(self, code, today):
        voucher = self._vouchers.get(code)
        if voucher is None or code in self._redeemed or today > voucher.expires:
            return False
        self._redeemed.add(code)
        return True

    def value_of(self, code):
        return self._vouchers[code].value_pence


def checkout(book, basket_pence, code, today):
    if not book.is_valid(code, today):
        return basket_pence
    return max(basket_pence - book.value_of(code), 0)

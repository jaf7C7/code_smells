from dataclasses import dataclass
from decimal import Decimal

POINTS_PER_POUND = 10
TIERS = [("gold", 5000), ("silver", 1000), ("bronze", 0)]


@dataclass(frozen=True)
class Purchase:
    member_id: str
    amount_pence: int


def parse_purchase(row):
    member_id = row["member"].strip()
    if not member_id:
        raise ValueError("purchase has no member id")
    amount_pence = int(Decimal(row["amount"]) * 100)
    if amount_pence <= 0:
        raise ValueError(f"purchase amount must be positive: {row['amount']}")
    return Purchase(member_id, amount_pence)


def points_for(purchase):
    if purchase is None:
        return 0
    if not isinstance(purchase, Purchase):
        raise TypeError(f"expected a Purchase, got {type(purchase).__name__}")
    if purchase.amount_pence is None or purchase.amount_pence <= 0:
        return 0
    return purchase.amount_pence // 100 * POINTS_PER_POUND


def balances(purchases):
    if not purchases:
        return {}
    totals = {}
    for purchase in purchases:
        if purchase is None or not purchase.member_id:
            continue
        points = points_for(purchase)
        if points is None:
            points = 0
        totals[purchase.member_id] = totals.get(purchase.member_id, 0) + points
    return totals


def tier(points):
    if points is None:
        return "bronze"
    points = max(int(points), 0)
    for name, threshold in TIERS:
        if points >= threshold:
            return name
    return "bronze"

import math
from dataclasses import dataclass


@dataclass(frozen=True)
class Usage:
    call_seconds: list
    texts: int
    data_mb: int


def call_minutes(usage):
    return sum(math.ceil(seconds / 60) for seconds in usage.call_seconds)


def bill_pence(usage):
    calls = max(call_minutes(usage) - 300, 0) * 8
    texts = max(usage.texts - 100, 0) * 5
    data = math.ceil(max(usage.data_mb - 5120, 0) / 1024) * 300
    return 1500 + calls + texts + data


def allowance_left(usage):
    return {
        "minutes": max(300 - call_minutes(usage), 0),
        "texts": max(100 - usage.texts, 0),
        "data_mb": max(5120 - usage.data_mb, 0),
    }

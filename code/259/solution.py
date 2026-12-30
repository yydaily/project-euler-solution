from functools import lru_cache
from math import gcd


def solve(digits):
    @lru_cache(None)
    def values(left, right):
        final = right - left == len(digits)
        outside = None
        if right - left == len(digits) - 1:
            outside = int(digits[0] if left else digits[-1])
        number = int(digits[left:right])
        result = {number} if final else {(number, 1)}

        def add(p, q):
            if final:
                if p % q == 0 and p // q > 0:
                    result.add(p // q)
            else:
                # With only one digit left, either multiplication or a reciprocal
                # must clear the denominator of a non-integer.
                if outside is not None and (outside * p) % q:
                    if not left or (outside * q) % p:
                        return
                g = gcd(p, q) if q > 0 else -gcd(p, q)
                result.add((p // g, q // g))

        for cut in range(left + 1, right):
            for a, b in values(left, cut):
                for c, d in values(cut, right):
                    add(a * d + b * c, b * d)
                    add(a * d - b * c, b * d)
                    add(a * c, b * d)
                    if c:
                        add(a * d, b * c)
        return result

    return sum(values(0, len(digits)))


if __name__ == "__main__":
    print(solve("123456789"))

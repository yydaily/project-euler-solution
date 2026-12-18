from functools import lru_cache
from math import gcd


def solve(digits):
    @lru_cache(None)
    def values(left, right):
        final = right - left == len(digits)
        number = int(digits[left:right])
        result = {number} if final else {(number, 1)}

        def add(p, q):
            if final:
                if p % q == 0 and p // q > 0:
                    result.add(p // q)
            else:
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

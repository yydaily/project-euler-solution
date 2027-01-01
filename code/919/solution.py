from math import gcd, isqrt


def solve(limit):
    total = 0
    for s in (1, -1):
        for q in range(1, isqrt(8 * limit) + 1):
            # p/q = (a-b)/c, with b >= c and 4*cos(A) = s.
            factor = 2 if q % 2 == 0 else 1
            start = (-s * q) // 4 + 1
            end = isqrt((4 - s) * q * q // 2) - q
            step = (4+s)*q
            for divisor in (1, 3, 5, 15):
                if gcd(q, divisor) != 1:
                    continue
                g = factor*divisor
                last = min(end, g*limit//step-q)
                # 4 is its own inverse modulo every divisor of 15.
                first = start + (-4*s*q-start) % divisor
                if factor == 2 and first % 2 == 0:
                    first += divisor
                for p in range(first, last+1, g):
                    if gcd(4*p+s*q, 15) != divisor or gcd(p, q) != 1:
                        continue
                    perimeter = step*(q+p)//g
                    k = limit//perimeter
                    total += perimeter*k*(k+1)//2
    return total


if __name__ == "__main__":
    print(solve(10000000))

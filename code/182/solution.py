from math import gcd


def solve():
    phi = (1009 - 1) * (3643 - 1)
    # For these primes the minimum requires e = 3 (mod 4).
    return sum(e for e in range(3, phi, 4)
               if gcd(e, phi) == 1 and gcd(e - 1, phi) == 2)


if __name__ == "__main__":
    print(solve())

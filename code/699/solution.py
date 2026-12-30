from math import gcd


def solve(limit):
    seen = set()

    def visit(n, sigma, power3):
        if sigma % power3 == 0 or n in seen:
            return 0
        seen.add(n)
        m = n//power3
        missing = m//gcd(m, sigma)
        total = n if missing == 1 else 0
        bound = limit//n
        # The remaining factor R has sigma(R) < 3*R <= 3*bound.
        if bound < 5 or missing >= 3*bound:
            return total

        def extend(p):
            if n % p == 0:
                return 0
            result = 0
            power, factor = p, p+1
            while power <= bound:
                result += visit(n*power, sigma*factor, power3)
                power *= p
                factor += power
            return result

        x = sigma
        for p in (2, 3):
            while x % p == 0:
                x //= p
        p = 5
        while p <= bound and p*p <= x:
            if x % p == 0:
                total += extend(p)
                while x % p == 0:
                    x //= p
            p += 2
        if 5 <= x <= bound:
            total += extend(x)
        return total

    ans = 0
    three = 3
    while three <= limit:
        two = 1
        while two*three <= limit:
            seen.clear()  # The exponents of 2 and 3 never change.
            ans += visit(two*three, (2*two-1)*((3*three-1)//2), three)
            two *= 2
        three *= 3
    return ans


if __name__ == "__main__":
    print(solve(10**14))

def fixed(k):
    # Sum d+1 over the divisors d of 2^k-1.
    n = (1 << k)-1
    sigma = count = 1
    p = 3
    while p*p <= n:
        if n % p == 0:
            series = terms = 1
            while n % p == 0:
                n //= p
                series = series*p + 1
                terms += 1
            sigma *= series
            count *= terms
        p += 2
    if n > 1:
        sigma *= n+1
        count *= 2
    return sigma+count


def exact(k):
    return fixed(k) - sum(exact(j) for j in range(1, k) if k % j == 0)


if __name__ == "__main__":
    print(exact(60))

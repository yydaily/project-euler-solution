def solve(a, n):
    composite = bytearray(n + 1)
    for p in range(2, n + 1):
        if p*p > n:
            break
        if not composite[p]:
            composite[p*p::p] = b'\1' * ((n - p*p) // p + 1)
    result = 1
    for p in range(2, (n + 1) // 2 + 1):
        if composite[p]:
            continue
        e, u = 0, n // p
        while u:
            e += u
            u //= p
        v = 1
        if p == 2:
            u = a - 1 if a % 4 == 1 else a + 1
            v = (u & -u).bit_length() - 1
        else:
            while v < e and pow(a, p - 1, p ** (v + 1)) == 1:
                v += 1
        k = max(e - v, int(p == 2 and e >= 2 and a % 4 == 3))

        # Only larger exponents from other primes can affect the lcm.
        step = p
        for _ in range(k):
            if step > n:
                break
            step *= p
        if p != 2:
            step *= 2
        for r in range(step + 1, n + 1, step):
            if composite[r]:
                continue
            u, t = r - 1, 0
            while u % p == 0:
                u //= p
            x = pow(a, u, r)
            while x != 1:
                x = pow(x, p, r)
                t += 1
            k = max(t, k)
        result = result * pow(p, k, a) % a
    return result


if __name__ == "__main__":
    print(solve(1000000007, 10000000))

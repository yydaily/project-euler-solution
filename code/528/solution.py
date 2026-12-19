from math import comb

MOD = 10**9 + 7


def count(n, k, b):
    terms = [(n, 1)]
    power = 1
    for _ in range(k):
        power *= b
        if power >= n:
            break
        terms += [(x-power-1, -sign) for x, sign in terms if x > power]
    return sum(sign*comb(x+k, k) for x, sign in terms) % MOD


if __name__ == "__main__":
    print(sum(count(10**k, k, k) for k in range(10, 16)) % MOD)

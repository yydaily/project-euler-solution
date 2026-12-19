MOD = 10**9


def expected(k, a, b, c, crossings, power):
    # Directed walks b -> a and a -> c, followed by the extra round trips.
    first = (b-a)*(2*k-a-b)+(c-a)*(a+c-2)
    return (first+(k-1)*(c-a)*(crossings+power-3)) % MOD


def solve(limit):
    k = a = b = c = power = 1
    cross, same, total = 1, 0, 0
    for _ in range(limit):
        k, a, b, c = k*10 % MOD, a*3 % MOD, b*6 % MOD, c*9 % MOD
        power = power*2 % MOD
        total += expected(k, a, b, c, cross, power)
        cross, same = (cross+same) % MOD, 2*cross % MOD
    return total % MOD


if __name__ == "__main__":
    print(f"{solve(10000):09d}")

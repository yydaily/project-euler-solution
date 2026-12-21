MOD = 10**9 + 9


def combine(a, b):
    result = [0]*10
    for i, x in enumerate(a):
        for j, y in enumerate(b):
            result[i*j % 10] += x*y
    return [x % MOD for x in result]


def solve(r, m):
    total, place = 0, 1
    while place <= m:
        full, rest = divmod(m+1, 10*place)
        freq = [full*place + min(place, max(0, rest-d*place)) for d in range(10)]
        dist = [0, 1] + [0]*8
        e = r
        while e:
            if e & 1:
                dist = combine(dist, freq)
            freq = combine(freq, freq)
            e //= 2
        total += place*sum(d*v for d, v in enumerate(dist))
        place *= 10
    return total % MOD


if __name__ == "__main__":
    print(solve(234567, 765432))

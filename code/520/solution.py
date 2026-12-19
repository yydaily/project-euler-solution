MOD = 1000000123


def solve(limit):
    # Each state is (sum of signs, sum of signs excluding digit zero).
    states = {(0, 0): 1}
    for d in range(10):
        options = [(1, 1), (-1, 1)] if d % 2 == 0 else [(1, 1), (-1, -1), (0, 2)]
        updated = {}
        for (s, first), weight in states.items():
            for sign, factor in options:
                key = s+sign, first+(sign if d else 0)
                updated[key] = updated.get(key, 0) + weight*factor
        states = updated

    total = 0
    for (s, first), weight in states.items():
        power, series = s, 1
        for _ in range(limit):
            series = series * (1+power) % MOD
            power = power * power % MOD
            total += weight * first * series
    return total * pow(1024, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(39))

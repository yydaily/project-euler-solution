MOD = 87654321
BLOCKS = 1216562  # lcm(998, 2438)
BASE = (84, 116, 148, 180, 214, 250)


def solve(limit):
    period = 6*BLOCKS
    inverse = pow(200*BLOCKS, -1, MOD)
    power = 128  # 2^(n+1) at n = 6
    total = 0
    for t in range(BLOCKS):
        for j, avoid in enumerate(BASE):
            n = 6+6*t+j
            if n > limit:
                return total
            # Shift by whole periods to the first divisible value.
            shift = (power-2-avoid-200*t)*inverse % MOD
            first = n+period*shift
            if first <= limit:
                total += 1+(limit-first)//(period*MOD)
            power = power*2 % MOD
    return total


if __name__ == "__main__":
    print(solve(10**18))

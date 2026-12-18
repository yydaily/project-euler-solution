from collections import defaultdict


def count(length):
    # Difference = input digit sum minus the sum of product digits emitted so far.
    dp = {(0, 0): 1}
    steps = [[] for _ in range(137)]
    for carry in range(137):
        for digit in range(10):
            new, out = divmod(137 * digit + carry, 10)
            steps[carry].append((new, digit - out))
    for _ in range(length):
        nxt = defaultdict(int)
        for (carry, diff), ways in dp.items():
            for new, delta in steps[carry]:
                nxt[new, diff + delta] += ways
        dp = nxt
    return sum(dp[carry, sum(map(int, str(carry)))] for carry in range(137))


if __name__ == "__main__":
    print(count(18))

MOD = 1234567890


def solve(n):
    cnt = []
    x = n
    while x:
        cnt.append(x-x//2)
        x //= 2

    # The losing triples have a uniquely determined third Grundy value.
    losing = sum(a*b*cnt[i ^ j] for i, a in enumerate(cnt)
                 for j, b in enumerate(cnt) if (i ^ j) < len(cnt))
    return (n**3-losing) % MOD


if __name__ == "__main__":
    print(solve(123456787654321))

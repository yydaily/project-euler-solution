MOD = 10**16


def matching(n, k, l):
    # Track the exact prefix separately from prefixes already below n.
    less = {}
    prefix = diff = 0
    for i in reversed(range(n.bit_length())):
        step = (1 << (i % k)) - (1 << (i % l))
        new = {}

        def add(key, count, total):
            c, s = new.get(key, (0, 0))
            new[key] = ((c+count) % MOD, (s+total) % MOD)

        for d, (count, total) in less.items():
            add(d, count, 2*total)
            add(d+step, count, 2*total+count)
        bit = (n >> i) & 1
        if bit:
            add(diff, 1, 2*prefix)
        prefix = 2*prefix+bit
        diff += bit*step
        less = new
    return (less.get(0, (0, 0))[1]+(n if diff == 0 else 0)) % MOD


if __name__ == "__main__":
    answer = sum(matching(10**16, k, l) for k in range(3, 7)
                 for l in range(1, k-1))
    print(f"{answer % MOD:016d}")

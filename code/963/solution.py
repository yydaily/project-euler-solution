from collections import Counter, defaultdict

BASE = 1 << 46
UNIT = 2048


def values(n):
    table = [0]
    for i in range(1, n+1):
        q, r = divmod(i, 3)
        key = table[q]
        f = key // BASE
        if r == 1:
            key += UNIT * BASE
        elif r == 2:
            key ^= 1
        elif f:
            key -= (UNIT if f >= 2*UNIT else f//2) * BASE
        else:
            # Appending zero shifts every earlier two into a new bucket.
            key &= 1
            bit = 1
            while q:
                q, digit = divmod(q, 3)
                if digit == 2:
                    key += 1 << bit
                else:
                    bit += 5
        table.append(key)
    return table


def solve(n):
    classes = list(Counter(values(n)[1:]).items())
    pairs = defaultdict(int)
    for i, (a, x) in enumerate(classes):
        pairs[2*(a & ~1)] += x*(x+1)//2
        for j in range(i):
            b, y = classes[j]
            pairs[a+b-2*(a & b & 1)] += x*y
    return sum(count*count for count in pairs.values())


if __name__ == "__main__":
    print(solve(100000))

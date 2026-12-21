from math import comb

MOD = 10**9 + 7


def boxes(w, h):
    if h < 3:
        return int(w == 1)
    if w == 3:
        return 0
    if w == 4:
        return (9, 40)[h-3]
    if w == 5:
        return (27, 78, 136)[h-3]
    total = 0
    for a in range(h):
        for c in range(h):
            total += min(w-a, h-c)*min(h-a, w-c)
    if w-h < 3:
        total -= (18, 10, 2)[w-h]
    return total


def small(n):
    return sum(boxes(w, h)*(n-w+1)*(n-h+1)*(1 if w == h else 2)
               for w in range(1, n+1) for h in range(1, w+1))


def solve(n):
    if n < 6:
        return small(n)
    start = 6+n%2
    values = [small(start+2*i) for i in range(9)]
    total = 0
    for i in range(9):
        total += values[0]*comb((n-start)//2, i)
        values = [b-a for a, b in zip(values, values[1:])]
    return total % MOD


if __name__ == "__main__":
    print(solve(10**18))

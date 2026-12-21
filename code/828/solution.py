def score(target, numbers):
    values = [set() for _ in range(64)]
    for i, v in enumerate(numbers):
        values[1 << i].add(v)
    cost = [sum(v for i, v in enumerate(numbers) if m & (1 << i))
            for m in range(64)]
    for m in sorted(range(1, 64), key=cost.__getitem__):
        out = values[m]
        a = (m-1) & m
        while a:
            b = m ^ a
            if a < b:
                for x in values[a]:
                    for y in values[b]:
                        hi, lo = (x, y) if x >= y else (y, x)
                        out.add(x+y)
                        out.add(x*y)
                        if hi > lo:
                            out.add(hi-lo)
                        if hi % lo == 0:
                            out.add(hi//lo)
            a = (a-1) & m
        if target in out:
            return cost[m]
    return 0


def solve():
    mod = 1005075251
    total, weight = 0, 1
    with open("data") as rows:
        for line in rows:
            target, *numbers = map(int, line.replace(":", ",").split(","))
            weight = weight*3 % mod
            total = (total + weight*score(target, numbers)) % mod
    return total


if __name__ == "__main__":
    print(solve())

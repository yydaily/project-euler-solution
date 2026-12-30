from functools import lru_cache


def prefix(x, m):
    path = []
    while x & (x-1):
        if len(path) == m:
            return []
        path.append(x)
        x = 3*x+1 if x % 2 else x//2
    return path


def reversed_pair(path):
    num = den = 1
    for i in range(1, len(path)):
        if path[i-1] % 2:
            num *= 3
        else:
            den *= 2
        if num < den and path[i] > path[0]:
            return True
    return False


def branch(x, steps):
    # Here x % 6 == 4. Both predecessors force a doubling next.
    if steps == 1:
        return 2
    return ancestors(4*x, steps-2) + ancestors(2*((x-1)//3), steps-2)


cached_branch = lru_cache(None)(branch)


def ancestors(x, steps):
    if not steps or x % 3 == 0:
        return 1
    # Follow forced even predecessors until the next branching point.
    while x % 6 != 4:
        x *= 2
        steps -= 1
        if not steps:
            return 1
    if steps <= 20:
        return cached_branch(x % (2*3**((steps+1)//2)), steps)
    return branch(x, steps)


def solve(m):
    a, b = 0, 1
    for _ in range(m):
        a, b = b, a+b

    # Every reversed comparison visits a value below 400 for m <= 90.
    bound = max(max(prefix(x, m), default=0) for x in range(1, 400))
    bad = {}
    for x in range(3, bound+1):
        path = prefix(x, m)
        if reversed_pair(path):
            bad[x] = path

    # Count only from the last reversal start in a prefix.
    for x, path in bad.items():
        if not any(y in bad for y in path[1:]):
            a += ancestors(x, m-len(path))
    return a


if __name__ == "__main__":
    print(solve(90))

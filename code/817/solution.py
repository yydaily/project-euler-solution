from math import isqrt


def solve(limit):
    p = 10**9+7
    total = 0
    pending = set()
    for d in range(1, limit+1):
        root = pow(p-d, (p+1)//4, p)
        if root*root % p == p-d:
            total += min(root, p-root)
        else:
            pending.add(d)

    for k in range(1, 257):
        if not pending:
            break
        top = k*p*p
        for m in range(isqrt(top-limit*p-1)+1, isqrt(top-1)+1):
            d = k*p - m*m//p
            if d in pending:
                pending.remove(d)
                total += m
    if pending:
        raise ValueError("Search bound exhausted")
    return total


if __name__ == "__main__":
    print(solve(100000))

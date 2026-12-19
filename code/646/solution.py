MOD = 10**9+7


def solve(n, low, high):
    # Negative signs encode the Liouville weight.
    a, b = [1], [1]
    for p in range(2, n+1):
        if any(p % d == 0 for d in range(2, p)):
            continue
        e, q = 0, n
        while q:
            q //= p
            e += q
        if len(a) > len(b):
            a, b = b, a
        size = len(a)
        for i in range(size*e):
            a.append(-p*a[i])

    a.sort(key=abs)
    b.sort(key=abs)

    def prefix(bound):
        total = j = subtotal = 0
        for x in reversed(a):
            while j < len(b) and abs(x*b[j]) <= bound:
                subtotal += b[j]
                j += 1
            total += x*subtotal
        return total

    return (prefix(high)-prefix(low-1)) % MOD


if __name__ == "__main__":
    print(solve(70, 10**20, 10**60))

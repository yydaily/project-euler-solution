MOD = 10**9+7


def advance(mask, copies):
    result = 0
    for state in range(18):
        if not (mask >> state & 1):
            continue
        a, b, used = state//6, state//2 % 3, state % 2
        for pair in range(2-used):
            left = copies-a-b-2*pair
            if left >= 0:
                result |= 1 << (6*b+2*(left % 3)+used+pair)
    return result


def one_suit(n, m):
    # At most m occupied positions, hence a polynomial of degree <= m for n >= m.
    masks = [1]
    edges = []
    for mask in masks:
        edges.append([])
        for copies in range(5):
            dest = advance(mask, copies)
            if dest:
                if dest not in masks:
                    masks.append(dest)
                edges[-1].append((copies, masks.index(dest)))

    dp = [[0]*(m+1) for _ in masks]
    dp[0][0] = 1
    result = [0]*(m+1)
    lo, hi = (n, n) if n <= 2*m else (m, 2*m)
    inv = [0]+[pow(i, -1, MOD) for i in range(1, hi-lo+1)]
    for length in range(1, hi+1):
        new = [[0]*(m+1) for _ in masks]
        for row, moves in zip(dp, edges):
            for c, dest in moves:
                target = new[dest]
                for i in range(c, m+1):
                    target[i] = (target[i]+row[i-c]) % MOD
        dp = new
        if length < lo:
            continue
        # This sample has the same Lagrange weight for every tile count.
        weight = 1
        for j in range(lo, hi+1):
            if j != length:
                factor = inv[length-j] if j < length else -inv[j-length]
                weight = weight*(n-j)*factor % MOD
        for mask, row in zip(masks, dp):
            if mask & 3:
                for k, value in enumerate(row):
                    result[k] = (result[k]+weight*value) % MOD
    return result


def multiply(a, b):
    return [sum(a[j]*b[i-j] for j in range(i+1)) % MOD for i in range(len(a))]


def solve(n, suits, t):
    counts = one_suit(n, 3*t+2)
    base, result = counts[::3], counts[2::3]
    e = suits-1
    while e:
        if e % 2:
            result = multiply(result, base)
        base = multiply(base, base)
        e //= 2
    return suits*result[t] % MOD


if __name__ == "__main__":
    print(solve(10**8, 10**8, 30))

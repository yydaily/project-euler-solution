def solve(n, m):
    limit = min(n-m, (60*n + m-1)//m)
    phi = list(range(limit + 1))
    for p in range(2, limit + 1):
        if phi[p] == p:
            for j in range(p, limit + 1, p):
                phi[j] -= phi[j] // p

    scale = 10**24
    weight = scale
    total = 0
    for k in range(1, limit + 1):
        weight = weight * (n-m-k+1) // (n-k+1)
        total += weight * phi[k]
    unit = scale // 10**6
    return (total + unit//2) // unit


if __name__ == "__main__":
    value = solve(12_345_678, 12_345)
    print(f"{value//10**6}.{value%10**6:06d}")

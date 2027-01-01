def solve(n):
    value = [0]*(n+1)
    ways = [[0]*(n//2+1) for _ in range(n+1)]
    ways[0][0] = 1
    for k in range(1, n+1):
        child = 2*value[(k-1)//2]
        value[k] = max(0, child+1) if k % 2 else min(0, child-1)
        # Store score + floor(s/2), which never decreases when adding a pile.
        for s in range(k, n+1):
            shift = s//2 - (s-k)//2 + value[k]
            high = min(3*(s-k)//2, (n-s%2)//2-shift)
            src, dst = ways[s-k], ways[s]
            for i in range(high+1):
                dst[i+shift] += src[i]
    return sum(ways[n])


if __name__ == "__main__":
    print(solve(300))

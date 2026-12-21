from collections import Counter

MOD = 1001001011


def histograms(n):
    scale = 1 << n
    high = low = [scale, -scale]
    all_words, cold = Counter(), Counter()
    for size in range(2, n+1):
        half = len(high)
        u, d = [0]*(2*half), [0]*(2*half)
        for w in range(2*half):
            a, b = high[w % half], low[w//2]
            if a < b:
                step = scale
                while (a//step+1)*step >= b:
                    step //= 2
                a = b = (a//step+1)*step
                if size == n:
                    cold[a] += 1
            u[w], d[w] = a, b
        high, low = u, d
    all_words.update(high)
    return all_words, cold


def count(hist, k, exact):
    dist = {0: 1}
    for _ in range(k//2):
        nxt = Counter()
        for x, f in hist.items():
            for y, g in dist.items():
                nxt[x+y] += f*g
        dist = {s: v % MOD for s, v in nxt.items()}

    scores = sorted(dist)
    pref = [0]
    for s in scores:
        pref.append((pref[-1] + dist[s]) % MOD)
    total = 0
    for z, f in hist.items():
        j = len(scores)
        pairs = 0
        for x in scores:
            if exact:
                ways = dist.get(-z-x, 0)
            else:
                while j and scores[j-1] + x + z >= 0:
                    j -= 1
                ways = pref[j]
            pairs += ways * dist[x]
        total += f * (pairs % MOD)
    return total % MOD


def solve(n, k):
    all_words, cold = histograms(n)
    return (count(all_words, k, False) + count(cold, k, True)) % MOD


if __name__ == "__main__":
    print(solve(20, 7))

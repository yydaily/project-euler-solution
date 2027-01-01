def score(primes, k, n):
    best = primes[k - 1]
    r = -n % k
    loss = [0] * (r + 1)
    parts = []
    for i in range(1, r + 1):
        single = best - primes[k - 1 - i]
        split = single + 1
        for j in parts:
            if 2*j > i:
                break
            split = min(split, loss[j] + loss[i-j])
        if single < split:
            parts.append(i)
        loss[i] = min(single, split)
    return n * best - loss[r]


def solve(k):
    primes = []
    x = 2
    while len(primes) <= k:
        prime = True
        for p in primes:
            if p * p > x:
                break
            if x % p == 0:
                prime = False
                break
        if prime:
            primes.append(x)
        x += 1
    return score(primes, k, primes[k])


if __name__ == "__main__":
    print(solve(7000))

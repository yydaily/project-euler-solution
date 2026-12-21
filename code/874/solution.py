def score(primes, k, n):
    best = primes[k - 1]
    r = -n % k
    loss = [0] * (r + 1)
    for i in range(1, r + 1):
        v = best - primes[k - 1 - i]
        for j in range(1, i // 2 + 1):
            v = min(v, loss[j] + loss[i - j])
        loss[i] = v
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

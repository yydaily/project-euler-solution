from math import gcd


def solve(n):
    largest = [1]*(n+1)
    for p in range(2, n+1):
        if largest[p] == 1:
            for j in range(p, n+1, p):
                largest[j] = p

    dp = [{} for _ in range(n+1)]
    dp[0][1] = 1.0
    for p in range(n, 1, -1):
        if largest[p] != p:
            continue
        for length in range(n//p*p, 1, -p):
            if largest[length] != p:
                continue
            # Descending sizes keep this length out of the source.
            for used in range(n-length, -1, -1):
                for order, w in dp[used].items():
                    new = order//gcd(order, length)*length
                    for size in range(used+length, n+1, length):
                        w /= size-used
                        row = dp[size]
                        row[new] = row.get(new, 0.0)+w

        # Later cycles cannot contain p. Cash out its squared contribution.
        for i, row in enumerate(dp):
            reduced = {}
            for order, w in row.items():
                while order % p == 0:
                    order //= p
                    w *= p*p
                reduced[order] = reduced.get(order, 0.0)+w
            dp[i] = reduced

    # Fill all remaining places with fixed points.
    value = 0.0
    for i in range(n+1):
        value = value/(n-i+1)+dp[i].get(1, 0.0)
    return value


if __name__ == "__main__":
    print(f"{solve(350):.9e}".replace("e+", "e"))

from math import comb, factorial, isqrt

MOD = 10**9 + 7


def solve(n):
    total, product = n, 1
    stirling = [1]
    for k in range(1, n):
        if k > 1 and all(k % p for p in range(2, isqrt(k)+1)):
            product *= k
        count = (n-k)//product
        if not count:
            break
        stirling.append(0)
        for j in range(k, 0, -1):
            stirling[j] = j*stirling[j] + stirling[j-1]
        stirling[0] = 0
        powers = sum(stirling[j]*factorial(j)*comb(count+1, j+1)
                     for j in range(1, k+1))
        total += (-product)**k * powers // factorial(k)
    return total % MOD


if __name__ == "__main__":
    print(solve(1000000000000000000))

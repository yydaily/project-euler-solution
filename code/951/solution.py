from math import comb


def solve(n):
    unfair = 0
    prev = [1] + [0]*n
    for k in range(1, n+1):
        row = [0]*(n+1)
        prefix = 0
        for s in range(1, n+1):
            prefix += prev[s-1]
            row[s] = prefix - (prev[s-2] if s >= 2 else 0)
        unfair += 2*row[n]*(row[n] + prev[n])
        prev = row
    return comb(2*n, n) - unfair


if __name__ == "__main__":
    print(solve(26))

from math import isqrt


def solve(n):
    root = isqrt(n)
    small = [i-1 for i in range(root+1)]
    large = [0]+[n//i-1 for i in range(1, root+1)]
    for p in range(2, root+1):
        if small[p] == small[p-1]:
            continue
        before = small[p-1]
        for i in range(1, min(root, n//(p*p))+1):
            j = i*p
            large[i] -= (large[j] if j <= root else small[n//j])-before
        for i in range(root, p*p-1, -1):
            small[i] -= small[i//p]-before

    small[0] = 0
    return n-sum(large[i]-small[i-1] for i in range(1, root+1))


if __name__ == "__main__":
    print(solve(10**10))

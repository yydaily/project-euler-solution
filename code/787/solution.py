from math import isqrt


def solve(n):
    if n < 2:
        return 0
    limit = min(n, 5*isqrt(n)+1)
    small = [i*i//8 - (i-1)**2//8 for i in range(limit+1)]
    for i in range(1, limit+1):
        v = small[i]
        if v:
            for j in range(3*i, limit+1, 2*i):
                small[j] -= v
        small[i] += small[i-1]

    large = [0]*((n//(limit+1)+1)//2)
    for h in range(len(large)-1, -1, -1):
        i = 2*h+1
        t = n//i
        total = t*t//8
        r = isqrt(t)
        for d in range(3, r+1, 2):
            q = t//d
            total -= small[q] if q <= limit else large[i*d//2]
        previous = (t//3+1)//2
        for q in range(3, t//(r+1)+1):
            next_count = (t//(q+1)+1)//2
            total -= (previous-next_count)*small[q]
            previous = next_count
        large[h] = total
    return 1 + 2*(small[n] if n <= limit else large[0])


if __name__ == "__main__":
    print(solve(10**9))

import numpy as np
from numba import njit

LEFT, RIGHT, FIRST, LAST, SIZE, REV, PRIORITY = range(7)
MOD = 10**9


@njit
def flip(t, x):
    if x:
        t[x, LEFT], t[x, RIGHT] = t[x, RIGHT], t[x, LEFT]
        t[x, FIRST], t[x, LAST] = t[x, LAST], t[x, FIRST]
        t[x, REV] ^= 1


@njit
def push(t, x):
    if t[x, REV]:
        flip(t, t[x, LEFT])
        flip(t, t[x, RIGHT])
        t[x, REV] = 0


@njit
def join(t, x, y):
    # Row zero is a temporary anchor. Its size stays zero.
    tail, side = 0, RIGHT
    while x and y:
        if t[x, PRIORITY] > t[y, PRIORITY]:
            push(t, x)
            t[x, SIZE] += t[y, SIZE]
            t[tail, side] = x
            tail, side, x = x, RIGHT, t[x, RIGHT]
        else:
            push(t, y)
            t[y, SIZE] += t[x, SIZE]
            t[tail, side] = y
            tail, side, y = y, LEFT, t[y, LEFT]
    t[tail, side] = x or y
    return t[0, RIGHT]


@njit
def split(t, x, k, fresh):
    # Append nodes to the right spine of a and the left spine of b.
    a = b = 0
    while x:
        push(t, x)
        left = t[x, LEFT]
        start = t[x, FIRST]
        end = t[x, LAST]
        before = t[left, SIZE]
        after = before+abs(end-start)+1
        if k <= before:
            t[x, SIZE] -= k
            t[b, LEFT] = x
            b, x = x, left
        else:
            t[a, RIGHT] = x
            t[x, SIZE] = k
            a = x
            if k < after:
                step = 1 if end >= start else -1
                cut = start+step*(k-before)
                t[x, LAST] = cut-step
                t[fresh, FIRST] = cut
                t[fresh, LAST] = end
                t[fresh, SIZE] = after-k
                break
            k -= after
            x = t[x, RIGHT]
    # The new suffix is joined separately; exclude it from the spine sizes.
    if x and b:
        p = t[0, LEFT]
        while True:
            t[p, SIZE] -= t[fresh, SIZE]
            if p == b:
                break
            p = t[p, LEFT]
    t[b, LEFT] = t[x, RIGHT] if x else 0
    t[a, RIGHT] = 0
    first = t[0, RIGHT]
    return first, join(t, fresh if x else 0, t[0, LEFT])


@njit
def score(t, x, offset):
    if not x:
        return 0
    push(t, x)
    left, right = t[x, LEFT], t[x, RIGHT]
    start, end = t[x, FIRST], t[x, LAST]
    length = abs(end-start)+1
    sign = 1 if end >= start else -1
    i = offset+t[left, SIZE]
    r = length % (2*MOD)
    s1 = r*(r-1)//2 % MOD
    s2 = s1*(2*r-1) % MOD * 666666667 % MOD
    value = (i % MOD)*(start % MOD) % MOD*(r % MOD) % MOD
    value += ((start+sign*i) % MOD)*s1 + sign*s2
    return (value+score(t, left, offset)+score(t, right, i+length)) % MOD


@njit
def solve(n, k):
    t = np.zeros((2*k+2, 7), np.int64)
    t[1, LAST], t[1, SIZE] = n-1, n
    for i in range(1, len(t)):
        t[i, PRIORITY] = (48271*t[i-1, PRIORITY]+1) % 2147483647
    x = a = b = 1
    for i in range(k):
        left, rest = split(t, x, min(a, b), 2*i+2)
        mid, right = split(t, rest, abs(a-b)+1, 2*i+3)
        flip(t, mid)
        x = join(t, join(t, left, mid), right)
        a, b = (a+b) % n, (a+2*b) % n
    return score(t, x, 0)


if __name__ == "__main__":
    print(solve(10**18, 10**6))

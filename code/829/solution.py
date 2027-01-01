from heapq import heappop, heappush
from math import isqrt
from functools import lru_cache


def split(n):
    root = isqrt(n)
    divisors = [1]
    v = n
    p = 2
    while v > 1:
        if p*p > v:
            p = v
        size, power = len(divisors), 1
        while v % p == 0:
            v //= p
            power *= p
            for i in range(size):
                x = divisors[i]*power
                if x <= root:
                    divisors.append(x)
        p += 1 if p == 2 else 2
    return max(divisors)


@lru_cache(None)
def shape(n):
    x = split(n)
    return () if x == 1 else (shape(x), shape(n//x))


class Stream:
    def __init__(self, key):
        self.values = []
        self.key = key
        self.heap = []
        self.rows = 0
        self.first = 0
        if key:
            self.left, self.right = map(stream, key)

    def get(self, i):
        while len(self.values) <= i:
            self.values.append(self.next())
        return self.values[i]

    def next(self):
        if not self.key:
            n = self.values[-1]+1 if self.values else 2
            while True:
                for p in self.values:
                    if p*p > n:
                        return n
                    if n % p == 0:
                        break
                else:
                    return n
                n += 1
        while True:
            # Every unused row starts at a product of at least x squared.
            while not self.heap or self.left.get(self.rows)**2 <= self.heap[0][0]:
                x = self.left.get(self.rows)
                while self.right.get(self.first) < x:
                    self.first += 1
                heappush(self.heap, (x*self.right.get(self.first), x, self.first))
                self.rows += 1
            n = self.heap[0][0]
            best = split(n)
            found = False
            while self.heap[0][0] == n:
                _, x, j = heappop(self.heap)
                found |= best == x
                heappush(self.heap, (x*self.right.get(j+1), x, j+1))
            if found:
                return n


@lru_cache(None)
def stream(key):
    return Stream(key)


def solve():
    total = 0
    for n in range(2, 32):
        v = 1
        for i in range(n, 1, -2):
            v *= i
        total += stream(shape(v)).get(0)
    return total


if __name__ == "__main__":
    print(solve())

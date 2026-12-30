from functools import lru_cache

MOD = 998244353
ANY = -1


def accepts(v, x):
    return v == ANY or (x & v) != 0


def reduce_mask(v, bit):
    return ANY if v == ANY or (v & bit) else v >> 1


def solve(n, bound):
    # Number of parity strings with fixed ends and no consecutive ones.
    patterns = [[1, 0, 0, 1]]
    for _ in range(1, n):
        a, b, c, d = patterns[-1]
        patterns.append([(a+b) % MOD, a, (c+d) % MOD, c])

    @lru_cache(None)
    def row(top, left, right, stable=False):
        result = [0] * (n+1)
        if left == 0 or right == 0:
            return result
        if top == 0:
            result[1] = int(left == right == ANY)
        elif stable:
            for pair in range(4):
                a = reduce_mask(left, pair >> 1)
                b = reduce_mask(right, pair & 1)
                child = row(top//2, a, b)
                for k in range(1, n+1):
                    result[k] = (result[k] + patterns[k-1][pair]*child[k]) % MOD
        elif top % 2 == 0:
            base = row(top-1, left, right)
            u = [accepts(left, top)] + row(top-1, left, top)[1:]
            v = result if left == top else row(top, top, right)
            end = accepts(right, top)
            for k in range(1, n+1):
                total = base[k] + u[k-1]*end
                for i in range(k-1):
                    total += u[i]*v[k-1-i]
                result[k] = total % MOD
        else:
            base = row(top, left, right, True)
            u = row(top, left, 1, True)
            v = result if left == 1 else row(top, 1, right)
            for k in range(1, n+1):
                total = base[k]
                for i in range(1, k):
                    total += u[i]*v[k-i]
                result[k] = total % MOD
        return result

    return row(bound, ANY, ANY)[n]


if __name__ == "__main__":
    print(solve(123, 123456789))

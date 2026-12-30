from math import comb


def solve(n):
    # With a faces fixed, at most 6*(6-a) more wins are possible.
    states = {(0, 0, 0, 19, 19, 19): 1}
    total = 0
    for used in range(1, min(18, n) + 1):
        nxt = {}
        for (a, b, c, u, v, w), ways in states.items():
            for x in range(7-a):
                i = a + x
                r = max(0, u - b*x)
                if r > 6*(6-i):
                    break
                for y in range(7-b):
                    j = b + y
                    s = max(0, v - c*y)
                    if s > 6*(6-j):
                        break
                    for z in range(7-c):
                        if not (x or y or z):
                            continue
                        k = c + z
                        t = max(0, w - a*z)
                        if t > 6*(6-k):
                            break
                        # Rotate to the least (face count, deficit), breaking ties cyclically.
                        a_key, b_key, c_key = 20*i + r, 20*j + s, 20*k + t
                        if a_key <= b_key and a_key < c_key:
                            key = i, j, k, r, s, t
                        elif b_key <= c_key and b_key < a_key:
                            key = j, k, i, s, t, r
                        else:
                            key = k, i, j, t, r, s
                        nxt[key] = nxt.get(key, 0) + ways
        states = nxt
        total += comb(n, used) * states.get((6, 6, 6, 0, 0, 0), 0)
    return total // 3


if __name__ == "__main__":
    print(solve(30))

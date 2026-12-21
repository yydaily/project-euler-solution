# Endpoints 0,1 are red/blue X, 2,3 red/blue O, 4 is open.
from fractions import Fraction


def value(n, a, b):
    if n == 0:
        return 0, 0
    if a == 4:
        a, b = b, a
    r = n//2
    if b != 4 and a//2 != b//2:
        return 0, r % 2 if n % 2 else int(a % 2 == b % 2)
    sign = 1 if a >= 2 else -1
    if b == 4 and n % 2 == 0:
        return 0, r % 2
    if n % 2 and b != 4 and (a % 2 == b % 2) != (r % 2 == 0):
        return 0, r % 2
    return Fraction(sign, 2**((n-1)//2)), 0


def verify(n, b):
    moves = [set(), set()]
    for i in range(n):
        for j in range(4):
            if i == 0 and j != 3:
                continue
            if i == n-1 and b != 4 and b+j != 3:
                continue
            x, u = value(i, 0, j)
            y, v = value(n-i-1, j, b)
            moves[j//2].add((x+y, u ^ v))
    t, star = value(n, 0, b)
    if t:
        # -1 has no left option. Smaller fractions have left option 2*t.
        assert all(x >= 0 for x, p in moves[1])
        assert (0, 0) in moves[1]
        if t == -1:
            assert not moves[0]
        else:
            assert all(x <= 2*t for x, p in moves[0])
            assert {p for x, p in moves[0] if x == 2*t} == {0}
    else:
        for side, options in enumerate(moves):
            assert all(x >= 0 if side else x <= 0 for x, p in options)
            tied = {p for x, p in options if x == 0}
            assert tied == {1-star} or (not tied and star == 0)


if __name__ == "__main__":
    for n in range(1, 16):
        for b in range(5):
            verify(n, b)
    print("All strip reductions agree.")

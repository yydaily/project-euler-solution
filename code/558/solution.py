from numba import njit
import numpy as np

# Successive four-decimal-place chunks of r and r^2.
R = (14655, 7123, 1876, 7680, 2665, 6731, 2252, 1993, 9108, 255, 7756, 8472)
R2 = (21478, 9903, 5704, 7873, 5402, 6214, 9649, 3098, 7364, 9167, 6615, 370)


@njit
def nonnegative(a, b, c):
    if b == 0 and c == 0:
        return a >= 0
    approx = a + 1.465571231876768*b + 2.1478990357047874*c
    if abs(approx) > 1e-14*(abs(a)+abs(b)+abs(c)):
        return approx > 0
    bound = abs(b)+abs(c)
    v = a
    for i in range(len(R)):
        v = 10000*v + R[i]*b + R2[i]*c
        if abs(v) > bound:
            return v > 0
    raise ArithmeticError("insufficient precision")


@njit
def solve(n):
    powers = np.zeros((100, 3), dtype=np.int64)
    x, y, z = 1, 0, 0
    size = 0
    while nonnegative(n*n-x, -y, -z):
        powers[size] = x, y, z
        size += 1
        x, y, z = z, x, y+z
    total = 0
    for j in range(1, n+1):
        a, b, c = j*j, 0, 0
        i = size-1
        while i >= 0:
            x, y, z = powers[i]
            if nonnegative(a-x, b-y, c-z):
                a, b, c = a-x, b-y, c-z
                total += 1
                i -= 3
            else:
                i -= 1
        # Multiply the exact remainder by r to expose each fractional digit.
        while a or b or c:
            a, b, c = c, a, b+c
            i += 1
            if i >= 0 and nonnegative(a-1, b, c):
                a -= 1
                total += 1
                i = -3
    return total


if __name__ == "__main__":
    print(solve(5000000))

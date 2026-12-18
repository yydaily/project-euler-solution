def squares(n):
    # The polynomial difference also works across negative indices.
    return n * (n + 1) * (2*n + 1) // 6


def solve(length):
    seed = 123456
    mass = moment = initial = 0
    for i in range(1, length + 1):
        seed = (seed >> 1) ^ (926252 if seed & 1 else 0)
        beans = (seed & 2047) + 1
        mass += beans
        moment += i * beans
        initial += i*i * beans

    # A consecutive interval of mass+1 bowls, with one missing bean.
    left, rem = divmod(moment - mass*(mass - 1)//2, mass)
    right = left + mass
    gap = right - rem
    final = squares(right) - squares(left - 1) - gap*gap
    return (final - initial) // 2


if __name__ == "__main__":
    print(solve(1500))

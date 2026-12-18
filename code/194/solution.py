from math import comb

MOD = 10**8


def extensions(colours, bottom_edge):
    # Left endpoints, right endpoints, upper inner, lower inner, centre.
    neighbours = [(), (0,), (0,), (1, 2) if bottom_edge else (2,),
                  (0, 2), (1, 3), (4, 5)]
    assigned = [0, 1] + [0] * 5

    def visit(i, used):
        if i == 7:
            return 1
        blocked = {assigned[j] for j in neighbours[i]}
        total = 0
        for colour in range(used):
            if colour not in blocked:
                assigned[i] = colour
                total += visit(i + 1, used)
        if used < colours:
            # All unused colours are interchangeable until first chosen.
            assigned[i] = used
            total += (colours - used) * visit(i + 1, used + 1)
        return total % MOD

    return visit(2, 2)


def count(a, b, c):
    arrangements = comb(a + b, a)
    return (arrangements * c * (c - 1) * pow(extensions(c, True), a, MOD)
            * pow(extensions(c, False), b, MOD)) % MOD


if __name__ == "__main__":
    print(f"{count(25, 75, 1984):08d}")

from functools import lru_cache
from math import comb


def rolls(dice, sides, top, target):
    @lru_cache(None)
    def count(face, need, total):
        if total < need or total > face * need:
            return 0
        left = dice - top + need
        ways = 0
        for copies in range(left + 1):
            if copies < need:
                rest = count(face - 1, need - copies, total - copies * face)
            elif total == face * need:
                # All ties at the cutoff are assigned. Other dice are strictly smaller.
                rest = (face - 1) ** (left - copies)
            else:
                break
            ways += comb(left, copies) * rest
        return ways

    return count(sides, top, target)


if __name__ == "__main__":
    print(rolls(20, 12, 10, 70))

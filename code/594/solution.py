from functools import lru_cache


def solve(a, b):
    length = 2*(a+b)
    initial = 0
    for d, copies in enumerate((a, b, a, b)):
        for _ in range(copies):
            initial = 4*initial + d

    @lru_cache(None)
    def count(word, blocked):
        total = 0
        sorted_word = True
        earlier = 0
        for i in range(length-1):
            pair = (word >> (2*i)) & 15
            x, y = pair & 3, pair >> 2
            if x <= y:
                continue
            sorted_word = False
            bit = 1 << i
            if not blocked & bit:
                delta = (x ^ y) << (2*i)
                nxt = word ^ delta ^ (delta << 2)
                # A neighboring swap can unblock a skipped position.
                mask = (blocked | earlier) & ~(bit | (bit >> 1) | (bit << 1))
                total += count(nxt, mask)
            earlier |= bit
            # A skipped zero cannot move right to unblock this position.
            if y == 0:
                break
        return 1 if sorted_word else total

    return count(initial, 0)


if __name__ == "__main__":
    print(solve(4, 2))

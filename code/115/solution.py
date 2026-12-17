from collections import deque
from itertools import count


def first_length(minimum, limit):
    recent = deque([1] * minimum)
    ways = red = 1
    for n in count(minimum):
        ways += red
        if ways > limit:
            return n
        # Read F(n - minimum) before replacing it with F(n).
        red += recent.popleft()
        recent.append(ways)


if __name__ == "__main__":
    print(first_length(50, 1_000_000))

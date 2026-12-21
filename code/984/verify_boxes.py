from itertools import product
from solution import boxes


def connected(w, h, a, b, c, d):
    cells = {(x, y) for x in range(w) for y in range(h)
             if x+y >= a and w-1-x+y >= b
             and w-1-x+h-1-y >= c and x+h-1-y >= d}
    queue = [cells.pop()]
    for x, y in queue:
        for i, j in product((-2, -1, 1, 2), repeat=2):
            if abs(i) != abs(j) and (x+i, y+j) in cells:
                queue.append((x+i, y+j))
                cells.remove((x+i, y+j))
    return not cells


for w in range(1, 10):
    for h in range(1, w+1):
        count = 0
        for a, b, c, d in product(range(h), repeat=4):
            if max(a+b, c+d) >= w or max(a+d, b+c) >= h:
                continue
            good = connected(w, h, a, b, c, d)
            if w >= 6 and h >= 3:
                assert good == (w+h-2-max(a+c, b+d) >= 3)
            count += good
        assert count == boxes(w, h)
print("All small bounding boxes agree.")

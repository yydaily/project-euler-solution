from pathlib import Path


def contains_origin(ax, ay, bx, by, cx, cy):
    ab = ax * by - ay * bx
    bc = bx * cy - by * cx
    ca = cx * ay - cy * ax
    return (ab > 0 and bc > 0 and ca > 0) or (ab < 0 and bc < 0 and ca < 0)


with Path(__file__).with_name("in").open() as data:
    print(sum(contains_origin(*map(int, line.split(","))) for line in data if line.strip()))

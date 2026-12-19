from itertools import chain


def lengths(last):
    s = 290797
    for _ in range(last + 1):
        yield s % 64 + 1
        s = s*s % 50515093


def solitons(runs):
    inf = float('inf')
    stack = [inf]
    for x in chain(runs, [inf]):
        while len(stack) >= 2 and stack[-1] <= x:
            y = stack.pop()
            x += stack.pop() - y
            yield y
        stack.append(x)


if __name__ == "__main__":
    print(sum(y*y for y in solitons(lengths(10_000_000))))

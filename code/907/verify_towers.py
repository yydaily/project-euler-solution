"""Exact finite-state certificate for the recurrence used by the solvers."""
from collections import Counter
from itertools import product


def transitions(state):
    # Directions +1 and -1 mean inverted and upright respectively.
    a, b, x, y, joined = state
    for c in (-1, 1):
        # An edge marked +1 is directed from the older cup to the new one.
        for ac, bc in product((0, -1, 1) if a != c else (0,),
                              (0, b) if b == c else (0,)):
            if joined and ac and bc:
                continue  # This would close a cycle.
            if not joined and not ac:
                continue  # The component containing a would be lost.
            ends = [x, y, 0]
            for i, edge in enumerate((ac, bc)):
                if not edge:
                    continue
                here, there = (1, 2) if edge == 1 else (2, 1)
                if ends[i] & here or ends[2] & there:
                    break
                ends[i] |= here
                ends[2] |= there
            else:
                yield b, c, ends[1], ends[2], bool(bc or (joined and ac))


def counts():
    states = Counter()
    for a, b in product((-1, 1), repeat=2):
        states[a, b, 0, 0, False] += 1
        if a == b:
            x, y = (1, 2) if a == 1 else (2, 1)
            states[a, b, x, y, True] += 1
    while True:
        yield sum(v for state, v in states.items() if state[-1])
        nxt = Counter()
        for state, v in states.items():
            for target in transitions(state):
                nxt[target] += v
        states = nxt


if __name__ == "__main__":
    sequence = counts()
    terms = [next(sequence) for _ in range(128 + 8)]
    print(terms[:8])
    coefficients = [1, -1, 3, -4, 4, -5, 3, -2, 1]
    for i in range(128):
        assert sum(c * terms[i+j] for j, c in enumerate(coefficients)) == 0, i
    assert [terms[n-2] for n in (4, 8, 20)] == [12, 58, 5560]

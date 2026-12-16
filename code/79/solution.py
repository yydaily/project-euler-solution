from pathlib import Path


def shortest_order(triples):
    before = {}
    for a, b, c in triples:
        before.setdefault(a, set())
        before.setdefault(b, set()).add(a)
        before.setdefault(c, set()).add(b)

    order = []
    while before:
        ready = [digit for digit, parents in before.items() if not parents]
        if len(ready) != 1:
            raise ValueError("Expected a unique topological order")
        digit = ready[0]
        order.append(digit)
        del before[digit]
        for parents in before.values():
            parents.discard(digit)
    return "".join(order)


if __name__ == "__main__":
    data = Path(__file__).with_name("keylog.txt").read_text()
    print(shortest_order(data.split()))

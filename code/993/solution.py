def solve(n):
    start, end = 37485, 41653
    x = 0
    line = set()
    events = []
    for step in range(end):
        if step == start:
            before = line.copy()
            origin = floor = x
            offset = len(events)
        if step >= start:
            floor = min(floor, x-1)
        if x in line and x+1 in line:
            line.remove(x+1)
            x -= 1
        elif x in line:
            line.remove(x)
            x += 2
        elif x+1 in line:
            line.remove(x+1)
            line.add(x)
            x += 2
        else:
            events.append((len(line), x))
            assert x-1 not in line
            line.update((x-1, x, x+1))
            x -= 2

    shift, gain = x-origin, len(line)-len(before)
    assert shift > 0 and gain > 0
    assert {i+shift for i in before if i >= floor} == {
        i for i in line if i >= floor+shift}
    for used, pos in events[:offset]:
        if used >= n-2:
            return pos
    period = events[offset:]
    peak = max(used for used, _ in period)
    cycles = max(0, (n-3-peak)//gain+1)
    return next(pos+cycles*shift for used, pos in period
                if used+cycles*gain >= n-2)


if __name__ == "__main__":
    print(solve(1000000000000000000))

def longest_chain(limit):
    successor = [0] * (limit + 1)
    for divisor in range(1, limit // 2 + 1):
        for multiple in range(2 * divisor, limit + 1, divisor):
            successor[multiple] += divisor

    # 0 = unseen, -1 = finished, positive = 1-based position on this path.
    position = [0] * (limit + 1)
    best_length = best_member = 0
    for start in range(1, limit + 1):
        if position[start]:
            continue
        path = []
        value = start
        while 0 < value <= limit and position[value] == 0:
            path.append(value)
            position[value] = len(path)
            value = successor[value]

        if 0 < value <= limit and position[value] > 0:
            cycle = path[position[value] - 1:]
            length, member = len(cycle), min(cycle)
            if length > best_length or (length == best_length and member < best_member):
                best_length, best_member = length, member
        for node in path:
            position[node] = -1
    return best_member


if __name__ == "__main__":
    print(longest_chain(1_000_000))

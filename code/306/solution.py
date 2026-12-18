def winning(limit):
    start = 64
    grundy = [0, 0]
    for n in range(2, 4 * start + 2):
        seen = {grundy[i] ^ grundy[n - 2 - i] for i in range(n // 2)}
        value = 0
        while value in seen:
            value += 1
        grundy.append(value)

    # This finite test implies periodicity for every later split by induction.
    for period in range(1, start + 1):
        if all(grundy[i] == grundy[i + period]
               for i in range(start, 2 * start + period + 2)):
            break
    else:
        raise ValueError("No verified period")
    prefix = sum(g != 0 for g in grundy[1:min(start, limit + 1)])
    cycles, tail = divmod(max(0, limit + 1 - start), period)
    block = [g != 0 for g in grundy[start:start + period]]
    return prefix + cycles * sum(block) + sum(block[:tail])


if __name__ == "__main__":
    print(winning(10**6))

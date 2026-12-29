def minimum_steps(target):
    chain = [1]

    def search(remaining):
        if chain[-1] == target:
            return True
        if remaining == 0:
            return False

        # After the next step the maximum can double at most remaining - 1 times.
        factor = 1 << (remaining - 1)
        lower = max(chain[-1] + 1, (target + factor - 1) // factor)
        seen = set(chain) if remaining == 2 else set()
        for i in range(len(chain) - 1, -1, -1):
            if 2 * chain[i] < lower:
                break
            for j in range(i, -1, -1):
                value = chain[i] + chain[j]
                if value < lower:
                    break
                if value > target or value in seen:
                    continue
                seen.add(value)
                if value == target:
                    return True
                if remaining == 2:
                    # The final sum must use value, or it was already a one-step candidate.
                    if 2 * value == target or (target - value <= chain[-1] and target - value in seen):
                        return True
                    continue
                chain.append(value)
                if search(remaining - 1):
                    return True
                chain.pop()
        return False

    steps = (target - 1).bit_length()
    while not search(steps):
        steps += 1
    return steps


print(sum(minimum_steps(k) for k in range(1, 201)))

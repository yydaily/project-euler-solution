from numba import njit


@njit
def solve(n):
    stack = [0]
    total = value = 0
    for _ in range(1, n):
        value = (value*value+45) % 1_000_000_007
        total += value
        current = value
        while len(stack) >= 2 and stack[-2] <= stack[-1] >= current:
            peak = stack.pop()
            current += stack.pop()-peak
        stack.append(current)

    # The remaining sequence is a valley. Its largest value is always an end.
    left, right = 0, len(stack)-1
    difference, sign = 0, 1
    while left <= right:
        if stack[left] >= stack[right]:
            difference += sign*stack[left]
            left += 1
        else:
            difference += sign*stack[right]
            right -= 1
        sign = -sign
    return (total+difference)//2


if __name__ == "__main__":
    print(solve(10**8))

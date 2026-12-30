def push(stack, current):
    while len(stack) >= 2 and stack[-2] <= stack[-1] >= current:
        peak = stack.pop()
        current += stack.pop()-peak
    stack.append(current)


def solve(n):
    stack = []
    total = value = start = 0
    while start < n:
        # Double the checkpoint until a complete period fits in one block.
        end = min(n, max(1, 2*start))
        checkpoint = value
        block, subtotal = [], 0
        for i in range(start, end):
            subtotal += value
            push(block, value)
            value = (value*value+45) % 1_000_000_007
            if value == checkpoint:
                break
        length = i+1-start
        copies = (n-start)//length if value == checkpoint else 1
        total += copies*subtotal
        for _ in range(copies):
            for x in block:
                push(stack, x)
        start += copies*length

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

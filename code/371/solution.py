def expectation(size=1000):
    # Each ordinary pair can contribute just one distinct number before a win.
    seen = unseen = 0.0
    for k in range(size//2 - 1, -1, -1):
        fresh = size - 2 - 2*k
        change = size - 1 - k
        seen = (size + fresh*seen) / change
        unseen = (size + fresh*unseen + seen) / change
    return unseen


if __name__ == "__main__":
    print(f"{expectation():.8f}")

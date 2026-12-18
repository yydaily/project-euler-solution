def representations(n):
    # For the prefix m, keep f(m) and f(m-1), starting with f(-1) = 0.
    current, previous = 1, 0
    for bit in bin(n)[2:]:
        if bit == "0":
            current += previous
        else:
            previous += current
    return current


if __name__ == "__main__":
    print(representations(10**25))

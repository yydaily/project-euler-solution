def cards(capacity, rooms):
    need = 1  # Last door to the exit.
    for _ in range(rooms):
        trips = (need - 2) // (capacity - 2) if need > 1 else 0
        need += 2 * trips + 1
    return need


if __name__ == "__main__":
    print(sum(cards(c, 30) for c in range(3, 41)))

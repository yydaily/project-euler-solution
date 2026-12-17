def minimum_sum(rows):
    prefix = []
    t = 0
    for width in range(1, rows + 1):
        row = [0]
        for _ in range(width):
            t = (615949 * t + 797807) % (1 << 20)
            row.append(row[-1] + t - (1 << 19))
        prefix.append(row)

    best = prefix[0][1]
    for top in range(rows):
        # Extend every triangle with this top row by one row at a time.
        totals = [0] * (top + 1)
        for bottom in range(top, rows):
            row = prefix[bottom]
            width = bottom - top + 1
            for col in range(top + 1):
                totals[col] += row[col + width] - row[col]
            best = min(best, min(totals))
    return best


print(minimum_sum(1000))

fifth_powers = {str(d): d**5 for d in range(10)}

# Seven digits can contribute at most 7 * 9^5, less than 1,000,000.
limit = 6 * fifth_powers["9"]
total = 0
for n in range(10, limit + 1):
    if sum(fifth_powers[digit] for digit in str(n)) == n:
        total += n

print(total)

from pathlib import Path

with Path(__file__).with_name("in").open() as numbers:
    total = sum(map(int, numbers))

print(str(total)[:10])

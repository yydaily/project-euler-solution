from collections import Counter
from pathlib import Path
from string import ascii_letters, ascii_lowercase, digits


ALLOWED = frozenset((ascii_letters + digits + " ,.()[]?!;:-+*/'\"").encode("ascii"))


def column_sum(counts):
    # Each column uses one key letter. Require a unique match for this text.
    matches = [
        key for key in ascii_lowercase.encode("ascii")
        if all((code ^ key) in ALLOWED for code in counts)
    ]
    if len(matches) != 1:
        raise ValueError("Expected one matching key letter per column")
    key = matches[0]
    return sum((code ^ key) * count for code, count in counts.items())


if __name__ == "__main__":
    text = Path(__file__).with_name("in").read_text(encoding="ascii")
    columns = [Counter() for _ in range(3)]
    for i, token in enumerate(text.replace(",", " ").split()):
        columns[i % 3][int(token)] += 1
    print(sum(column_sum(column) for column in columns))

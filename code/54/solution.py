from collections import Counter
from pathlib import Path


def score(hand):
    counts = Counter("23456789TJQKA".index(card[0]) + 2 for card in hand)
    # Compare groups by size first, then by rank (including the kickers).
    groups = sorted(((count, rank) for rank, count in counts.items()), reverse=True)
    sizes, ranks = zip(*groups)
    flush = len({card[1] for card in hand}) == 1
    if ranks == (14, 5, 4, 3, 2):
        ranks = (5, 4, 3, 2, 1)
    straight = len(ranks) == 5 and ranks[0] - ranks[-1] == 4

    if straight and flush:
        return 8, ranks
    if sizes[0] == 4:
        return 7, ranks
    if sizes == (3, 2):
        return 6, ranks
    if flush:
        return 5, ranks
    if straight:
        return 4, ranks
    if sizes[0] == 3:
        return 3, ranks
    if sizes[:2] == (2, 2):
        return 2, ranks
    if sizes[0] == 2:
        return 1, ranks
    return 0, ranks


if __name__ == "__main__":
    wins = 0
    with Path(__file__).with_name("in").open() as deals:
        for line in deals:
            cards = line.split()
            if score(cards[:5]) > score(cards[5:]):
                wins += 1
    print(wins)

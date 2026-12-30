#include <algorithm>
#include <array>
#include <iostream>
#include <string>

struct Clue {
    std::string guess;
    int matches;
};

const Clue clues[] = {
    {"5616185650518293", 2},
    {"3847439647293047", 1},
    {"5855462940810587", 3},
    {"9742855507068353", 3},
    {"4296849643607543", 3},
    {"3174248439465858", 1},
    {"4513559094146117", 2},
    {"7890971548908067", 3},
    {"8157356344118483", 1},
    {"2615250744386899", 2},
    {"8690095851526254", 3},
    {"6375711915077050", 1},
    {"6913859173121360", 1},
    {"6442889055042768", 2},
    {"2321386104303845", 0},
    {"2326509471271448", 2},
    {"5251583379644322", 2},
    {"1748270476758276", 3},
    {"4895722652190306", 1},
    {"3041631117224635", 3},
    {"1841236454324589", 3},
    {"2659862637316867", 2},
};

using Masks = std::array<int, 16>;

int choose(int n, int k) {
    int result = 1;
    for (int i = 1; i <= k; ++i) result = result * (n - i + 1) / i;
    return result;
}

bool search(Masks& masks, unsigned remaining) {
    if (!remaining) return true;

    // Branch on the clue with the fewest possible sets of matches.
    int best = 1 << 16, chosen = 0, needed = 0;
    std::array<int, 16> positions{};
    int count = 0;
    for (unsigned j = 0; j < std::size(clues); ++j) {
        if (!(remaining & (1u << j))) continue;
        int need = clues[j].matches;
        std::array<int, 16> possible{};
        int size = 0;
        for (int i = 0; i < 16; ++i) {
            int bit = 1 << (clues[j].guess[i] - '0');
            if (masks[i] == bit) --need;
            else if (masks[i] & bit) possible[size++] = i;
        }
        if (need < 0 || need > size) return false;
        int cost = choose(size, need);
        if (cost < best) {
            best = cost;
            chosen = j;
            needed = need;
            positions = possible;
            count = size;
            if (best == 1) break;
        }
    }

    // Permute a binary vector with exactly 'needed' ones.
    std::array<int, 16> match{};
    std::fill(match.begin() + count - needed, match.begin() + count, 1);
    do {
        Masks child = masks;
        for (int k = 0; k < count; ++k) {
            int i = positions[k];
            int bit = 1 << (clues[chosen].guess[i] - '0');
            child[i] = match[k] ? bit : masks[i] ^ bit;
        }
        if (search(child, remaining ^ (1u << chosen))) {
            masks = child;
            return true;
        }
    } while (std::next_permutation(match.begin(), match.begin() + count));
    return false;
}

int main() {
    Masks masks;
    masks.fill(1023);
    if (!search(masks, (1u << std::size(clues)) - 1)) return 1;
    for (int mask : masks) {
        for (int d = 0; d < 10; ++d) {
            if (mask == (1 << d)) std::cout << d;
        }
    }
    std::cout << '\n';
}

#include <iostream>
#include <vector>
#include <unordered_map>

std::unordered_map<long long,long long> memo;

long long visit(int n, int reach, int row, int cols, int left, int right, long long history) {
    // Four bits per column. Only small windows repeat often enough to cache.
    bool cache = reach <= 6 && row >= reach;
    long long key = (history << 4) | row;
    if (cache) {
        auto it = memo.find(key);
        if (it != memo.end()) return it->second;
    }
    int free = ((1 << n)-1) & ~(cols | left | right);
    if (row == n-1) return __builtin_popcount(free);

    // Remove the oldest queen only after checking the current row.
    if (row >= reach) {
        int expired = 1 << (int)((history >> (4*reach-4)) & 15);
        cols ^= expired;
        left ^= expired << reach;
        right ^= expired >> reach;
    }
    long long shifted = (history << 4) & ((1LL << (4*reach))-1);
    long long total = 0;
    while (free != 0) {
        int bit = free & -free;
        free -= bit;
        int col = __builtin_ctz(bit);
        total += visit(n, reach, row+1, cols | bit, (left | bit) << 1,
                       (right | bit) >> 1, shifted | col);
    }
    if (cache) memo[key] = total;
    return total;
}

long long split(int n, int reach, int row, int cols, int left, int right,
                long long history, int upLeft, int upRight, long long reverse) {
    if (row == reach) {
        // Rows on opposite sides of this strip cannot attack each other.
        int top = (n-reach)/2, bottom = n-reach-top;
        long long ways = visit(n, reach, n-top, cols, upLeft, upRight, reverse);
        if (ways == 0) return 0;
        return ways*visit(n, reach, n-bottom, cols, left, right, history);
    }

    int free = ((1 << n)-1) & ~(cols | left | right);
    long long total = 0;
    while (free != 0) {
        int bit = free & -free;
        free -= bit;
        int col = __builtin_ctz(bit);
        total += split(n, reach, row+1, cols | bit, (left | bit) << 1,
                       (right | bit) >> 1, (history << 4) | col,
                       upLeft | (bit << (row+1)), upRight | (bit >> (row+1)),
                       reverse | ((long long)col << (4*row)));
    }
    return total;
}

long long solve(int n) {
    long long total = 1;
    for (int i = 0; i < n; ++i) total *= n; // reach zero
    for (int reach = 1; reach < n; ++reach) {
        memo.clear();
        for (int col = 0; col < (n+1)/2; ++col) {
            int bit = 1 << col, copies = 2*col == n-1 ? 1 : 2;
            if (n-reach >= 2)
                total += copies*split(n, reach, 1, bit, bit << 1, bit >> 1, col,
                                      bit << 1, bit >> 1, col);
            else
                total += copies*visit(n, reach, 1, bit, bit << 1, bit >> 1, col);
        }
    }
    return total;
}

int main() {
    std::cout << solve(14) << '\n';
}

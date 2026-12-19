#include <iostream>
#include <vector>

long long oddCount(long long n) {
    std::vector<long long> counts(16);
    counts[1] = 1;
    while (n > 0) {
        std::vector<long long> next(16);
        for (int mask = 1; mask < 16; ++mask) {
            int value = mask;
            if ((n & 1) != 0)
                for (int j = 1; j <= 4; ++j) value ^= mask << j;
            for (int parity = 0; parity < 2; ++parity) {
                int part = 0;
                for (int j = 0; j < 4; ++j)
                    part |= ((value >> (2*j+parity)) & 1) << j;
                if (part != 0) next[part] += counts[mask];
            }
        }
        counts = next;
        n >>= 1;
    }
    long long total = 0;
    for (int mask = 1; mask < 16; ++mask)
        total += __builtin_popcount(mask)*counts[mask];
    return total;
}

long long solve() {
    long long total = 0, n = 1;
    for (int k = 1; k <= 18; ++k) {
        n *= 10;
        total += oddCount(n);
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}

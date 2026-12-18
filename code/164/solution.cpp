#include <array>
#include <iostream>

int main() {
    using Table = std::array<std::array<long long, 10>, 10>;
    Table counts{};
    for (int first = 1; first <= 9; ++first) counts[0][first] = 1;
    for (int length = 2; length <= 20; ++length) {
        Table next{};
        for (int b = 0; b <= 9; ++b) {
            long long prefix = 0;
            for (int a = 0; a + b <= 9; ++a) {
                // All previous digits up to a are valid for c = 9 - b - a.
                prefix += counts[a][b];
                next[b][9 - b - a] = prefix;
            }
        }
        counts = next;
    }
    long long total = 0;
    for (const auto& row : counts) {
        for (long long value : row) total += value;
    }
    std::cout << total << '\n';
}

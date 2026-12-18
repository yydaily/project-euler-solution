#include <array>
#include <iomanip>
#include <iostream>

int main() {
    // Index by the number of required symbols still missing after the first digit.
    std::array<long long, 4> counts{0, 0, 2, 13};
    long long total = 0;
    for (int length = 2; length <= 16; ++length) {
        std::array<long long, 4> next{};
        for (int m = 0; m <= 3; ++m) {
            next[m] += (16 - m) * counts[m];
            if (m > 0) next[m - 1] += m * counts[m];
        }
        counts = next;
        total += counts[0];
    }
    std::cout << std::uppercase << std::hex << total << '\n';
}

#include <cstdint>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 40'000'000;
    // Index i represents 2*i+1. Store any odd prime divisor of each composite.
    std::vector<std::uint16_t> weight(limit / 2);
    for (int p = 3; p * p < limit; p += 2) {
        if (weight[p / 2] != 0) continue;
        for (int n = p * p; n < limit; n += 2 * p) weight[n / 2] = p;
    }

    long long total = 0;
    for (int n = 3; n < limit; n += 2) {
        int p = weight[n / 2];
        if (p != 0) {
            // Both smaller entries already hold additive weights.
            weight[n / 2] = weight[p / 2] + weight[n / p / 2];
        } else {
            int odd = n - 1, a = 0;
            while (odd % 2 == 0) {
                odd /= 2;
                ++a;
            }
            weight[n / 2] = a + weight[odd / 2];
            if (weight[n / 2] + 2 == 25) total += n;
        }
    }
    std::cout << total << '\n';
}

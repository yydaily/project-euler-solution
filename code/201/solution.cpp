#include <algorithm>
#include <bitset>
#include <iostream>

int main() {
    constexpr int total = 100 * 101 * 201 / 6;
    // Bit s records whether sum s occurs at least once or at least twice.
    static std::bitset<total + 1> seen[51], repeated[51];
    seen[0].set(0);
    for (int i = 1; i <= 100; ++i) {
        int square = i * i;
        for (int k = std::min(i, 50); k > 0; --k) {
            auto added = seen[k - 1] << square;
            repeated[k] |= (repeated[k - 1] << square) | (seen[k] & added);
            seen[k] |= added;
        }
    }

    // Complementary 50-element subsets pair unique sums to total.
    auto unique = seen[50] ^ repeated[50];
    std::cout << unique.count() * 1LL * total / 2 << '\n';
}

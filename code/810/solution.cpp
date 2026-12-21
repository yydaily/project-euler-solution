#include <iostream>
#include <vector>
#include <stdexcept>

int solve(int target) {
    if (target == 1) return 2;
    --target;
    constexpr int degree = 26;
    std::vector<unsigned long long> bits(1 << (degree-6));
    for (int i = 1; i < (1 << degree); ++i) {
        if ((bits[i >> 6] >> (i & 63)) & 1) continue;
        int p = 2*i+1;
        if (--target == 0) return p;
        if (p >= (1 << (degree/2+1))) continue;

        // Odd cofactors follow Gray code. Store the product without bit 0.
        int product = i, size = 1 << (degree-(31-__builtin_clz(p)));
        for (int j = 1; j < size; ++j) {
            product ^= p*(j & -j);
            bits[product >> 6] |= 1ULL << (product & 63);
        }
    }
    throw std::out_of_range("Increase degree");
}

int main() {
    std::cout << solve(5000000) << '\n';
}

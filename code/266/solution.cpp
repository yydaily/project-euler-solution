#include <algorithm>
#include <cstdint>
#include <iostream>
#include <utility>
#include <vector>

using U128 = __uint128_t;
using U64 = std::uint64_t;

// Compute both halves of a 256-bit product without rounding.
std::pair<U128, U128> multiply(U128 a, U128 b) {
    U128 lo = U128(U64(a)) * U64(b);
    U128 x = (a >> 64) * U64(b), y = (b >> 64) * U64(a);
    U128 mid = (lo >> 64) + U64(x) + U64(y);
    U128 hi = (a >> 64) * (b >> 64) + (x >> 64) + (y >> 64) + (mid >> 64);
    return {hi, (mid << 64) | U64(lo)};
}

int main() {
    // Alternating primes keeps both half-products within 128 bits.
    std::vector<U128> halves[2] = {{1}, {1}};
    int side = 0;
    for (int p = 2; p < 190; ++p) {
        bool prime = true;
        for (int q = 2; q * q <= p; ++q)
            if (p % q == 0) prime = false;
        if (!prime) continue;
        auto& v = halves[side];
        side ^= 1;
        auto n = v.size();
        v.resize(2 * n);
        for (std::size_t i = 0; i < n; ++i) v[n + i] = v[i] * p;
    }
    auto& left = halves[0];
    auto& right = halves[1];
    auto product = multiply(left.back(), right.back());
    U128 bound = 0;
    for (int i = 127; i >= 0; --i) {
        U128 trial = bound | (U128(1) << i);
        if (multiply(trial, trial) <= product) bound = trial;
    }
    std::sort(left.begin(), left.end());
    std::sort(right.begin(), right.end());
    std::size_t j = right.size() - 1;
    U128 best = 1;
    for (U128 x : left) {
        if (x > bound) break;
        U128 cap = bound / x;
        while (right[j] > cap) --j;
        best = std::max(best, x * right[j]);
    }
    std::cout << U64(best % 10000000000000000ULL) << '\n';
}

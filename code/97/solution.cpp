#include <iomanip>
#include <iostream>

int main() {
    // Factor out 2^10 so products modulo 5^10 fit in 64 bits.
    constexpr long long factor = 1 << 10;
    constexpr long long mod = 10'000'000'000LL / factor;
    long long result = 28433, base = 2;
    for (int e = 7830457 - 10; e > 0; e >>= 1) {
        if (e & 1)
            result = result * base % mod;
        base = base * base % mod;
    }
    std::cout << std::setfill('0') << std::setw(10) << factor * result + 1 << '\n';
}

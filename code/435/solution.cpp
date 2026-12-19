#include <cstdint>
#include <iostream>
#include <utility>

using U = std::uint64_t;
constexpr U mod = 1307674368000ULL;

U mul(U a, U b, U m) {
    return static_cast<__uint128_t>(a) * b % m;
}

std::pair<U, U> fib(U n, U m) {
    if (!n) return {0, 1};
    auto [a, b] = fib(n / 2, m);
    U c = mul(a, 2 * b + m - a, m);
    U d = (mul(a, a, m) + mul(b, b, m)) % m;
    if (n % 2) return {d, (c + d) % m};
    return {c, d};
}

U polynomial(U n, U x) {
    U divisor = x * x + x - 1;
    U m = divisor * mod;  // Keep the residue divisible by divisor.
    auto [a, b] = fib(n, m);
    U power = 1;
    for (U e = n + 1, base = x; e; e >>= 1) {
        if (e & 1) power = mul(power, base, m);
        base = mul(base, base, m);
    }
    U numerator = (mul(power, a * x + b, m) + m - x) % m;
    return numerator / divisor;
}

int main() {
    U sum = 0;
    for (U x = 1; x <= 100; x++) sum += polynomial(1000000000000000ULL, x);
    std::cout << sum % mod << '\n';
}

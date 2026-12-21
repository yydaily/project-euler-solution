#include <iostream>

using Int = long long;
constexpr Int mod = 1000000007;

Int solve(Int p, Int q, Int r) {
    if (r < 2) return 0;
    Int n = p + q, left = r - 2;
    Int term = 1, den = 1, sum = 0;
    for (Int i = 1; i <= n; ++i) {
        term = term * (left + i) % mod;
        den = den * i % mod;
    }
    for (Int k = 1; k <= p && k <= q; ++k) {
        sum = (sum + 2 * term) % mod;
        if (left < 2) break;
        Int top = n + left;
        Int scale = k * top % mod * (top - 1) % mod;
        den = den * scale % mod;
        term = term * left % mod * (left - 1) % mod;
        sum = (sum * scale + term * (n - 2*k)) % mod;
        if (left < 4) break;
        scale = k * (top - 2) % mod * (top - 3) % mod;
        den = den * scale % mod;
        sum = sum * scale % mod;
        term = term * (p - k) % mod * (q - k) % mod;
        term = term * (left - 2) % mod * (left - 3) % mod;
        left -= 4;
    }
    for (Int e = mod - 2; e > 0; e /= 2) {
        if (e % 2 == 1) sum = sum * den % mod;
        den = den * den % mod;
    }
    return sum;
}

int main() {
    std::cout << solve(1000000, 10000000, 100000000) << '\n';
}

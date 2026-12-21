#include <iostream>
#include <stdexcept>
using Int = long long;
constexpr Int mod = 1234567891;

Int inverse(Int a) {
    Int b = mod, x = 1, y = 0;
    while (b != 0) {
        Int q = a / b, r = a % b, z = x - q*y;
        a = b;
        b = r;
        x = y;
        y = z;
    }
    if (a != 1) throw std::logic_error("noninvertible scale");
    return (x + mod) % mod;
}

Int solve(Int n) {
    Int term = 1, den = 1, sum = 0;
    for (Int m = 1; 2*m <= n; ++m) {
        Int u = m + 1;
        Int scale = u*u % mod;
        Int weight = 2*m < n ? (u + 4*m)*u % mod : scale;
        sum = (sum*scale + term*weight) % mod;
        den = den*scale % mod;
        term = 4 * term * (2*m+1) % mod * (2*m+1) % mod;
    }
    return 2 * sum % mod * inverse(den) % mod;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

#include <iostream>
#include <vector>

long long inverse(long long x, long long m) {
    long long a = m, b = x, u = 0, v = 1;
    while (b != 0) {
        long long q = a / b, r = a % b, w = u - q * v;
        a = b;
        b = r;
        u = v;
        v = w;
    }
    return (u % m + m) % m;
}

long long solve(int p) {
    const long long mod = 1000000007;
    long long a = 1, b = 1, c = 1;
    for (int j = 0; j < p; ++j) {
        a *= 17;
        b *= 19;
        c *= 23;
    }
    long long step = b * inverse(c, a) % a, offset = a + b + c;
    long long k = 0, best = 0, twice = 0;
    for (long long i = 0; i < a; ++i) {
        // Either use only c or extend the previous minimum by b.
        if (c * k < best) best = c * k;
        long long first = offset + best;
        long long count = first / a, residue = first % a;
        twice = (twice + count * ((first - a + residue) % mod)) % mod;
        k = (k + step) % a;
        best += b;
    }
    return twice * ((mod + 1) / 2) % mod;
}

int main() {
    std::cout << solve(6) << '\n';
}

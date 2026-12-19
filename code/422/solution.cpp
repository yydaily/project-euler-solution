#include <array>
#include <iostream>

long long power(long long a, long long e, long long mod) {
    long long r = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) r = r * a % mod;
        a = a * a % mod;
    }
    return r;
}

// Return (F_k, F_{k+1}) modulo m.
std::array<long long, 2> fib(long long k, long long m) {
    if (k == 0) return {0, 1};
    std::array<long long, 2> pair = fib(k / 2, m);
    long long a = pair[0], b = pair[1];
    long long c = a * (2 * b - a + m) % m;
    long long d = (a * a + b * b) % m;
    if (k % 2 == 0) return {c, d};
    return {d, (c + d) % m};
}

int main() {
    long long mod = 1000000007, n = 1;
    for (int i = 0; i < 14; i++) n *= 11;
    std::array<long long, 2> f = fib(n - 2, mod - 1);
    long long a = power(3, f[1], mod);
    long long b = power(2, 2 * f[0] + f[1], mod);
    long long aa = a * a % mod, bb = b * b % mod, ab = a * b % mod;
    long long x = (4 * aa + 3 * bb + ab) % mod * power(12, mod - 2, mod) % mod;
    long long y = 4 * bb - 3 * aa + ab;
    std::cout << ((x + y + 3 * mod) % mod) << '\n';
}

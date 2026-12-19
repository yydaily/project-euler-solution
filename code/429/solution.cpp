#include <iostream>
#include <vector>

long long power(long long a, long long e, long long mod) {
    long long r = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) r = r * a % mod;
        a = a * a % mod;
    }
    return r;
}

int main() {
    int limit = 100000000;
    long long mod = 1000000009, result = 1;
    std::vector<bool> composite(limit + 1);
    for (int i = 2; i * i <= limit; i++)
        if (!composite[i])
            for (int j = i * i; j <= limit; j += i) composite[j] = true;
    for (int p = 2; p <= limit; p++) {
        if (composite[p]) continue;
        long long square = (long long) p * p % mod;
        if (p <= limit / 2) {
            int exponent = 0;
            for (int q = limit / p; q > 0; q /= p) exponent += q;
            square = power(square, exponent, mod);
        }
        result = result * (1 + square) % mod;
    }
    std::cout << (result) << '\n';
}

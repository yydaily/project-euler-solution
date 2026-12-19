#include <iostream>
#include <vector>

long long solve(int limit) {
    const int mod = 1000000007;
    // Low bits count distinct primes. Bit 4 flags a squared divisor.
    std::vector<unsigned char> flags(limit+1);
    for (int p = 2; p <= limit; ++p) {
        if (flags[p] != 0) continue;
        for (int i = p; i <= limit; i += p) ++flags[i];
        if (p <= limit/p)
            for (int i = p*p; i <= limit; i += p*p) flags[i] |= 16;
    }

    long long n = (long long)limit*limit;
    std::vector<long long> c(16);
    for (long long d = 1; d <= limit; ++d) {
        int k = flags[(int)d];
        if (k < 16) c[k] += n/(d*d);
    }
    for (int j = 15; j > 0; --j) {
        int choose = 1;
        for (int i = j-1; i >= 0; --i) {
            choose = choose*(i+1)/(j-i);
            c[i] -= choose*c[j];
        }
    }
    long long product = 1;
    for (long long v : c)
        if (v > 0) product = product*(v%mod)%mod;
    return product;
}

int main() {
    std::cout << solve(100000000) << '\n';
}

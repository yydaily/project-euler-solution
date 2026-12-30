#include <iostream>
#include <vector>

long long solve(int n) {
    if (n == 1) return 1;
    const long long mod = 1000000007;
    // At step i, lag = (i-1)*R[i-2] and negCat = -U[i-1] modulo mod.
    long long lag = 1, cur = 3, negCat = mod-1, fact = 1;
    for (long long i = 2; i < n; ++i) {
        long long next = (i*(4*cur+lag)+(18*i-24)*negCat)%mod;
        lag = i*cur%mod;
        cur = next;
        negCat = (4*i-6)*negCat%mod;
        fact = fact*i%mod;
    }
    // Unscale by (n-1)! with a single modular inverse.
    for (long long e = mod - 2; e > 0; e >>= 1) {
        if ((e & 1) != 0) cur = cur * fact % mod;
        fact = fact * fact % mod;
    }
    return cur;
}

int main() {
    std::cout << solve(100000000) << '\n';
}

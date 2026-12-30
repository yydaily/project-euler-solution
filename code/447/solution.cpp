#include <cmath>
#include <iostream>
#include <vector>

long long triangle(long long x) {
    x %= 1000000007;
    return x * (x + 1) / 2 % 1000000007;
}

long long divisorSum(long long x) {
    long long mod = 1000000007;
    long long root = (long long) std::sqrt(x);
    long long total = -root * triangle(root);
    for (long long i = 1; i <= root; i++) {
        long long q = x / i;
        total += i * q % mod + triangle(q);
    }
    return (total % mod + mod) % mod;
}

int main() {
    long long n = 100000000000000L;
    int bound = (int) std::sqrt(n), cutoff = 1000000, mod = 1000000007;
    std::vector<signed char> mu(bound + 1, 1);
    std::vector<bool> composite(bound + 1);
    for (int p = 2; p <= bound; p++) {
        if (composite[p]) continue;
        for (int j = p; j <= bound; j += p) mu[j] *= -1;
        if (p > bound / p) continue;
        for (int j = p * p; j <= bound; j += p) composite[j] = true;
        for (int j = p * p; j <= bound; j += p * p) mu[j] = 0;
    }

    std::vector<int> small(cutoff + 1);
    for (int i = 1; i <= cutoff; i++)
        for (int j = i; j <= cutoff; j += i) small[j] += i;
    for (int i = 1; i <= cutoff; i++) small[i] = (small[i] + small[i - 1]) % mod;

    long long total = -triangle(n);
    for (long long d = 1; d <= bound; d++) {
        if (mu[(int) d] == 0) continue;
        long long x = n / (d * d);
        long long t = x <= cutoff ? small[(int) x] : divisorSum(x);
        total += mu[(int) d] * d * t % mod;
    }
    std::cout << ((total % mod + mod) % mod) << '\n';
}

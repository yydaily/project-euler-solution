#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

Int solve(int n) {
    if (n == 1) return 1;
    std::vector<int> inv(n+1, 1), phi(n/2+1);
    for (int i = 1; i <= n/2; ++i) phi[i] = i;
    Int fact = 1, factSum = 0, swaps = 0;
    for (int i = 2; i <= n; ++i) {
        inv[i] = (int)(mod - mod/i * inv[(int)(mod%i)] % mod);
        if (i <= n/2 && phi[i] == i)
            for (int j = i; j <= n/2; j += i) phi[j] -= phi[j]/i;
        if (i % 2 == 0) swaps += inv[i];
        fact = fact*i % mod;
        if (i < n) factSum += fact;
    }
    swaps %= mod;

    Int harmonic = 0, pairs = 0, both = 0;
    int i = 0;
    for (int d = n/2; d >= 1; --d) {
        int limit = n/d;
        while (i < limit) {
            ++i;
            pairs = (pairs + 2*harmonic*inv[i]) % mod;
            harmonic = (harmonic + inv[i]) % mod;
        }
        Int term = (Int)phi[d]*inv[d] % mod * inv[d] % mod;
        both = (both + term*pairs) % mod;
    }
    both = (both + n - harmonic + mod) % mod;
    Int scale = (Int)inv[n]*inv[n-1] % mod * ((mod+1)/2) % mod;
    Int a = ((Int)n*(n-1) - both + swaps + mod) % mod * scale % mod;
    Int b = ((n - n*harmonic + both - swaps) % mod + mod) % mod;
    b = n > 2 ? b * scale % mod * inv[n-2] % mod : 0;
    Int coeff = (((n-2)*fact - factSum) % mod + mod) % mod;
    Int rank = (1 + (fact-1)*a + coeff*b) % mod;
    return fact*fact % mod * rank % mod;
}

int main() {
    std::cout << solve(1000000) << '\n';
}

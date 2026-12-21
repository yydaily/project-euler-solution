#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

Int solve(int n) {
    std::vector<Int> inv(n+1, 1), pairs(n+1), phi(n+1);
    for (int i = 1; i <= n; ++i) phi[i] = i;
    Int harmonic = 0, swaps = 0;
    for (int i = 1; i <= n; ++i) {
        if (i > 1) inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
        if (i > 1 && phi[i] == i)
            for (int j = i; j <= n; j += i) phi[j] -= phi[j]/i;
        pairs[i] = (pairs[i-1] + 2*harmonic*inv[i]) % mod;
        harmonic = (harmonic + inv[i]) % mod;
        if (i % 2 == 0) swaps += inv[i];
    }
    swaps %= mod;
    Int both = (n - harmonic + mod) % mod;
    for (int d = 1; d <= n; ++d) {
        Int term = phi[d]*inv[d] % mod * inv[d] % mod;
        both = (both + term*pairs[n/d]) % mod;
    }
    Int scale = inv[n]*inv[n-1] % mod * ((mod+1)/2) % mod;
    Int a = ((Int)n*(n-1) - both + swaps + mod) % mod * scale % mod;
    Int b = ((n - n*harmonic + both - swaps) % mod + mod) % mod;
    b = b * scale % mod * inv[n-2] % mod;
    Int rank = 1, fact = 1;
    for (int r = 1; r < n; ++r) {
        fact = fact*r % mod;
        rank = (rank + fact*r % mod * ((a + (r-1)*b) % mod)) % mod;
    }
    fact = fact*n % mod;
    return fact*fact % mod * rank % mod;
}

int main() {
    std::cout << solve(1000000) << '\n';
}

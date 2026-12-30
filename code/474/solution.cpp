#include <iostream>
#include <vector>

long long solve(int n, int digits) {
    long long mod = 10000000000000061L;
    int m = 10, twos = 0;
    while (m <= digits) m *= 10;
    while (m%2 == 0 && digits%2 == 0) {
        m /= 2;
        digits /= 2;
        twos++;
    }
    std::vector<int> units(m);
    int size = 0;
    for (int i = 1; i < m; i++)
        if (i%5 != 0 && (m%2 != 0 || i%2 != 0)) units[size++] = i;
    std::vector<long long> dp(m);
    std::vector<long long> a(m);
    std::vector<long long> b(m);
    dp[digits] = 1;
    std::vector<bool> composite(n+1);
    int bound = 1;  // Each entry is below bound * mod.
    for (int p = 2; p <= n; p++) {
        if (composite[p]) continue;
        if (p <= n/p)
            for (int k = p*p; k <= n; k += p) composite[k] = true;
        if (p == 5) continue;
        int terms = 1;
        for (int q = n/p; q > 0; q /= p) terms += q;
        if (p == 2) {
            terms -= twos;
            if (terms <= 0) return 0;
            if (m%2 == 0) continue;
        }

        if (bound * terms > 900) {
            for (int j = 0; j < size; j++) dp[units[j]] %= mod;
            bound = 1;
        }
        if (terms <= 900) bound *= terms;
        int shift = p%m, bit = 1;
        while (2*bit <= terms) bit *= 2;
        auto* row = &dp;
        for (bit /= 2; bit > 0; bit /= 2) {
            // Double the range of exponents, then possibly append one term.
            auto* out = row == &a ? &b : &a;
            int square = shift*shift%m;
            bool extra = (terms & bit) != 0;
            for (int j = 0; j < size; j++) {
                int i = units[j];
                long long v = (*row)[i]+(*row)[i*shift%m];
                if (extra) v += dp[i*square%m];
                (*out)[i] = terms > 900 ? v%mod : v;
            }
            shift = extra ? square*(p%m)%m : square;
            row = out;
        }
        dp.swap(*row);
    }
    return dp[1] % mod;
}

int main() {
    std::cout << solve(1000000, 65432) << '\n';
}

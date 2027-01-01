#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 999676999;

Int solve(int n) {
    std::vector<int> spf(n+1);
    for (int p = 2; p*p <= n; ++p)
        if (!spf[p])
            for (int j = p*p; j <= n; j += p)
                if (!spf[j]) spf[j] = p;

    std::vector<Int> d(n+1), prefix(n, 1);
    Int total = 0;
    for (int k = 1; k <= n; ++k) {
        int p = spf[k];
        d[k] = p == 0 ? 1 : k/p + p*d[k/p];
        // Remove one largest part k. Only prefix sums through n-k are needed.
        for (int j = k; j <= n-k; ++j)
            prefix[j] = (prefix[j] + d[k]*prefix[j-k])%mod;
        total += d[k]*prefix[n-k]%mod;
    }
    return total%mod;
}

int main() {
    std::cout << solve(50000) << '\n';
}

#include <iostream>
#include <vector>
using I = long long;
const I MOD = 999999001;

I solve(int n, int m) {
    std::vector<I> sums(m), next(m, 0), temp(m, 0);
    sums[0] = 1;
    for (int p = 2; p <= n; ++p) {
        bool prime = true;
        for (int j = 2; j*j <= p; ++j)
            if (p % j == 0) prime = false;
        if (!prime) continue;

        int length = 1;
        for (int q = p; q <= n; q *= p) {
            for (int j = q; j <= n; j += q)
                length += (n-j+1)*(n-j+2)/2;
        }

        int bit = 1;
        while (bit <= length/2) bit *= 2;
        int shift = 0;
        I weight = 1;
        for (int i = 0; i < m; ++i) next[i] = 0;
        for (; bit > 0; bit /= 2) {
            for (int i = 0; i < m; ++i)
                temp[i] = (next[i] + weight * next[(i+m-shift)%m]) % MOD;
            next.swap(temp);
            shift = 2*shift % m;
            weight = weight * weight % MOD;
            if ((length & bit) != 0) {
                for (int i = 0; i < m; ++i)
                    next[i] = (next[i] + weight * sums[(i+m-shift)%m]) % MOD;
                shift = (shift+1) % m;
                weight = weight * p % MOD;
            }
        }
        sums.swap(next);
    }
    return sums[0];
}

int main() {
    std::cout << solve(1000, 1000) << '\n';
}

#include <algorithm>
#include <iostream>
#include <vector>

const int MOD = 1000000007;

long long power(long long a, int e) {
    long long result = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) result = result*a%MOD;
        a = a*a%MOD;
    }
    return result;
}

long long solve(int limit) {
    std::vector<bool> composite(limit+1);
    std::vector<long long> sums(limit+1, 1);

    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        for (int j = p*p; j <= limit; j += p) composite[j] = true;
        long long inv = power(p, MOD-2), scale = power(p-1, MOD-2);
        long long value = p*scale%MOD, decay = 1;
        long long jump = power(p, p-1), step = jump*p%MOD;
        for (int m = p; m <= limit; m += p) {
            for (int x = m; x%p == 0; x /= p) {
                value = value*jump%MOD;
                decay = decay*inv%MOD;
            }
            // No other multiple of p occurs before m+p.
            int end = std::min(m+p, limit+1);
            for (int n = m; n < end; ++n) {
                sums[n] = sums[n]*(value+MOD-scale)%MOD;
                value = value*decay%MOD;
            }
            jump = jump*step%MOD;
        }
    }
    long long total = 0;
    for (int n = 1; n <= limit; ++n) total += sums[n];
    return total%MOD;
}

int main() {
    std::cout << solve(20000) << '\n';
}

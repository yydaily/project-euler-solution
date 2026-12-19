#include <iostream>
#include <vector>

constexpr long long MOD = 214358881; // 11^8
constexpr long long PERIOD = 194871710; // phi(11^8)

long long power(long long exponent) {
    long long result = 1, base = 2;
    while (exponent > 0) {
        if ((exponent & 1) != 0) result = result*base%MOD;
        base = base*base%MOD;
        exponent /= 2;
    }
    return result;
}

long long solve(int n) {
    std::vector<int> phi(n+1);
    std::vector<signed char> mu(n+1);
    for (int i = 1; i <= n; i++) {
        phi[i] = i;
        mu[i] = 1;
    }
    for (int p = 2; p <= n; p++) {
        if (phi[p] != p) continue;
        for (int j = p; j <= n; j += p) {
            phi[j] -= phi[j]/p;
            mu[j] *= -1;
        }
        if (p <= n/p)
            for (int j = p*p; j <= n; j += p*p) mu[j] = 0;
    }

    long long half = 0, bad = 0;
    for (int q = 1; q <= n; q++) {
        // Every primitive direction of span q has the same multiplicity.
        long long size = 0;
        int limit = n/q;
        for (int d = 1; d <= limit; d++) {
            if (mu[d] == 0) continue;
            long long t = limit/d;
            size += mu[d]*((n/d+1)*t-q*t*(t+1)/2);
        }
        half = (half+3*phi[q]*(size%PERIOD))%PERIOD;
        bad = (bad+6*phi[q]*(1-power(PERIOD-size%PERIOD)))%MOD;
    }
    long long choices = power(half);
    return ((2*choices*choices-1-bad*choices)%MOD+MOD)%MOD;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

#include <iostream>
#include <vector>

const int MOD = 135707531;

long long power(long long x, int exponent) {
    long long value = 1;
    while (exponent > 0) {
        if ((exponent&1) != 0) value = value*x%MOD;
        x = x*x%MOD;
        exponent >>= 1;
    }
    return value;
}

long long solve(int n) {
    // Floors without incoming edges, then isolated proper cycles.
    long long total = (long long)n*(n-1)%MOD*power(n-2, n-1)%MOD;
    std::vector<int> inv(n);
    inv[1] = 1;
    long long falling = n;
    for (int k = 2; k <= n-2; ++k) {
        inv[k] = MOD-(int)((long long)(MOD/k)*inv[MOD%k]%MOD);
        falling = falling*(n-k+1)%MOD;
        long long cycles = falling*inv[k]%MOD;
        total += cycles*power(n-k-1, n-k)%MOD;
    }
    return total%MOD;
}

int main() {
    std::cout << solve(12344321) << '\n';
}

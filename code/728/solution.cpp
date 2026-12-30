#include <iostream>
#include <vector>

long long solve(int n) {
    const long long mod = 1000000007;
    std::vector<int> phi(n + 1);
    for (int i = 1; i <= n; ++i) phi[i] = i;
    for (int p = 2; p <= n; ++p) {
        if (phi[p] != p) continue;
        for (int j = p; j <= n; j += p) phi[j] -= phi[j] / p;
    }

    long long total = 2 * n, base = 1;  // k = n
    for (int m = 2; m <= n; ++m) {
        base = 2 * base % mod;
        long long weight = m % 2 == 0 ? 2 * phi[m] : 3 * phi[m] / 2;
        long long power = base, block = base, subtotal = 0;
        for (int len = n/m; len > 1; len >>= 1) {
            if ((len & 1) != 0) subtotal = (block + power*subtotal) % mod;
            block = block*(1+power) % mod;
            power = power*power % mod;
        }
        subtotal = (block + power*subtotal) % mod;
        total = (total + weight * subtotal) % mod;
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

#include <iostream>
#include <vector>
#include <iomanip>

long long solve(int n) {
    if (n % 2 != 0) return 0;
    const long long mod = 1000000007;
    int m = n/2;
    if (m == 0) return 1;
    std::vector<long long> f(m+1);
    f[1] = 1;
    long long previous = 0;
    for (int k = 1; k < m; ++k) {
        long long half = 0;
        for (int j = 1; j < (k+1)/2; ++j) {
            half += f[j]*f[k-j];
            if (j % 8 == 0) half %= mod;
        }
        long long square = 2*(half % mod);
        if (k % 2 == 0) square += f[k/2]*f[k/2];
        f[k+1] = ((2*k+3)*f[k] + square + mod - previous) % mod;
        previous = (f[k] + square) % mod;
    }
    return f[m];
}

int main() {
    std::cout << solve(50000) << '\n';
}

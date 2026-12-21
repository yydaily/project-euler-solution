#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1001961001;

Int solve(int n) {
    std::vector<int> phi(n+1);
    for (int i = 1; i <= n; ++i) phi[i] = i;
    for (int p = 2; p <= n; ++p) {
        if (phi[p] != p) continue;
        for (int i = p; i <= n; i += p) phi[i] -= phi[i] / p;
    }
    Int sum = 0, powers = 0, m = 0;
    for (int d = n; d >= 1; --d) {
        if (d % 4 == 2) continue;
        while (m < n / d) {
            ++m;
            Int square = m * m % mod;
            Int cube = square * m % mod;
            powers = (powers + cube * cube % mod * m) % mod;
        }
        Int factor = (Int)phi[d] * d % mod * d % mod * d % mod;
        if (d % 4 == 0) factor = factor * 16 % mod;
        sum = (sum + factor * powers) % mod;
    }
    return sum;
}

int main() {
    std::cout << solve(12345678) << '\n';
}

#include <iostream>
#include <vector>

using Poly = std::vector<long long>;
const long long MOD = 1000000000;

// Extract powers of the requested parity from f(x)*g(-x).
Poly parityProduct(const Poly &f, const Poly &g, int bit) {
    Poly out(f.size());
    for (int i = 0; i < (int)f.size(); ++i) {
        for (int j = bit ^ (i & 1); j < (int)g.size(); j += 2) {
            long long term = f[i]*g[j];
            out[(i+j)/2] += (j & 1) ? -term : term;
        }
    }
    for (auto &x : out) x %= MOD;
    return out;
}

int solve(int n) {
    // Generating function for the states reachable from (1, 0, 0, 0).
    Poly p = {1, 0, -2, -2, -1, 3, 0, 2};
    Poly q = {1, -2, -2, 1, 3, 5, -4, 2, -4};
    for (--n; n > 0; n /= 2) {
        p = parityProduct(p, q, n & 1);
        q = parityProduct(q, q, 0);
    }
    return (p[0] + MOD) % MOD;
}

int main() {
    std::cout << solve(100000) << '\n';
}

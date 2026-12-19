#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;
constexpr i64 MOD = 100000007;

i64 power(i64 x, int e) {
    i64 r = 1;
    for (; e > 0; e /= 2) {
        if (e % 2) r = r * x % MOD;
        x = x * x % MOD;
    }
    return r;
}

i64 solve(int n) {
    int m = (n + 1) / 2;
    vector<i64> fact(m + 1, 1), inv(m + 1);
    for (int i = 1; i <= m; ++i) fact[i] = fact[i-1] * i % MOD;
    inv[m] = power(fact[m], MOD - 2);
    for (int i = m; i > 0; --i) inv[i-1] = inv[i] * i % MOD;

    i64 total = 0;
    for (int edges = 0; edges <= 2; ++edges) {
        // d double gaps, a occupied seats after phase one: n = 2a - 1 + d + edges.
        int start = (n + 4 - edges) / 3;
        i64 choices = power(2, n + 1 - edges - 2 * start);
        for (int a = start; 2 * a <= n + 1 - edges; ++a) {
            int d = n + 1 - edges - 2 * a;
            i64 layouts = fact[a-1] * inv[d] % MOD * inv[a-1-d] % MOD;
            i64 orders = fact[a] * fact[d+edges] % MOD * fact[a-1] % MOD;
            total += (edges == 1 ? 2 : 1) * layouts * orders % MOD * choices % MOD;
            choices = choices * ((MOD + 1) / 4) % MOD;  // d decreases by two.
        }
    }
    return total % MOD;
}

int main() {
    cout << solve(1000000) << '\n';
}

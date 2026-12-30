#include <iostream>
#include <cmath>

using namespace std;
using i64 = long long;

const i64 MOD = 100000000;

i64 solve(i64 n) {
    // Handle k <= root directly and count the remaining quotients by layers.
    i64 root = (i64) sqrt((double) n);
    i64 total = 0, q = n;
    for (i64 k = 1; k <= root; ++k) {
        i64 following = n / (k + 1);
        total += (q % MOD) * ((following + 1) % MOD) + 2 * k * (q - root);
        total %= MOD;
        q = following;
    }
    total = (total - q * (q + 1) / 2 % MOD + MOD) % MOD;

    // Count ordered triples with product <= n by inclusion-exclusion.
    i64 c = 1;
    while ((c + 1) * (c + 1) * (c + 1) <= n) ++c;
    i64 triples = c * c * c;
    for (i64 i = 1; i <= c; ++i) {
        i64 x = n / i, r = (i64) sqrt((double) x);
        // Symmetry pairs (i,j) and (j,i) in the c by c square.
        i64 pairs = x / i;
        for (i64 j = i + 1; j <= r; ++j) pairs += 2 * (x / j);
        triples += 3 * (pairs - r * r);
    }
    return (total - triples % MOD + MOD) % MOD;
}

int main() {
    cout << solve(1000000000000LL) << '\n';
}

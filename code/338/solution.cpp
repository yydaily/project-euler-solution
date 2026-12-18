#include <iostream>
#include <cmath>

using namespace std;
using i64 = long long;

const i64 MOD = 100000000;

i64 solve(i64 n) {
    // Adjacent quotient products and the ordinary divisor summatory function.
    i64 total = 0;
    for (i64 k = 1, end; k <= n; k = end + 1) {
        i64 q = n / k;
        end = n / q;
        i64 count = (end - k) * q + n / (end + 1) + end - k + 1;
        total = (total + (q % MOD) * (count % MOD)) % MOD;
    }

    // Count ordered triples with product <= n by inclusion-exclusion.
    i64 c = 1;
    while ((c + 1) * (c + 1) * (c + 1) <= n) ++c;
    i64 triples = c * c * c;
    for (i64 i = 1; i <= c; ++i) {
        i64 x = n / i, r = (i64) sqrt((double) x);
        i64 pairs = 0;
        for (i64 j = 1; j <= c; ++j) pairs += x / j;
        for (i64 j = c + 1; j <= r; ++j) pairs += 2 * (x / j);
        triples += 3 * (pairs - r * r);
    }
    return (total - triples % MOD + MOD) % MOD;
}

int main() {
    cout << solve(1000000000000LL) << '\n';
}

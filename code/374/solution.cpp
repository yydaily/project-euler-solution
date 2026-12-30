#include <cmath>
#include <iostream>
using namespace std;
using i64 = long long;
constexpr i64 MOD = 982451653;

i64 solve(i64 n) {
    // k is the first block not completely covered, possibly starting at n+1.
    i64 k = ((i64) sqrt(8 * n + 17) - 3) / 2;
    i64 start = k * (k + 3) / 2;
    i64 cut = k + 2 - (n - start);
    i64 fact = 1, omitted = 0, partial = 0, twice = 2;
    for (i64 j = 2; j <= k + 2; ++j) {
        // Both sums use (j-1)! when the newly added factor is omitted.
        omitted = (j * omitted + fact) % MOD;
        if (j >= cut) partial = (j * partial + fact) % MOD;
        i64 updated = fact * j % MOD;
        if (j < k + 2) {
            // Twice the exceptional product is (j-1)! + j!.
            twice = (twice + (j - 2) * (2 * omitted + fact + updated)) % MOD;
        }
        fact = updated;
    }
    return (twice * ((MOD + 1) / 2) + k * partial) % MOD;
}

int main() {
    cout << solve(100000000000000LL) << '\n';
}

#include <iostream>
using namespace std;
using i64 = long long;
constexpr i64 MOD = 982451653;

i64 solve(i64 n) {
    // Block k starts at 2 + ... + (k+1). fact = (k+1)!.
    i64 total = 1, k = 1, start = 2, fact = 2, omitted = 1;
    while (start + k + 1 <= n) {
        omitted = ((k+2)*omitted + fact) % MOD;
        i64 special = fact * ((MOD+1)/2) % MOD * (k+3) % MOD;
        total = (total + k*(omitted + special)) % MOD;
        fact = fact * (k+2) % MOD;
        start += k + 2;
        ++k;
    }
    if (start <= n) {
        // Sum products omitting one j in [cut, k+2] without any division.
        i64 cut = k + 2 - (n - start);
        i64 product = 1, partial = 0;
        for (i64 j = 2; j <= k+2; ++j) {
            partial = (partial*j + (j >= cut ? product : 0)) % MOD;
            product = product*j % MOD;
        }
        total = (total + k*partial) % MOD;
    }
    return total;
}

int main() {
    cout << solve(100000000000000LL) << '\n';
}

#include <iostream>

using namespace std;
using i64 = long long;

const i64 MOD = 100000000;

i64 guest(i64 f, i64 r) {
    i64 a = f / 2;
    i64 first = f == 1 ? 1 : 2 * (a % MOD) * ((f - a) % MOD) % MOD;
    i64 root = f == 1 ? 2 : (2 * a + 1) % MOD;
    i64 pairs = ((r - 1) / 2) % MOD;
    i64 odd = (first + pairs * (2 * root + 2 * pairs - 1)) % MOD;
    if (r % 2 == 1) return odd;
    i64 next = (root + 2 * pairs) % MOD;
    return (next * next + MOD - odd) % MOD;
}

i64 solve() {
    const i64 target = 71328803586048LL;
    i64 total = 0;
    for (i64 two = 1; two <= (1LL << 27); two *= 2) {
        i64 f = two;
        for (int b = 0; b <= 12; ++b) {
            total += guest(f, target / f);
            f *= 3;
        }
    }
    return total % MOD;
}

int main() {
    cout << solve() << '\n';
}

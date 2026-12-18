#include <iostream>

using namespace std;
using i64 = long long;

const i64 MOD = 1475789056;  // 14^8

i64 phi(i64 n) {
    i64 result = n;
    for (int p : {2, 3, 7})
        if (n % p == 0)
            result -= result / p;
    return result;
}

i64 tower(int height, i64 mod) {
    if (mod == 1)
        return 0;
    if (height <= 3) {
        const int small[] = {1, 2, 4, 16};
        return small[height] % mod;
    }
    // Lift the exponent so that the power vanishes modulo the 2-part.
    i64 period = phi(mod);
    i64 exponent = tower(height - 1, period) + period;
    i64 base = 2, value = 1;
    while (exponent > 0) {
        if (exponent % 2 == 1)
            value = value * base % mod;
        base = base * base % mod;
        exponent /= 2;
    }
    return value;
}

i64 solve() {
    int height = 3;
    for (i64 m = MOD; m > 1; m = phi(m))
        ++height;
    i64 stable = tower(height, MOD);
    return (1 + 3 + 7 + 61 + tower(7, MOD) + 2 * stable - 9) % MOD;
}

int main() {
    cout << solve() << '\n';
}

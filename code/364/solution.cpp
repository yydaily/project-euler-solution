#include <iostream>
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
    // a first-phase seats, r second-phase seats, k = a+1-r.
    int a = (n + 2) / 3;
    i64 r = n + 1 - 2 * a, k = 3 * a - n;
    i64 fact = 1;
    for (int i = 2; i < a; ++i) fact = fact * i % MOD;
    i64 weight = fact * fact % MOD * fact % MOD * a % MOD * power(2, (int) r) % MOD;
    i64 denominator = 4 * (k == 2 ? 2 : 1);  // Initially 4*k!, with k <= 2.
    i64 numerator = 0;
    while (true) {
        i64 layouts = (4LL * a * k + r * (r - 1)) % MOD;
        numerator = (numerator + weight * layouts) % MOD;
        if (r < 2) break;
        // Rescale the entire partial sum to the next common denominator.
        i64 growth = 4 * (k + 1) * (k + 2) % MOD * (k + 3) % MOD;
        denominator = denominator * growth % MOD;
        numerator = numerator * growth % MOD;
        weight = weight * a % MOD * a % MOD * (a + 1) % MOD;
        ++a;
        r -= 2;
        k += 3;
    }
    return numerator * power(denominator, MOD - 2) % MOD;
}

int main() {
    cout << solve(1000000) << '\n';
}

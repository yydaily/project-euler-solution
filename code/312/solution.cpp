#include <iostream>

using namespace std;
using i64 = long long;

i64 power(i64 a, i64 n, i64 mod) {
    i64 result = 1;
    while (n > 0) {
        if (n % 2 == 1) result = result * a % mod;
        a = a * a % mod;
        n /= 2;
    }
    return result;
}

i64 phi(i64 n) {
    i64 result = n;
    for (int p : {2, 3, 13}) {
        if (n % p == 0) result -= result / p;
    }
    return result;
}

i64 cycles(int depth, i64 mod) {
    if (depth == 0) return 10000 % mod;
    i64 period = phi(mod);
    i64 inner = phi(2 * period);
    // Lift reduced exponents past the non-coprime prime-power thresholds.
    i64 h = (cycles(depth - 1, inner) + inner - 2) % inner + inner;
    // Keep the extra factor of two for the division in the second exponent.
    i64 e = power(3, h, 2 * period) + 4 * period;
    return power(2, e, mod) * power(3, (e - 3) / 2, mod) % mod;
}

int main() {
    cout << cycles(3, 815730721) << '\n';  // 13^8
}

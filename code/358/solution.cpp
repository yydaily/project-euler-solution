#include <iostream>
#include <stdexcept>

using namespace std;
using i64 = long long;

i64 power10(i64 e, i64 mod) {
    i64 base = 10, result = 1;
    for (; e > 0; e /= 2) {
        if (e % 2 == 1) result = result * base % mod;
        base = base * base % mod;
    }
    return result;
}

bool fullPeriod(i64 p) {
    for (i64 d = 2; d * d <= p; ++d) {
        if (p % d == 0) return false;
    }
    i64 t = p - 1;
    for (i64 q = 2; q * q <= t; ++q) {
        if (t % q != 0) continue;
        if (power10((p - 1) / q, p) == 1) return false;
        while (t % q == 0) t /= q;
    }
    return t == 1 || power10((p - 1) / t, p) != 1;
}

i64 solve() {
    const i64 low = 100000000000LL / 138 + 1, high = 100000000000LL / 137;
    // 56789 * 9891 = -1 (mod 100000).
    i64 first = low + (100000 + 9891 - low % 100000) % 100000;
    for (i64 p = first; p <= high; p += 100000) {
        if (fullPeriod(p)) return 9 * (p - 1) / 2;
    }
    throw logic_error("Missing cyclic number");
}

int main() {
    cout << solve() << '\n';
}

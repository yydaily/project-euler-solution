#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

const i64 MOD = 282475249;  // 7^10
const i64 HALF = (MOD + 1) / 2;

// Greedy Fibonacci expansion. The last selected index fixes the rounding.
i64 floorRatio(i64 n) {
    i64 a = 1, b = 1, sum = 0;
    int index = 2, last = 0;
    while (b <= n) {
        i64 next = a + b;
        a = b;
        b = next;
        ++index;
    }
    while (n > 0) {
        i64 prev = b - a;
        b = a;
        a = prev;
        --index;
        if (b <= n) {
            sum += a;
            n -= b;
            last = index;
        }
    }
    return sum - (last % 2 == 0 ? 1 : 0);
}

i64 triangle(i64 n) {
    n %= MOD;
    return n * (n + 1) / 2 % MOD;
}

i64 squares(i64 n) {
    n %= MOD;
    return n * (n + 1) % MOD * (2 * n + 1) % MOD * ((5 * MOD + 1) / 6) % MOD;
}

i64 norm(i64 x) {
    return (x % MOD + MOD) % MOD;
}

// Sums of a_i, a_i^2 and i*a_i, with a_i = floor(i/phi).
vector<i64> moments(i64 n) {
    if (n == 0) return {0, 0, 0};
    i64 m = floorRatio(n);
    auto sub = moments(m);
    i64 a = sub[0], b = sub[1], c = sub[2];
    i64 t = triangle(m), q = squares(m);
    n %= MOD;
    m %= MOD;
    return {
        norm(n * m - t - a),
        norm(n * m % MOD * m - 2 * q + t - 2 * c + a),
        norm(m * triangle(n) - (q + 2 * c + b + t + a) * HALF)
    };
}

i64 solve(i64 n) {
    auto s = moments(n);
    return norm((n - 1) % MOD * triangle(n) - s[2] - (s[0] + s[1]) * HALF);
}

int main() {
    cout << solve(10000000000000000LL) << '\n';
}

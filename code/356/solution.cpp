#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

const i64 MOD = 100000000;

// Reduce each product using x^3 = a*x^2 - n.
vector<i64> multiply(const vector<i64>& u, const vector<i64>& v, i64 a, int n) {
    vector<i64> w(5);
    for (int i = 0; i < 3; ++i) {
        for (int j = 0; j < 3; ++j) w[i + j] += u[i] * v[j];
    }
    for (int i = 4; i >= 3; --i) {
        i64 t = w[i] % MOD;
        w[i - 1] += a * t;
        w[i - 3] -= n * t;
    }
    for (int i = 0; i < 3; ++i) w[i] = (w[i] % MOD + MOD) % MOD;
    w.resize(3);
    return w;
}

i64 trace(int n, int exponent) {
    i64 a = (1LL << n) % MOD;
    vector<i64> result = {1, 0, 0}, base = {0, 1, 0};
    for (; exponent > 0; exponent /= 2) {
        if (exponent % 2 == 1) result = multiply(result, base, a, n);
        base = multiply(base, base, a, n);
    }
    return (3 * result[0] + a * result[1] + (a * a % MOD) * result[2]) % MOD;
}

i64 solve() {
    i64 total = 0;
    for (int n = 1; n <= 30; ++n) total += trace(n, 987654321) - 1;
    return (total + MOD) % MOD;
}

int main() {
    cout << solve() << '\n';
}

#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

const i64 MOD = 101 * 101 * 101 * 101;

i64 power(i64 base, i64 n) {
    i64 result = 1;
    for (; n > 0; n /= 2) {
        if (n % 2 == 1) result = result * base % MOD;
        base = base * base % MOD;
    }
    return result;
}

i64 solve(int g, i64 limit, i64 n) {
    int bound = (int) (limit / g);
    int bits = 0;
    for (int x = bound; x > 0; x /= 2) ++bits;
    vector<i64> powers(bits + 1), weight(bits);
    for (int e = 0; e <= bits; ++e) powers[e] = power(e, n);
    for (int e = 1; e < bits; ++e) {
        weight[e] = (powers[e + 1] - 2 * powers[e] + powers[e - 1] + 2 * MOD) % MOD;
    }

    vector<int> factor(bound + 1);
    vector<i64> ways(bound + 1);
    ways[1] = 1;
    i64 total = (limit - g + 1) % MOD;
    for (int k = 2; k <= bound; ++k) {
        if (factor[k] == 0) {
            for (int j = k; j <= bound; j += k) factor[j] = k;
        }
        int p = factor[k], rest = k / p, e = 1;
        while (rest % p == 0) {
            rest /= p;
            ++e;
        }
        ways[k] = ways[rest] * weight[e] % MOD;
        i64 choices = (limit / k - g + 1) % MOD;
        total = (total + ways[k] * choices) % MOD;
    }
    return total;
}

int main() {
    cout << solve(1000000, 1000000000000LL, 1000000000000000000LL) << '\n';
}

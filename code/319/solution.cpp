#include <iostream>
#include <vector>
#include <unordered_map>

using namespace std;
using i64 = long long;

const i64 MOD = 1000000000;
const int CUTOFF = 500000;
vector<i64> prefix(CUTOFF + 1);
unordered_map<i64, i64> memo;

void prepare() {
    i64 two = 1, three = 1;
    for (int i = 1; i <= CUTOFF; ++i) {
        two = 2 * two % MOD;
        three = 3 * three % MOD;
        i64 fresh = ((prefix[i] + three - two) % MOD + MOD) % MOD;
        for (int j = i + i; j <= CUTOFF; j += i) prefix[j] -= fresh;
        prefix[i] = (prefix[i - 1] + fresh) % MOD;
    }
}

i64 power(i64 a, i64 n, i64 mod) {
    i64 result = 1;
    while (n > 0) {
        if (n % 2 == 1) result = result * a % mod;
        a = a * a % mod;
        n /= 2;
    }
    return result;
}

i64 total(i64 n) {
    if (n <= CUTOFF) return prefix[(int) n];
    if (memo.count(n)) return memo.at(n);
    // Divide the odd-base geometric sum before reducing modulo MOD.
    i64 result = (power(3, n + 1, 2 * MOD) + 1) / 2 - power(2, n + 1, MOD);
    for (i64 left = 2, right; left <= n; left = right + 1) {
        i64 q = n / left;
        right = n / q;
        result = (result - (right - left + 1) * total(q)) % MOD;
    }
    result = (result + MOD) % MOD;
    memo[n] = result;
    return result;
}

i64 solve(i64 limit) {
    prepare();
    return total(limit);
}

int main() {
    cout << solve(10000000000LL) << '\n';
}

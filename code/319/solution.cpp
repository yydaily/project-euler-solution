#include <cmath>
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
    if (prefix[1] != 0) return;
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
    // For k > root, count multiples of d by floor(n/d) - root.
    i64 root = (i64) sqrt(n);
    result -= n - root;  // d = 1, U(1) = 1.
    i64 previous = 1;
    for (i64 d = 2; d <= root; ++d) {
        i64 q = n / d;
        i64 current = d <= CUTOFF ? prefix[(int) d] : total(d);
        i64 head = q <= CUTOFF ? prefix[(int) q] : total(q);
        result = (result - head - (q - root) * (current - previous)) % MOD;
        previous = current;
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

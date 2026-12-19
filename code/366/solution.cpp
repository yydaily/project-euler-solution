#include <algorithm>
#include <iostream>
#include <map>
#include <vector>
using namespace std;
using i64 = long long;
constexpr i64 MOD = 100000000;

vector<i64> fib{1, 2};
map<i64, i64> memo;

i64 triangle(i64 m) {
    m %= 2 * MOD;  // Keep the factor of two until after division.
    return m * (m + 1) / 2 % MOD;
}

i64 prefix(i64 n) {
    if (n < 3) return 0;
    if (memo.count(n)) return memo.at(n);
    i64 f = *prev(upper_bound(fib.begin(), fib.end(), n));
    i64 t = n - f, h = (f - 1) / 2;
    // M(f+i) = i for 2*i < f, otherwise M(i).
    i64 total = prefix(f - 1) + triangle(min(t, h));
    if (t > h) total += prefix(t) - prefix(h);
    return memo[n] = (total + MOD) % MOD;
}

int main() {
    constexpr i64 limit = 1000000000000000000LL;
    while (fib.back() <= limit) fib.push_back(fib.back() + fib[fib.size()-2]);
    cout << prefix(limit) << '\n';
}

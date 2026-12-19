#include <iostream>
#include <map>
#include <tuple>
using namespace std;
using i64 = long long;

map<tuple<i64, int, int, bool>, i64> memo;

i64 countWays(i64 bound, int budget, int carry, bool first) {
    if (budget < 0) return 0;
    if (bound == 0) return !first;
    auto key = make_tuple(bound, budget, carry, first);
    if (memo.count(key)) return memo.at(key);
    i64 total = 0;
    // The first digit must be nonzero after removing trailing base-five zeros.
    for (int d = first ? 1 : 0; d <= 4 && d <= bound; ++d) {
        int out = (2*d + carry) / 5;
        total += countWays((bound-d)/5, budget-out, out, false);
    }
    return memo[key] = total;
}

i64 solve(i64 n) {
    i64 total = 0;
    for (int zeros = 1; n >= 5; ++zeros) {
        n /= 5;
        total += countWays(n, zeros-1, 0, true);
    }
    return total;
}

int main() {
    cout << solve(1000000000000000000LL) << '\n';
}

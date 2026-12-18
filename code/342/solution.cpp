#include <iostream>
#include <map>
#include <vector>

using namespace std;
using i64 = long long;

const i64 LIMIT = 10000000000LL;
const int ROOT = 99999;
vector<int> factor(ROOT + 1), primes;

i64 search(i64 value, int ceiling, const map<int, int>& pending);

i64 take(i64 value, int p, int exponent, const map<int, int>& pending) {
    i64 budget = (LIMIT - 1) / value;
    i64 power = 1;
    for (int i = 0; i < exponent; ++i) power *= p;
    if (power > budget) return 0;

    auto need = pending;
    need.erase(p);
    for (int t = p - 1; t > 1; t /= factor[t]) {
        int q = factor[t];
        if (++need[q] == 3) need.erase(q);
    }
    i64 total = 0, step = 1LL * p * p * p;
    while (true) {
        total += search(value * power, p, need);
        if (power > budget / step) break;
        power *= step;
    }
    return total;
}

i64 search(i64 value, int ceiling, const map<int, int>& pending) {
    int forced = pending.empty() ? 1 : pending.rbegin()->first;
    i64 total = forced == 1 && value > 1 ? value : 0;
    if (forced > 1) {
        total += take(value, forced, pending.at(forced) == 1 ? 3 : 1, pending);
    }
    // A larger optional prime must occur at least twice.
    for (int p : primes) {
        if (p >= ceiling || 1LL * p * p > (LIMIT - 1) / value) break;
        if (p > forced) total += take(value, p, 2, pending);
    }
    return total;
}

i64 solve() {
    for (int p = 2; p <= ROOT; ++p) {
        if (factor[p] != 0) continue;
        primes.push_back(p);
        for (int j = p; j <= ROOT; j += p) factor[j] = p;
    }
    return search(1, ROOT + 1, {});
}

int main() {
    cout << solve() << '\n';
}

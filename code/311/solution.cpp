#include <iostream>
#include <algorithm>
#include <vector>
#include <cmath>

using namespace std;
using i64 = long long;

vector<int> primes;

i64 choose3(i64 n) {
    return n * (n - 1) * (n - 2) / 6;
}

i64 extend(i64 budget, int start, i64 product, int parity) {
    i64 result = choose3((product + parity) / 2);
    if (product >= 3) {
        // Group all possible final primes of exponent one.
        auto first = primes.begin() + start;
        result += choose3(product) * (upper_bound(first, primes.end(), budget) - first);
    }
    for (int i = start; i < (int) primes.size(); ++i) {
        i64 p = primes[i];
        if (p * p > budget) break;
        // Remove the exponent-one leaf already included in the group.
        result += extend(budget / p, i + 1, 2 * product, parity) - choose3(product);
        i64 left = budget / (p * p);
        for (int e = 2; left > 0; ++e, left /= p) {
            result += extend(left, i + 1, (e + 1) * product, parity);
        }
    }
    return result;
}

i64 solve(i64 limit) {
    i64 cap = limit / 4;
    int root = (int) sqrt(cap);
    int bound = max(root, (int) (cap / 25));
    // Keep only 4*i+1 in the large sieve. Every odd p has p*p == 1 mod 4.
    int small = (int) sqrt(bound);
    vector<bool> marked(small + 1), composite(bound / 4 + 1);
    for (int p = 3; p <= small; p += 2) {
        if (marked[p]) continue;
        for (int j = p * p; j <= small; j += 2 * p) marked[j] = true;
        for (int i = p * p / 4; i <= bound / 4; i += p) composite[i] = true;
    }
    vector<bool> excluded(root + 1);
    primes.clear();
    for (int p = 5; p <= bound; p += 4) {
        if (composite[p / 4]) continue;
        primes.push_back(p);
        for (int j = p; j <= root; j += p) excluded[j] = true;
    }
    i64 total = 0;
    for (i64 t = 1; t <= root; t += 2) {
        if (excluded[(int) t]) continue;
        int parity = 0;
        for (i64 budget = cap / (t * t); budget >= 25; budget /= 2) {
            total += extend(budget, 0, 1, parity);
            parity ^= 1;
        }
    }
    return total;
}

int main() {
    cout << solve(10000000000LL) << '\n';
}

#include <iostream>
#include <algorithm>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int limit) {
    int bound = limit / 2;
    vector<bool> composite(bound + 1);
    vector<int> primes;
    vector<i64> prefix = {0};
    for (int p = 2; p <= bound; ++p) {
        if (composite[p]) continue;
        primes.push_back(p);
        prefix.push_back(prefix.back() + p);
        if (p <= bound / p) {
            for (int j = p * p; j <= bound; j += p) composite[j] = true;
        }
    }

    i64 total = 0;
    int end = primes.size(), split = end;
    for (int i = 0; i < end; ++i) {
        int p = primes[i];
        if (p * p > limit) break;
        // Both upper bounds decrease as p increases.
        while (primes[end - 1] > limit / p) --end;
        while (split > i + 1 && primes[split - 1] > limit / (p * p)) --split;
        split = max(split, i + 1);
        total += p * (prefix[end] - prefix[split]);
        for (int j = i + 1; j < split; ++j) {
            int q = primes[j];
            i64 x = 1LL * p * q;
            while (x * q <= limit) x *= q;
            i64 best = x;
            while (x % q == 0) {
                best = max(best, x);
                x *= p;
                if (x > limit) x /= q;
            }
            total += best;
        }
    }
    return total;
}

int main() {
    cout << solve(10000000) << '\n';
}

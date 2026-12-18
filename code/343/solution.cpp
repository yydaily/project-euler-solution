#include <iostream>
#include <algorithm>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int limit) {
    vector<i64> best(limit + 1), rest(limit + 1);
    for (int p = 2; p <= limit + 1; ++p) {
        if (best[p - 1] != 0) continue;
        for (int j = p - 1; j <= limit; j += p) best[j] = p;
    }
    for (int i = 1; i <= limit; ++i) rest[i] = 1LL * i * (i - 1) + 1;

    i64 total = 0;
    for (int i = 1; i <= limit; ++i) {
        i64 p = rest[i];
        total += max(best[i], p) - 1;
        if (p == 1 || p > 2 * limit) continue;
        // Visit each later root once, including the double-root case p = 3.
        for (i64 start : {i + p, p + 1 - i}) {
            if (start <= i) continue;
            for (int j = (int) start; j <= limit; j += (int) p) {
                best[j] = max(best[j], p);
                do {
                    rest[j] /= p;
                } while (rest[j] % p == 0);
            }
        }
    }
    return total;
}

int main() {
    cout << solve(2000000) << '\n';
}

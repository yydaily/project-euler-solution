#include <iostream>
#include <cmath>
#include <unordered_set>

using namespace std;
using i64 = long long;

i64 solve(i64 limit) {
    i64 last = ((i64) sqrt(4 * limit - 7) - 1) / 2;
    i64 total = 1 + last * (last + 1) * (last + 2) / 3 + last - 3;
    unordered_set<i64> longer;
    for (i64 b = 2; ; ++b) {
        i64 x = ((b + 1) * b + 1) * b + 1;
        if (x >= limit) break;
        for (; x < limit; x = x * b + 1) {
            // A three-digit repunit has 4x-3 = (2b+1)^2.
            i64 r = (i64) sqrt(4 * x - 3);
            if (r * r != 4 * x - 3 && longer.insert(x).second) total += x;
        }
    }
    return total;
}

int main() {
    cout << solve(1000000000000LL) << '\n';
}

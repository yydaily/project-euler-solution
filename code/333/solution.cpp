#include <iostream>
#include <algorithm>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int limit) {
    vector<int> ways(limit);
    ways[0] = 1;
    for (int three = 1; three < limit; three *= 3) {
        auto next = ways;
        for (int value = three, step = 2; value < limit; value *= 2, step *= 2) {
            // Every remaining term has a strictly larger exponent of two.
            for (int sum = value, i = 0; sum < limit; sum += step, ++i) {
                next[sum] = min(2, next[sum] + ways[i]);
            }
        }
        ways.swap(next);
    }

    vector<bool> composite(limit);
    i64 total = 0;
    for (int p = 2; p < limit; ++p) {
        if (composite[p]) continue;
        if (ways[p] == 1) total += p;
        for (i64 j = 1LL * p * p; j < limit; j += p) composite[(int) j] = true;
    }
    return total;
}

int main() {
    cout << solve(1000000) << '\n';
}

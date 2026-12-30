#include <iostream>
#include <algorithm>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int limit) {
    vector<unsigned char> ways(limit);
    ways[0] = 1;
    for (int three = 1; three < limit; three *= 3) {
        // Every destination exceeds its source, so read sources in reverse.
        for (int s = (limit - 1 - three) / 2; s >= 0; --s) {
            if (!ways[s]) continue;
            for (int sum = three + 2 * s; sum < limit; sum *= 2)
                ways[sum] = min(2, ways[sum] + ways[s]);
        }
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

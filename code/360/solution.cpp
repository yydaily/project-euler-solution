#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int k) {
    int r = 1;
    for (int i = 0; i < k; ++i) r *= 5;
    // Count representations with x > 0 and y >= 0.
    vector<short> reps(2 * r + 1);
    for (int x = 1; x * x <= 2 * r; ++x) {
        for (int y = 0; x * x + y * y <= 2 * r; ++y) ++reps[x * x + y * y];
    }

    i64 total = r;
    for (int z = 1; z < r; ++z) {
        int ways = reps[r - z] * reps[r + z];
        if (ways == 0) continue;
        // The only shared odd prime is 5, with equal exponents.
        int e = 0;
        for (int t = z; t % 5 == 0; t /= 5) ++e;
        ways = ways / ((e + 1) * (e + 1)) * (2 * e + 1);
        total += 4LL * z * ways;
    }
    return 6 * (1LL << k) * total;
}

int main() {
    cout << solve(10) << '\n';
}
